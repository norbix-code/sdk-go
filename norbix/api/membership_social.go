package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/norbix-code/sdk-go/v2/norbix/api/dtos"
	norbixerr "github.com/norbix-code/sdk-go/v2/norbix/errors"
	"github.com/norbix-code/sdk-go/v2/norbix/internal/transport"
)

// SocialSignInURL is the URL that starts a project social sign-in:
// GET {api}/{version}/membership/auth/social/{provider}?projectId=…[&env=…][&returnUrl=…].
//
// It is not a call: send the browser there (on a phone, the system browser)
// and the gateway redirects to the provider. A navigation carries no headers,
// so the project id and a non-PROD env travel in the query. provider is
// google, apple, microsoft, github, facebook, x or okta. returnURL is the app
// page to come back to: absolute https (http only on localhost) with its
// origin in the project's allowed origins, or exactly one of the project's
// app return addresses (Membership → App return addresses, e.g.
// myapp://auth/callback). "" comes back to the environment's Admin Portal
// /oauth/callback (CM-ERRORS-MEMBERSHIP-052 when there is no portal). The
// page gets ?code=…&provider=… (or ?error=…); trade the code with
// ExchangeSocialSignInCode within 2 minutes. For PKCE use
// SocialSignInURLWithOptions.
//
// Hand-written: the start route answers a 302, so it has no call method.
func (m *MembershipModule) SocialSignInURL(provider, returnURL string) (string, error) {
	return m.SocialSignInURLWithOptions(provider, SocialSignInOptions{ReturnURL: returnURL})
}

// SocialSignInOptions are the optional parts of the social sign-in start URL.
type SocialSignInOptions struct {
	// ReturnURL is the app page to come back to ("" = the environment's
	// Admin Portal /oauth/callback).
	ReturnURL string
	// CodeChallenge is the PKCE S256 challenge from NewPKCE; the exchange then
	// needs its CodeVerifier as "codeVerifier".
	CodeChallenge string
}

// SocialSignInURLWithOptions is SocialSignInURL with PKCE:
// …[&returnUrl=…][&codeChallenge=…].
func (m *MembershipModule) SocialSignInURLWithOptions(provider string, opts SocialSignInOptions) (string, error) {
	return m.t.NavigationURL(
		transport.TargetAPI,
		"/{version}/membership/auth/social/{provider}",
		map[string]string{"provider": provider},
		[][2]string{{"returnUrl", opts.ReturnURL}, {"codeChallenge", opts.CodeChallenge}},
	)
}

// PKCEPair is a PKCE (RFC 7636, S256) verifier and its challenge for social
// sign-in and link identity. Keep CodeVerifier (memory on a device, the
// session on a server) and never put it in a URL; send CodeChallenge on the
// start ("codeChallenge") and CodeVerifier on the exchange or the link
// finish ("codeVerifier"). A code started with a challenge works only with
// the matching verifier: CM-ERRORS-MEMBERSHIP-058 otherwise, and the code is
// used up. A challenge that is not S256 is CM-ERRORS-MEMBERSHIP-059.
type PKCEPair struct {
	CodeVerifier  string
	CodeChallenge string
}

// NewPKCE makes a verifier from 32 crypto/rand bytes (base64url, 43
// characters) and its S256 challenge.
func NewPKCE() (PKCEPair, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return PKCEPair{}, err
	}
	verifier := base64.RawURLEncoding.EncodeToString(b)
	challenge, err := PKCEChallenge(verifier)
	return PKCEPair{CodeVerifier: verifier, CodeChallenge: challenge}, err
}

var urlStart = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9+.-]*://`)

var pkceVerifier = regexp.MustCompile(`^[A-Za-z0-9\-._~]{43,128}$`)

