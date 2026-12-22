// Package norbix is the official Go SDK for Norbix. It exposes a full client
// (Client) with api.* and hub.* namespaces, plus API-only and Hub-only
// variants with flat module access.
//
//	c, _ := norbix.New(norbix.Options{APIKey: "...", ProjectID: "..."})
//	defer c.Close()
//	var schemas map[string]any
//	_ = c.API.Database.GetDatabaseSchemas(ctx, nil, &schemas)
package norbix

import (
	"context"
	"net/http"

	"github.com/norbix-code/sdk-go/v2/norbix/api"
	norbixerr "github.com/norbix-code/sdk-go/v2/norbix/errors"
	"github.com/norbix-code/sdk-go/v2/norbix/hub"
	"github.com/norbix-code/sdk-go/v2/norbix/internal/transport"
)

func errProjectIDRequired(clientName string) error {
	return norbixerr.New(
		clientName+": ProjectID is required (set NORBIX_PROJECT_ID or pass Options.ProjectID).",
		norbixerr.CodeError,
	)
}

// LoginCredentials is the payload for Client.Login.
type LoginCredentials struct {
	UserName string `json:"userName"`
	Password string `json:"password"`
	Provider string `json:"provider,omitempty"`
	// RememberMe is the "Remember me" box: true keeps the sign-in for a
	// sliding 30 days, false (the default) for a sliding 12 hours. Never
	// longer than 90 days from the sign-in.
	RememberMe bool `json:"rememberMe"`
	// SignInCode is the 6-digit code of the second sign-in step, for a project
	// that asks for an e-mailed code after the password. The first Login (no
	// code) fails with *errors.SignInCodeError, Kind errors.SignInCodeNeeded;
	// call Login again with the same user name and password plus the code.
	// It is sent as meta.signInCode, and not at all when empty.
	SignInCode string `json:"-"`
}

// auth bundles the shared mutators every client embeds.
type auth struct {
	t *transport.Transport
}

// SetBearerToken sets the bearer token used for subsequent requests. Setting
// "" on a client that holds a token is the same as Logout.
func (a *auth) SetBearerToken(token string) { a.t.SetBearerToken(token) }

// BearerToken returns the bearer token the client holds now ("" when none).
// It changes when an answer carries a fresh one (see Options.OnSessionToken).
func (a *auth) BearerToken() string { return a.t.BearerToken() }

// SetAPIKey sets the API key used for subsequent requests. After a sign-out
// (Logout) it is what makes the client use a key again.
func (a *auth) SetAPIKey(key string) { a.t.SetAPIKey(key) }

// Logout clears the bearer token. A client that held a person's token does
// not fall back to its API key (Options.APIKey or NORBIX_API_KEY): the next
// call fails with NORBIX_NOT_AUTHENTICATED until Login, SetBearerToken or
// SetAPIKey. A client that never held a token is not changed.
func (a *auth) Logout() { a.t.SetBearerToken("") }

// SetScope switches the project (and optionally account) for subsequent requests.
// On the default API URL the calls move to the new project's own host.
func (a *auth) SetScope(projectID, accountID string) {
	a.t.Cfg.ProjectID = projectID
	a.t.Cfg.AccountID = accountID
}

// SetEnv switches the project environment (norbix-env header). Pass "" or "PROD"
// to return to production.
func (a *auth) SetEnv(envName string) {
	if envName == "" {
		envName = "PROD"
	}
	a.t.Cfg.Env = envName
}

// GetEnv returns the current project environment.
func (a *auth) GetEnv() string { return a.t.Cfg.Env }

// SetRegion switches the Norbix region (nb-region header). Pass "" to clear it.
// The default Hub URL is recomposed with the region subdomain. API calls on a
// norbix.ai API URL stay on the project's own host, which has no region label;
// the regional API host is used only for a project id that is not a Norbix
// project id. A user-supplied base URL gets no region subdomain.
func (a *auth) SetRegion(region string) {
	a.t.Cfg.Region = region
	if a.t.Cfg.BaseURLAPIIsDefault {
		a.t.Cfg.BaseURLAPI = composeRegionalURL(DefaultBaseURLAPI, region)
	}
	if a.t.Cfg.BaseURLHubIsDefault {
		a.t.Cfg.BaseURLHub = composeRegionalURL(DefaultBaseURLHub, region)
	}
}

// GetRegion returns the current Norbix region ("" when unset).
func (a *auth) GetRegion() string { return a.t.Cfg.Region }

// IsAuthenticated reports whether the next call would carry a bearer token
// or an API key. False after Logout on a client that held a person's token.
func (a *auth) IsAuthenticated() bool { return a.t.HasCredentials() }

// login performs the shared /auth POST and stores the returned bearer token.
// rememberMe is always sent, true or false. The code of the second sign-in
// step travels in meta; without a code the body has no meta at all.
func (a *auth) login(ctx context.Context, creds LoginCredentials) (map[string]any, error) {
	if creds.Provider == "" {
		creds.Provider = "credentials"
	}
	body := map[string]any{
		"userName":   creds.UserName,
		"password":   creds.Password,
		"provider":   creds.Provider,
		"rememberMe": creds.RememberMe,
	}
	if creds.SignInCode != "" {
		body["meta"] = map[string]any{"signInCode": creds.SignInCode}
	}
	var result map[string]any
	err := a.t.Send(ctx, transport.Request{
		Target: transport.TargetAPI,
		Path:   "/auth",
		Method: http.MethodPost,
		Body:   body,
		Scope:  transport.ScopeUnauthenticated,
	}, &result)
	if err != nil {
		return nil, err
	}
	if token, ok := result["bearerToken"].(string); ok && token != "" {
		a.SetBearerToken(token)
	}
	return result, nil
}

// Client is the full Norbix SDK client with api.* and hub.* namespaces.
type Client struct {
	auth
	API *api.Namespace
	Hub *hub.Namespace
	t   *transport.Transport
}

// New builds a full client. Pass an *http.Client to reuse connections (nil is fine).
func New(opts Options, httpClient ...*http.Client) (*Client, error) {
	cfg, err := buildConfig(opts, "Norbix")
	if err != nil {
		return nil, err
	}
	var hc *http.Client
	if len(httpClient) > 0 {
		hc = httpClient[0]
	}
	t := transport.New(cfg, hc)
	return &Client{
		auth: auth{t: t},
		API:  api.NewNamespace(t),
		Hub:  hub.NewNamespace(t),
		t:    t,
	}, nil
}

// Login authenticates a user and stores the returned bearer token on the client.
//
// A project that asks for an e-mailed code after the password answers the
// first call with *errors.SignInCodeError (Kind errors.SignInCodeNeeded,
// SentTo): nobody is signed in yet. Call again with the same user name and
// password plus LoginCredentials.SignInCode. The same call without a code
// sends a new one. The SDK never keeps the credentials.
func (c *Client) Login(ctx context.Context, creds LoginCredentials) (map[string]any, error) {
	return c.login(ctx, creds)
}

// Close is a no-op kept for symmetry / future connection pooling.
func (c *Client) Close() error { return nil }
