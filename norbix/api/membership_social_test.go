package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/norbix-code/sdk-go/v2/norbix/internal/transport"
)

func socialModule(env string) *MembershipModule {
	return &MembershipModule{t: transport.New(&transport.Config{
		ProjectID:  "proj_1",
		APIKey:     "key_1",
		BaseURLAPI: "https://api.test",
		BaseURLHub: "https://hub.test",
		APIVersion: "v3",
		HubVersion: "v3",
		Env:        env,
	}, nil)}
}

func TestSocialSignInURLCarriesTheProjectAndNoEnvForProd(t *testing.T) {
	got, err := socialModule("PROD").SocialSignInURL("google", "", "")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.test/v3/membership/auth/social/google?projectId=proj_1"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestSocialSignInURLEncodesModeAndReturnURL(t *testing.T) {
	got, err := socialModule("PROD").SocialSignInURL(
		"github", "Admin portal & app", "https://app.example.com/oauth/callback?next=/a b&x=1")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.test/v3/membership/auth/social/github?projectId=proj_1" +
		"&mode=Admin+portal+%26+app" +
		"&returnUrl=https%3A%2F%2Fapp.example.com%2Foauth%2Fcallback%3Fnext%3D%2Fa+b%26x%3D1"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	u, _ := url.Parse(got)
	if m := u.Query().Get("mode"); m != "Admin portal & app" {
		t.Errorf("mode decodes to %q", m)
	}
	if r := u.Query().Get("returnUrl"); r != "https://app.example.com/oauth/callback?next=/a b&x=1" {
		t.Errorf("returnUrl decodes to %q", r)
	}
}