// PKCEChallenge is the S256 challenge of a verifier: base64url (no padding)
// of SHA-256 over its ASCII bytes.
func PKCEChallenge(verifier string) (string, error) {
	if !pkceVerifier.MatchString(verifier) {
		return "", errors.New("norbix: a PKCE code verifier is 43 to 128 characters of A-Z a-z 0-9 - . _ ~")
	}
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

// SocialSignInStart is where to send the browser and the PKCE verifier to
// keep (BeginSocialSignIn).
type SocialSignInStart struct {
	// URL is the start URL on the project's own API host, with codeChallenge.
	URL string
	// CodeVerifier is kept server-side (the user's session) or in memory;
	// never put it in a URL. Pass it to CompleteSocialSignIn.
	CodeVerifier string
}

// BeginSocialSignIn starts a social sign-in with PKCE in one step (not a
// call): a fresh verifier (NewPKCE) and the start URL
// (SocialSignInURLWithOptions) carrying its challenge. Send the browser to
// URL; keep CodeVerifier where the return comes back to (a web server: the
// user's session) and pass it to CompleteSocialSignIn. returnURL is the
// return page: absolute https (http only on localhost) on an allowed origin,
// or exactly one of the project's app return addresses ("" = the
// environment's Admin Portal /oauth/callback).
func (m *MembershipModule) BeginSocialSignIn(provider, returnURL string) (SocialSignInStart, error) {
	pair, err := NewPKCE()
	if err != nil {
		return SocialSignInStart{}, err
	}
	link, err := m.SocialSignInURLWithOptions(provider, SocialSignInOptions{
		ReturnURL: returnURL, CodeChallenge: pair.CodeChallenge,
	})
	if err != nil {
		return SocialSignInStart{}, err
	}
	return SocialSignInStart{URL: link, CodeVerifier: pair.CodeVerifier}, nil
}

// SocialSignInReturn is what the gateway put on the return URL of a social
// sign-in or a link: ?code=…&provider=…[&intent=link], ?error=…, or the merge
// step ?error=merge_required&provider=…&ticket=…&email=….
type SocialSignInReturn struct {
	Code     string
	Provider string
	// IsLink is true for intent=link (a link identity return).
	IsLink bool
	Error  string
	// Ticket and Email come with error=merge_required: the merge ticket (5
	// minutes, 5 password tries) and the masked e-mail of the password
	// account ("o***@example.com"). See MergeRequired.
	Ticket string
	Email  string
}

// MergeRequired reports whether the return is the merge step of a social
// sign-in: error=merge_required with a ticket. A trusted provider proved an
// e-mail that a password account of this project never verified; ask for
// that account's password and call MergeSocialSignIn with the ticket (and the
// PKCE verifier the sign-in started with).
func (r SocialSignInReturn) MergeRequired() bool {
	return r.Error == "merge_required" && r.Ticket != ""
}

// ParseSocialSignInReturn reads a return URL, or only its query (with or
// without "?"). Unknown parameters are ignored, an empty value counts as
// missing and the fragment is ignored. It never fails: a query it cannot read
// gives an empty SocialSignInReturn.
func ParseSocialSignInReturn(returnURLOrQuery string) SocialSignInReturn {
	text, _, _ := strings.Cut(returnURLOrQuery, "#")
	// A URL (scheme:// or a path) has its query after the first "?"; a
	// leading "?" starts a bare query; anything else is the query itself (it
	// may hold "://" in a value such as next=https://…).
	switch {
	case strings.HasPrefix(text, "?"):
		text = text[1:]
	case strings.HasPrefix(text, "/") || urlStart.MatchString(text):
		_, text, _ = strings.Cut(text, "?")
	}
	values, _ := url.ParseQuery(text)
	first := func(key string) string {
		for _, v := range values[key] {
			if v != "" {
				return v
			}
		}
		return ""
	}
	return SocialSignInReturn{
		Code:     first("code"),
		Provider: first("provider"),
		IsLink:   first("intent") == "link",
		Error:    first("error"),
		Ticket:   first("ticket"),
		Email:    first("email"),
	}
}

// SocialSignInResult is the outcome of CompleteSocialSignIn: exactly one of
// Token (signed in), LinkCode (a link return) or Error is set; with Error
// "merge_required" Merge is set too.
type SocialSignInResult struct {
	// Provider is the provider the return names.
	Provider string
	// Token is the exchange answer: BearerToken (14 days, no refresh
	// token), UserId, DisplayName, ExpiresAt, Meta["credentialVersion"].
	Token *dtos.SocialSignInTokenResponse
	// LinkCode is the one-time code of a link return (intent=link). Finish it
	// as the signed-in user with LinkIdentity. No call was made.
	LinkCode string
	// Error is the return's error value (access_denied, email_in_use,
	// merge_required, state_mismatch, …) or "no_code". No call was made.
	Error string
	// Merge is the merge step (Error "merge_required" with a ticket): the
	// ticket, the masked e-mail and the PKCE verifier this call was given,
	// ready for MergeSocialSignIn once the person typed the password. Nil
	// otherwise. No call was made.
	Merge *SocialMergeRequired
}

// SignedIn reports whether the exchange gave a token.
func (r SocialSignInResult) SignedIn() bool { return r.Token != nil }

// MergeRequired reports whether the sign-in stopped at the merge step (Merge
// is set).
func (r SocialSignInResult) MergeRequired() bool { return r.Merge != nil }

// SocialMergeRequired is the merge step of a social sign-in: a trusted
// provider (Google, Apple, Facebook, GitHub) proved an e-mail that a password
// account of the project never verified. The gateway answers merge_required
// with a short-lived ticket instead of email_in_use; the app asks for that
// account's password once and calls MergeSocialSignIn — the e-mail is marked
// verified, the provider is linked and the person is signed in.
//
// It comes from a web return (CompleteSocialSignIn → Result.Merge, with the
// kept CodeVerifier) or from the error of SignInWithIdToken (MergeRequiredOf,
// with the gateway's Message and NextStep).
type SocialMergeRequired struct {
	// Provider is the provider that proved the e-mail (google, apple,
	// facebook or github).
	Provider string
	// Ticket is the merge ticket: 5 minutes, 5 password tries, one provider.
	// Keep it server-side with the verifier; never put it in a URL you render.
	Ticket string
	// Email is the masked e-mail of the password account ("o***@example.com"),
	// to show on the password screen.
	Email string
	// CodeVerifier is the PKCE verifier the web sign-in started with
	// (CompleteSocialSignIn hands it back); send it on the merge. "" for a
	// native ID-token sign-in, which has none.
	CodeVerifier string
	// Message and NextStep are the gateway's words (an error answer only;
	// empty on a web return).
	Message  string
	NextStep string
}

// MergeSocialSignInInput is what the merge step needs: the ticket of the
// merge_required answer, the password the person typed, the PKCE verifier of
// a web start (none for an ID-token sign-in) and, optionally, how the sign-in
// ends.
type MergeSocialSignInInput struct {
	// Ticket is SocialMergeRequired.Ticket (context.Ticket, or ticket= on the
	// return page).
	Ticket string
	// Password is the existing account's password. The SDK never keeps it.
	Password string
	// CodeVerifier is the verifier the web sign-in started with
	// (SocialMergeRequired.CodeVerifier). Required when the start had a
	// codeChallenge; leave it "" for a native ID-token sign-in. A wrong or
	// missing one spends the ticket (CM-ERRORS-MEMBERSHIP-070).
	CodeVerifier string
	// Mode is how the sign-in ends, as on the exchange: "" or "token" (the
	// bearer token), "session" (a server session, SessionId in the answer) or
	// "browserSession" (the session as this browser's cookie).
	Mode string
}

// MergeSocialSignIn finishes a social sign-in that stopped at the merge step
// (CompleteSocialSignIn → Result.Merge, or MergeRequiredOf on the error of
// SignInWithIdToken): POST …/membership/auth/social/{provider}/merge with the
// ticket, the password of the existing account and the PKCE verifier of a web
// start. Norbix checks the password (5 tries per ticket, each one counts
// toward the account's lockout too), marks the e-mail verified, links the
// provider and answers the same token as the exchange: BearerToken, UserId,
// DisplayName, ExpiresAt, Meta["credentialVersion"] (SessionId for mode
// session). Sends no credentials. provider is the one of the merge_required
// answer (google, apple, facebook or github).
//
// Errors (*errors.Error, package norbix/errors): CodeSocialMergeWrongPassword
// (401; MergeAttemptsLeft reads the tries left), CodeSocialMergeTicketInvalid
// (400; start the sign-in again), CM-ERRORS-MEMBERSHIP-054 (account_locked,
// user_blocked), -065 (bad mode; the ticket is not touched). An older
// gateway has no merge route (404) and still answers email_in_use.
func (m *MembershipModule) MergeSocialSignIn(ctx context.Context, provider string, in MergeSocialSignInInput) (*dtos.SocialSignInTokenResponse, error) {
	if in.Ticket == "" || in.Password == "" {
		return nil, errors.New("norbix: MergeSocialSignIn needs the Ticket of the merge_required answer and the account's Password")
	}
	req := map[string]any{"ticket": in.Ticket, "password": in.Password}
	if in.CodeVerifier != "" {
		req["codeVerifier"] = in.CodeVerifier
	}
	if in.Mode != "" {
		req["mode"] = in.Mode
	}
	var token dtos.SocialSignInTokenResponse
	err := m.t.Send(ctx, transport.Request{
		Target:     transport.TargetAPI,
		Path:       "/{version}/membership/auth/social/{Provider}/merge",
		Method:     "POST",
		PathParams: map[string]string{"Provider": provider},
		Body:       req,
		Scope:      transport.ScopeUnauthenticated,
	}, &token)
	if err != nil {
		return nil, err
	}
	return &token, nil
}

// MergeRequiredOf reads the merge step out of an error of SignInWithIdToken
// (HTTP 409, CM-ERRORS-MEMBERSHIP-068 with a ticket): the provider, the
// ticket, the masked e-mail, and the gateway's Message and NextStep. ok is
// false for every other error (email_in_use, a wrong token, a network
// failure, nil) and for a 068 that carries no ticket. CodeVerifier is left ""
// — a native sign-in has none; a web return comes through
// CompleteSocialSignIn instead (the exchange never answers 068: the web
// sign-in gets merge_required on the return page). It sees through wrapped
// errors.
func MergeRequiredOf(err error) (merge *SocialMergeRequired, ok bool) {
	item, found := gatewayErrorItem(err, norbixerr.CodeSocialMergeRequired)
	if !found {
		return nil, false
	}
	ticket := contextString(item.Context, "Ticket")
	if ticket == "" {
		return nil, false
	}
	return &SocialMergeRequired{
		Provider: contextString(item.Context, "Provider"),
		Ticket:   ticket,
		Email:    contextString(item.Context, "Email"),
		Message:  item.Message,
		NextStep: contextString(item.Context, "NextStep"),
	}, true
}

// MergeAttemptsLeft reads the tries left out of a wrong-password error of
// MergeSocialSignIn (HTTP 401, CM-ERRORS-MEMBERSHIP-069): 4 … 0; at 0 the
// ticket is spent and the sign-in must start again. ok is false for every
// other error. It sees through wrapped errors.
func MergeAttemptsLeft(err error) (left int, ok bool) {
	item, found := gatewayErrorItem(err, norbixerr.CodeSocialMergeWrongPassword)
	if !found {
		return 0, false
	}
	switch v := item.Context["AttemptsLeft"].(type) {
	case string:
		n, convErr := strconv.Atoi(strings.TrimSpace(v))
		if convErr != nil {
			return 0, true
		}
		return n, true
	case float64:
		return int(v), true
	}
	return 0, true
}

// gatewayErrorItem finds the gateway error with code in err (*errors.Error,
// also through its typed wrappers): the entry of its error list that carries
// the code, or, when the list has none but the error's own Code is it, an
// entry made of the error's Code and Message (no context).
func gatewayErrorItem(err error, code string) (norbixerr.Item, bool) {
	var base *norbixerr.Error
	if !errors.As(err, &base) || base == nil {
		return norbixerr.Item{}, false
	}
	for _, item := range base.Errors {
		if item.ErrorCode == code {
			return item, true
		}
	}
	if base.Code == code {
		return norbixerr.Item{ErrorCode: code, Message: base.Message}, true
	}
	return norbixerr.Item{}, false
}

// contextString reads a text value of an error's context, by the gateway's
// key (PascalCase) or its camelCase spelling.
func contextString(ctx map[string]any, key string) string {
	if ctx == nil {
		return ""
	}
	for _, k := range []string{key, strings.ToLower(key[:1]) + key[1:]} {
		if s, ok := ctx[k].(string); ok {
			return s
		}
	}
	return ""
}

// CompleteSocialSignIn finishes a social sign-in on the return page. It reads
// code, provider, intent and error from the return URL (or only its query):
//
//   - error=merge_required&ticket=… → Result.Error "merge_required" and
//     Result.Merge (ticket, masked e-mail, this codeVerifier), no call: ask
//     for the password and call MergeSocialSignIn;
//   - error=… → Result.Error, no call;
//   - intent=link → Result.LinkCode, no call (finish it with LinkIdentity);
//   - a code → one ExchangeSocialSignInCode (no credentials) → Result.Token;
//   - no code and no error → Result.Error "no_code".
//
// codeVerifier is the one from BeginSocialSignIn; "" when the start had no
// challenge (a plain link). provider is used only when the return names none.
// A refused exchange is an error (*errors.Error, package norbix/errors):
// CM-ERRORS-MEMBERSHIP-051 (code used, expired or unknown) or -058 (the
// verifier does not match the start; the code is used up).
func (m *MembershipModule) CompleteSocialSignIn(ctx context.Context, returnURLOrQuery, codeVerifier, provider string) (SocialSignInResult, error) {
	back := ParseSocialSignInReturn(returnURLOrQuery)
	name := back.Provider
	if name == "" {
		name = provider
	}
	switch {
	case back.MergeRequired():
		return SocialSignInResult{Provider: name, Error: back.Error, Merge: &SocialMergeRequired{
			Provider: name, Ticket: back.Ticket, Email: back.Email, CodeVerifier: codeVerifier,
		}}, nil
	case back.Error != "":
		return SocialSignInResult{Provider: name, Error: back.Error}, nil
	case back.Code == "":
		return SocialSignInResult{Provider: name, Error: "no_code"}, nil
	case back.IsLink:
		return SocialSignInResult{Provider: name, LinkCode: back.Code}, nil
	case name == "":
		return SocialSignInResult{}, errors.New("norbix: the return has no provider; pass the provider the sign-in started with")
	}
	req := map[string]any{"code": back.Code}
	if codeVerifier != "" {
		req["codeVerifier"] = codeVerifier
	}
	var token dtos.SocialSignInTokenResponse
	if err := m.ExchangeSocialSignInCode(ctx, name, req, &token); err != nil {
		return SocialSignInResult{Provider: name}, err
	}
	return SocialSignInResult{Provider: name, Token: &token}, nil
}

// Nonce is a fresh nonce for a native ID-token sign-in (SignInWithIdToken).
// Raw goes to Norbix as rawNonce; Hashed (lower-case SHA-256 hex of Raw) goes
// to Sign in with Apple (request.nonce). Google Sign-In / Credential Manager
// take Raw as is.
type Nonce struct {
	Raw    string
	Hashed string
}

// NewNonce makes a nonce from 32 crypto/rand bytes (base64url, 43
// characters) and its SHA-256 hex. Not a call.
func NewNonce() (Nonce, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return Nonce{}, err
	}
	raw := base64.RawURLEncoding.EncodeToString(b)
	return Nonce{Raw: raw, Hashed: HashNonce(raw)}, nil
}

