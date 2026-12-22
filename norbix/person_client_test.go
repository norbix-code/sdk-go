package norbix

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	norbixerr "github.com/norbix-code/sdk-go/v2/norbix/errors"
)

// A client that acts for a person must never fall back to the server's API
// key. A server app has NORBIX_API_KEY in its environment; when the person's
// token is gone (signed out, or a function event without a run-as token) the
// next call has to fail as not signed in, not run with the key and read
// everybody's records. Every case starts its own fake gateway; nothing leaves
// the process.

func personGateway(t *testing.T) (url string, seen *[]string) {
	t.Helper()
	var auth []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = append(auth, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/auth" {
			_, _ = w.Write([]byte(`{"bearerToken":"jwt_signed_in","userId":"u_1"}`))
			return
		}
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	t.Cleanup(srv.Close)
	return srv.URL, &auth
}

func wantNotSignedIn(t *testing.T, c *Client, seen *[]string) {
	t.Helper()
	before := len(*seen)
	var out map[string]any
	err := c.API.Database.GetDatabaseSchemas(context.Background(), nil, &out)
	var ne *norbixerr.Error
	if !errors.As(err, &ne) || ne.Code != norbixerr.CodeNotAuthenticated {
		t.Errorf("want a not-authenticated error, got %v", err)
	}
	if len(*seen) != before {
		t.Errorf("a call that needs a sign-in left the client: Authorization %q", (*seen)[before:])
	}
	echo(t, c) // an open route still goes out, with no credentials
	if got := (*seen)[len(*seen)-1]; got != "" {
		t.Errorf("an open call carried Authorization %q", got)
	}
	if c.IsAuthenticated() {
		t.Error("IsAuthenticated is true for a signed-out person")
	}
}

func TestSignedOutPersonDoesNotUseTheServerKeyFromTheEnvironment(t *testing.T) {
	url, seen := personGateway(t)
	t.Setenv("NORBIX_API_KEY", "sk_server")
	t.Setenv("NORBIX_BEARER_TOKEN", "")
	c, err := New(Options{ProjectID: "proj_1", BaseURLAPI: url, BaseURLHub: url, BearerToken: "jwt_ada"})
	if err != nil {
		t.Fatal(err)
	}
	echo(t, c)
	if got := (*seen)[0]; got != "Bearer jwt_ada" {
		t.Fatalf("signed in: sent %q", got)
	}
	c.Logout()
	wantNotSignedIn(t, c, seen)
}

func TestSignedOutPersonDoesNotUseTheKeyGivenInOptions(t *testing.T) {
	url, seen := personGateway(t)
	t.Setenv("NORBIX_API_KEY", "")
	t.Setenv("NORBIX_BEARER_TOKEN", "")
	c, err := New(Options{ProjectID: "proj_1", BaseURLAPI: url, BaseURLHub: url, APIKey: "sk_server"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Login(context.Background(), LoginCredentials{UserName: "ada", Password: "secret"}); err != nil {
		t.Fatal(err)
	}
	echo(t, c)
	if got := (*seen)[len(*seen)-1]; got != "Bearer jwt_signed_in" {
		t.Fatalf("signed in: sent %q", got)
	}
	c.Logout()
	wantNotSignedIn(t, c, seen)

	c.SetBearerToken("jwt_grace")
	c.SetBearerToken("")
	wantNotSignedIn(t, c, seen)
}

func TestSetAPIKeyAfterSignOutUsesThatKey(t *testing.T) {
	url, seen := personGateway(t)
	t.Setenv("NORBIX_API_KEY", "sk_env")
	t.Setenv("NORBIX_BEARER_TOKEN", "")
	c, err := New(Options{ProjectID: "proj_1", BaseURLAPI: url, BaseURLHub: url, BearerToken: "jwt_ada"})
	if err != nil {
		t.Fatal(err)
	}
	c.Logout()
	c.SetAPIKey("sk_chosen")
	echo(t, c)
	if got := (*seen)[len(*seen)-1]; got != "Bearer sk_chosen" {
		t.Fatalf("sent %q, want the key the app set after the sign-out", got)
	}
}

func TestAKeyClientThatNeverHeldATokenStillUsesItsKey(t *testing.T) {
	url, seen := personGateway(t)
	t.Setenv("NORBIX_API_KEY", "sk_server")
	t.Setenv("NORBIX_BEARER_TOKEN", "")
	c, err := New(Options{ProjectID: "proj_1", BaseURLAPI: url, BaseURLHub: url})
	if err != nil {
		t.Fatal(err)
	}
	c.Logout() // nobody was signed in: nothing changes
	echo(t, c)
	if got := (*seen)[0]; got != "Bearer sk_server" {
		t.Fatalf("sent %q, want the server key", got)
	}
}

func TestFunctionEventWithoutARunAsTokenDoesNotUseTheServerKey(t *testing.T) {
	url, seen := personGateway(t)
	t.Setenv("NORBIX_API_KEY", "sk_server")
	t.Setenv("NORBIX_BEARER_TOKEN", "jwt_from_env")
	ev := &CodeFunctionEvent{}
	ev.Context.ProjectID = "proj_1"
	ev.Context.HubURL = url
	ev.Context.APIURL = url
	c, err := New(ev.ClientOptions())
	if err != nil {
		t.Fatal(err)
	}
	wantNotSignedIn(t, c, seen)
}

func TestFunctionEventWithARunAsTokenSendsOnlyThatToken(t *testing.T) {
	url, seen := personGateway(t)
	t.Setenv("NORBIX_API_KEY", "sk_server")
	t.Setenv("NORBIX_BEARER_TOKEN", "jwt_from_env")
	ev := &CodeFunctionEvent{}
	ev.Context.ProjectID = "proj_1"
	ev.Context.HubURL = url
	ev.Context.APIURL = url
	ev.Context.RunAs = &FunctionRunAs{AccessToken: "jwt_run_as"}
	c, err := New(ev.ClientOptions())
	if err != nil {
		t.Fatal(err)
	}
	echo(t, c)
	if got := (*seen)[0]; got != "Bearer jwt_run_as" {
		t.Fatalf("sent %q, want the run-as token", got)
	}
	c.Logout()
	wantNotSignedIn(t, c, seen)
}