func TestSocialSignInURLPutsANonProdEnvInTheQuery(t *testing.T) {
	got, err := socialModule("TEST").SocialSignInURL("okta", "", "")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.test/v3/membership/auth/social/okta?projectId=proj_1&env=TEST"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestSocialSignInURLEscapesTheProvider(t *testing.T) {
	got, _ := socialModule("PROD").SocialSignInURL("a/b", "", "")
	want := "https://api.test/v3/membership/auth/social/a%2Fb?projectId=proj_1"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

// The gateway judges any token it gets, even on an open route: a JWT from
// before a password change is refused 401 and a token of another env 403. So
// the exchange sends no credentials, though the client has a key and a JWT.
func TestExchangeSocialSignInCodeSendsNoCredentials(t *testing.T) {
	var gotAuth, gotKey, gotProject string
	var calls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		gotAuth = r.Header.Get("Authorization")
		gotKey = r.Header.Get("X-Api-Key")
		gotProject = r.Header.Get("norbix-project-id")
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	m := &MembershipModule{t: transport.New(&transport.Config{
		ProjectID: "proj_1", APIKey: "key_1", BearerToken: "old.jwt",
		BaseURLAPI: srv.URL, BaseURLHub: srv.URL, APIVersion: "v3", HubVersion: "v3",
		Timeout: 5 * time.Second,
	}, nil)}
	if err := m.ExchangeSocialSignInCode(context.Background(), "google", map[string]any{"code": "c"}, nil); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || gotAuth != "" || gotKey != "" {
		t.Errorf("calls %d, Authorization %q, X-Api-Key %q: want one call and no credentials", calls, gotAuth, gotKey)
	}
	if gotProject != "proj_1" {
		t.Errorf("norbix-project-id: got %q", gotProject)
	}
}

func TestPKCEChallengeMatchesTheRFC7636Vector(t *testing.T) {
	got, err := PKCEChallenge("dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk")
	if err != nil || got != "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM" {
		t.Errorf("got %q, %v", got, err)
	}
	if _, err := PKCEChallenge("short"); err == nil {
		t.Error("a short verifier must be refused")
	}
}

func TestNewPKCEMakesAVerifierAndItsChallenge(t *testing.T) {
	a, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewPKCE()
	if len(a.CodeVerifier) != 43 || a.CodeVerifier == b.CodeVerifier {
		t.Errorf("verifier %q / %q", a.CodeVerifier, b.CodeVerifier)
	}
	if c, _ := PKCEChallenge(a.CodeVerifier); c != a.CodeChallenge {
		t.Errorf("challenge %q want %q", a.CodeChallenge, c)
	}
}

func TestSocialSignInURLWithOptionsCarriesTheChallengeLast(t *testing.T) {
	const challenge = "E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM"
	got, err := socialModule("PROD").SocialSignInURLWithOptions("google",
		SocialSignInOptions{Mode: "app", ReturnURL: "https://app.test/cb", CodeChallenge: challenge})
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.test/v3/membership/auth/social/google?projectId=proj_1&mode=app" +
		"&returnUrl=https%3A%2F%2Fapp.test%2Fcb&codeChallenge=" + challenge
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// -- the server-side pair: BeginSocialSignIn / CompleteSocialSignIn ----------

const testVerifier = "dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk"

type exchangeCall struct {
	path, auth string
	body       map[string]any
}

// exchangeServer answers every call with answer and records each one.
func exchangeServer(t *testing.T, answer string) (*MembershipModule, *[]exchangeCall) {
	t.Helper()
	calls := &[]exchangeCall{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		*calls = append(*calls, exchangeCall{path: r.URL.Path, auth: r.Header.Get("Authorization"), body: body})
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	return &MembershipModule{t: transport.New(&transport.Config{
		ProjectID: "proj_1", APIKey: "key_1", BearerToken: "old.jwt",
		BaseURLAPI: srv.URL, BaseURLHub: srv.URL, APIVersion: "v3", HubVersion: "v3",
		Timeout: 5 * time.Second,
	}, nil)}, calls
}

func TestBeginSocialSignInGivesTheStartURLWithTheChallengeOfItsVerifier(t *testing.T) {
	start, err := socialModule("PROD").BeginSocialSignIn("google", "", "https://app.test/cb")
	if err != nil {
		t.Fatal(err)
	}
	challenge, err := PKCEChallenge(start.CodeVerifier)
	if err != nil || len(start.CodeVerifier) != 43 {
		t.Fatalf("verifier %q: %v", start.CodeVerifier, err)
	}
	want := "https://api.test/v3/membership/auth/social/google?projectId=proj_1" +
		"&returnUrl=https%3A%2F%2Fapp.test%2Fcb&codeChallenge=" + challenge
	if start.URL != want {
		t.Errorf("got  %q\nwant %q", start.URL, want)
	}
	if strings.Contains(start.URL, start.CodeVerifier) {
		t.Error("the verifier must not travel in the URL")
	}
}

func TestBeginSocialSignInWithAModeForANativeApp(t *testing.T) {
	start, err := socialModule("TEST").BeginSocialSignIn("apple", "ios", "")
	if err != nil {
		t.Fatal(err)
	}
	prefix := "https://api.test/v3/membership/auth/social/apple?projectId=proj_1&env=TEST&mode=ios&codeChallenge="
	if !strings.HasPrefix(start.URL, prefix) {
		t.Errorf("got %q, want prefix %q", start.URL, prefix)
	}
}

func TestCompleteSocialSignInExchangesTheCodeOfAReturnURLWithTheVerifier(t *testing.T) {
	m, calls := exchangeServer(t, `{"bearerToken":"a.b.c","userId":"usr_1"}`)

	res, err := m.CompleteSocialSignIn(context.Background(),
		"https://app.example.com/oauth/callback?code=one%2Dtime&provider=google#ignored", testVerifier, "")
	if err != nil {
		t.Fatal(err)
	}

	if len(*calls) != 1 {
		t.Fatalf("calls: %d", len(*calls))
	}
	c := (*calls)[0]
	if c.path != "/v3/membership/auth/social/google/exchange" || c.auth != "" {
		t.Errorf("path %q, Authorization %q", c.path, c.auth)
	}
	if !reflect.DeepEqual(c.body, map[string]any{"code": "one-time", "codeVerifier": testVerifier}) {
		t.Errorf("body %#v", c.body)
	}
	if !res.SignedIn() || res.Provider != "google" || res.Token.BearerToken != "a.b.c" || res.Token.UserId != "usr_1" ||
		res.LinkCode != "" || res.Error != "" {
		t.Errorf("result %#v", res)
	}
}

func TestCompleteSocialSignInWithABareQueryAndNoVerifierSendsNone(t *testing.T) {
	m, calls := exchangeServer(t, `{"bearerToken":"a.b.c"}`)

	res, err := m.CompleteSocialSignIn(context.Background(), "code=c1&provider=github", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual((*calls)[0].body, map[string]any{"code": "c1"}) || !res.SignedIn() {
		t.Errorf("body %#v, result %#v", (*calls)[0].body, res)
	}
}

func TestCompleteSocialSignInUsesTheGivenProviderWhenTheReturnHasNone(t *testing.T) {
	m, calls := exchangeServer(t, `{"bearerToken":"a.b.c"}`)

	res, err := m.CompleteSocialSignIn(context.Background(), "?code=c1", testVerifier, "okta")
	if err != nil {
		t.Fatal(err)
	}
	if (*calls)[0].path != "/v3/membership/auth/social/okta/exchange" || res.Provider != "okta" {
		t.Errorf("path %q, provider %q", (*calls)[0].path, res.Provider)
	}
}

func TestCompleteSocialSignInWithNoProviderAnywhereFailsBeforeACall(t *testing.T) {
	m, calls := exchangeServer(t, `{}`)

	if _, err := m.CompleteSocialSignIn(context.Background(), "?code=c1", testVerifier, ""); err == nil {
		t.Error("want an error")
	}
	if len(*calls) != 0 {
		t.Errorf("calls: %d", len(*calls))
	}
}

func TestCompleteSocialSignInReturnsTheErrorWithoutACall(t *testing.T) {
	for back, want := range map[string]string{
		"https://app.test/cb?error=state_mismatch": "state_mismatch",
		"?error=access_denied&provider=google":     "access_denied",
		"https://app.test/cb?provider=google":      "no_code",
		"https://app.test/cb":                      "no_code",
		"":                                         "no_code",
	} {
		m, calls := exchangeServer(t, `{}`)
		res, err := m.CompleteSocialSignIn(context.Background(), back, testVerifier, "")
		if err != nil || res.Error != want || res.SignedIn() || res.LinkCode != "" || len(*calls) != 0 {
			t.Errorf("%q: result %#v, err %v, calls %d; want error %q and no call", back, res, err, len(*calls), want)
		}
	}
}

func TestCompleteSocialSignInOfALinkReturnGivesTheLinkCodeWithoutACall(t *testing.T) {
	m, calls := exchangeServer(t, `{}`)

	res, err := m.CompleteSocialSignIn(context.Background(),
		"https://app.test/settings?code=link-code&provider=github&intent=link", testVerifier, "")
	if err != nil {
		t.Fatal(err)
	}
	if res != (SocialSignInResult{Provider: "github", LinkCode: "link-code"}) || len(*calls) != 0 {
		t.Errorf("result %#v, calls %d", res, len(*calls))
	}
}

func TestParseSocialSignInReturnDecodesAndIgnoresUnknownAndEmptyValues(t *testing.T) {
	got := ParseSocialSignInReturn("?code=a%2Bb+c&provider=&x=1&intent=link")
	if got != (SocialSignInReturn{Code: "a+b c", IsLink: true}) {
		t.Errorf("got %#v", got)
	}
}

func TestParseSocialSignInReturnReadsAQueryThatHoldsAURLValue(t *testing.T) {
	for _, back := range []string{
		"next=https://app.test/x&code=c1&provider=google",
		"?next=https://app.test/x&code=c1&provider=google",
		"https://app.test/cb?next=https://app.test/x&code=c1&provider=google",
		"/cb?next=https%3A%2F%2Fapp.test%2Fx&code=c1&provider=google",
	} {
		if got := ParseSocialSignInReturn(back); got != (SocialSignInReturn{Code: "c1", Provider: "google"}) {
			t.Errorf("%q: got %#v", back, got)
		}
	}
}

func TestCompleteSocialSignInExchangesTheCodeOfABareQueryWithAURLValue(t *testing.T) {
	m, calls := exchangeServer(t, `{"bearerToken":"a.b.c"}`)

	res, err := m.CompleteSocialSignIn(context.Background(),
		"next=https://app.test/x&code=c1&provider=google", testVerifier, "")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual((*calls)[0].body, map[string]any{"code": "c1", "codeVerifier": testVerifier}) || !res.SignedIn() {
		t.Errorf("body %#v, result %#v", (*calls)[0].body, res)
	}
}