// HashNonce is the lower-case SHA-256 hex of a raw nonce, the value Sign in
// with Apple puts in its ID token.
func HashNonce(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

// IDTokenSignIn is what a phone app got from the provider's own sign-in and
// sent to its server: IDToken, or for Facebook on Android AccessToken.
type IDTokenSignIn struct {
	// IDToken is the provider's ID token (a JWT).
	IDToken string
	// AccessToken is the Facebook access token (Android only), checked with
	// Facebook instead of an ID token.
	AccessToken string
	// RawNonce is the nonce the app made (NewNonce on the phone or the
	// server). Required when the token carries a nonce.
	RawNonce string
	// GivenName and FamilyName: Apple only, the name the app received on the
	// user's first sign-in (Apple never puts it in the token).
	GivenName  string
	FamilyName string
}

// SignInWithIdToken signs a user in with a provider ID token (not a browser
// sign-in): a server app that receives the token from its own phone app
// (Sign in with Apple, Google Sign-In, Facebook, Microsoft, Okta) calls this
// with it. Norbix checks the token's signature, issuer, audience (the app),
// expiry and nonce, uses it once, and answers the same token as the code
// exchange: BearerToken, UserId, DisplayName, ExpiresAt,
// Meta["credentialVersion"]. Sends no credentials. provider is google, apple,
// microsoft, facebook or okta; GitHub and X have no ID token (use
// BeginSocialSignIn). Errors (*errors.Error): CM-ERRORS-MEMBERSHIP-063 (token
// refused, meta Reason), -049 (provider not offered), -054 (refused:
// email_in_use, invite_only, …).
func (m *MembershipModule) SignInWithIdToken(ctx context.Context, provider string, in IDTokenSignIn) (*dtos.SocialSignInTokenResponse, error) {
	if in.IDToken == "" && in.AccessToken == "" {
		return nil, errors.New("norbix: SignInWithIdToken needs an IDToken (or, for Facebook on Android, an AccessToken)")
	}
	req := map[string]any{}
	for k, v := range map[string]string{
		"idToken": in.IDToken, "accessToken": in.AccessToken, "rawNonce": in.RawNonce,
		"givenName": in.GivenName, "familyName": in.FamilyName,
	} {
		if v != "" {
			req[k] = v
		}
	}
	var token dtos.SocialSignInTokenResponse
	if err := m.SignInWithSocialIdToken(ctx, provider, req, &token); err != nil {
		return nil, err
	}
	return &token, nil
}
