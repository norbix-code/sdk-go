package api

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	norbixerr "github.com/norbix-code/sdk-go/v2/norbix/errors"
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
	got, err := socialModule("PROD").SocialSignInURL("google", "")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.test/v3/membership/auth/social/google?projectId=proj_1"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestSocialSignInURLEncodesTheReturnURLAndSendsNoMode(t *testing.T) {
	got, err := socialModule("PROD").SocialSignInURL(
		"github", "https://app.example.com/oauth/callback?next=/a b&x=1")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.test/v3/membership/auth/social/github?projectId=proj_1" +
		"&returnUrl=https%3A%2F%2Fapp.example.com%2Foauth%2Fcallback%3Fnext%3D%2Fa+b%26x%3D1"
	if got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	u, _ := url.Parse(got)
	if u.Query().Has("mode") {
		t.Error("the start URL must not carry mode")
	}
	if r := u.Query().Get("returnUrl"); r != "https://app.example.com/oauth/callback?next=/a b&x=1" {
		t.Errorf("returnUrl decodes to %q", r)
	}
}

func TestSocialSignInURLPutsANonProdEnvInTheQuery(t *testing.T) {
	got, err := socialModule("TEST").SocialSignInURL("okta", "")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.test/v3/membership/auth/social/okta?projectId=proj_1&env=TEST"
	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestSocialSignInURLEscapesTheProvider(t *testing.T) {
	got, _ := socialModule("PROD").SocialSignInURL("a/b", "")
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
		SocialSignInOptions{ReturnURL: "https://app.test/cb", CodeChallenge: challenge})
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.test/v3/membership/auth/social/google?projectId=proj_1" +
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

// exchangeServer answers every call with answer (HTTP 200) and records each one.
func exchangeServer(t *testing.T, answer string) (*MembershipModule, *[]exchangeCall) {
	t.Helper()
	return exchangeServerWithStatus(t, http.StatusOK, answer)
}

// exchangeServerWithStatus is exchangeServer with the gateway's HTTP status.
func exchangeServerWithStatus(t *testing.T, status int, answer string) (*MembershipModule, *[]exchangeCall) {
	t.Helper()
	calls := &[]exchangeCall{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		*calls = append(*calls, exchangeCall{path: r.URL.Path, auth: r.Header.Get("Authorization"), body: body})
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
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
	start, err := socialModule("PROD").BeginSocialSignIn("google", "https://app.test/cb")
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

func TestBeginSocialSignInWithAnAppReturnAddress(t *testing.T) {
	start, err := socialModule("TEST").BeginSocialSignIn("apple", "myapp://auth/callback")
	if err != nil {
		t.Fatal(err)
	}
	prefix := "https://api.test/v3/membership/auth/social/apple?projectId=proj_1&env=TEST" +
		"&returnUrl=myapp%3A%2F%2Fauth%2Fcallback&codeChallenge="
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

// -- native sign-in with a provider ID token ----------------------------------

func TestHashNonceIsTheLowerHexSHA256(t *testing.T) {
	// SHA-256("abc"), FIPS 180-2 appendix B.1.
	const want = "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"
	if got := HashNonce("abc"); got != want {
		t.Errorf("got %q want %q", got, want)
	}
}

func TestNewNonceMakesARawNonceAndItsHash(t *testing.T) {
	a, err := NewNonce()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := NewNonce()
	if len(a.Raw) != 43 || a.Raw == b.Raw {
		t.Errorf("raw %q / %q: want 43 characters, different each time", a.Raw, b.Raw)
	}
	if a.Hashed != HashNonce(a.Raw) || len(a.Hashed) != 64 || strings.ToLower(a.Hashed) != a.Hashed {
		t.Errorf("hashed %q of %q", a.Hashed, a.Raw)
	}
}

func TestSignInWithIdTokenPostsTheTokenWithNoCredentials(t *testing.T) {
	m, calls := exchangeServer(t,
		`{"bearerToken":"a.b.c","userId":"usr_1","displayName":"Ana","meta":{"credentialVersion":"1"}}`)

	got, err := m.SignInWithIdToken(context.Background(), "apple", IDTokenSignIn{
		IDToken: "h.p.s", RawNonce: "n0nce", GivenName: "Ana", FamilyName: "Berg",
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(*calls) != 1 {
		t.Fatalf("calls: %d", len(*calls))
	}
	c := (*calls)[0]
	if c.path != "/v3/membership/auth/social/apple/id-token" || c.auth != "" {
		t.Errorf("path %q, Authorization %q", c.path, c.auth)
	}
	want := map[string]any{"idToken": "h.p.s", "rawNonce": "n0nce", "givenName": "Ana", "familyName": "Berg"}
	if !reflect.DeepEqual(c.body, want) {
		t.Errorf("body %#v", c.body)
	}
	if got.BearerToken != "a.b.c" || got.UserId != "usr_1" || got.Meta["credentialVersion"] != "1" {
		t.Errorf("answer %#v", got)
	}
}

func TestSignInWithIdTokenSendsOnlyTheFacebookAccessToken(t *testing.T) {
	m, calls := exchangeServer(t, `{"bearerToken":"a.b.c"}`)

	if _, err := m.SignInWithIdToken(context.Background(), "facebook", IDTokenSignIn{AccessToken: "EAAB"}); err != nil {
		t.Fatal(err)
	}

	if len(*calls) != 1 || !reflect.DeepEqual((*calls)[0].body, map[string]any{"accessToken": "EAAB"}) {
		t.Errorf("calls %#v", *calls)
	}
}

func TestSignInWithIdTokenWithNoTokenFailsBeforeACall(t *testing.T) {
	m, calls := exchangeServer(t, `{}`)

	if _, err := m.SignInWithIdToken(context.Background(), "google", IDTokenSignIn{RawNonce: "n"}); err == nil {
		t.Error("want an error")
	}
	if len(*calls) != 0 {
		t.Errorf("calls: %d", len(*calls))
	}
}

// -- the merge step: a password account with the same e-mail -----------------
//
// A person signed up with e-mail + password in a project that does not verify
// e-mails, then presses "Continue with Google" with the same e-mail. The
// gateway answers merge_required with a 5-minute ticket (HTTP 409
// CM-ERRORS-MEMBERSHIP-068 on the ID-token route; ?error=merge_required&ticket=…
// on a web return page); the app asks for the password once and calls the
// merge route, which signs the person in.

// The gateway's own 409 answer of the ID-token route, as its endpoint test
// verifies it (SocialSignInEndpointTests.IdToken_Answers_Merge_Required…).
const mergeRequiredBody = `{"responseStatus":{"errorCode":"CM-ERRORS-MEMBERSHIP-068",` +
	`"message":"This e-mail already has an account that signed up with a password and has not verified the e-mail. Enter that account's password to connect google to it.",` +
	`"errors":[{"errorCode":"CM-ERRORS-MEMBERSHIP-068",` +
	`"message":"This e-mail already has an account that signed up with a password and has not verified the e-mail. Enter that account's password to connect google to it.",` +
	`"context":{"Reason":"merge_required",` +
	`"NextStep":"Ask the person for the password of the existing account (o***@example.com), then call POST /v3/membership/auth/social/google/merge with { ticket, password } (and the codeVerifier when the sign-in started with a codeChallenge). The ticket lives 5 minutes and allows 5 password tries; the answer is the same as the exchange (bearerToken, userId, displayName).",` +
	`"Provider":"google","Email":"o***@example.com","Ticket":"tck_merge_1"}}]}}`

func mergeRefusalBody(code, reason string, extra string) string {
	return fmt.Sprintf(`{"responseStatus":{"errorCode":%q,"message":"Refused.","errors":[{"errorCode":%q,"message":"Refused.",`+
		`"context":{"Reason":%q,"NextStep":"Start the social sign-in again."%s}}]}}`, code, code, reason, extra)
}

func TestMergeSocialSignInPostsTheTicketPasswordAndVerifierWithNoCredentials(t *testing.T) {
	m, calls := exchangeServer(t,
		`{"bearerToken":"a.b.c","userId":"usr_1","displayName":"Owner Person","meta":{"credentialVersion":"2"}}`)

	got, err := m.MergeSocialSignIn(context.Background(), "google", MergeSocialSignInInput{
		Ticket: "tck_merge_1", Password: "book-club-1", CodeVerifier: testVerifier,
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(*calls) != 1 {
		t.Fatalf("calls: %d", len(*calls))
	}
	c := (*calls)[0]
	if c.path != "/v3/membership/auth/social/google/merge" || c.auth != "" {
		t.Errorf("path %q, Authorization %q", c.path, c.auth)
	}
	want := map[string]any{"ticket": "tck_merge_1", "password": "book-club-1", "codeVerifier": testVerifier}
	if !reflect.DeepEqual(c.body, want) {
		t.Errorf("body %#v", c.body)
	}
	if got.BearerToken != "a.b.c" || got.UserId != "usr_1" || got.DisplayName != "Owner Person" || got.Meta["credentialVersion"] != "2" {
		t.Errorf("answer %#v", got)
	}
}

func TestMergeSocialSignInLeavesOutAnEmptyVerifierAndSendsTheMode(t *testing.T) {
	m, calls := exchangeServer(t, `{"sessionId":"sess_1","userId":"usr_1"}`)

	got, err := m.MergeSocialSignIn(context.Background(), "apple", MergeSocialSignInInput{
		Ticket: "tck_merge_1", Password: "book-club-1", Mode: "session",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 || (*calls)[0].path != "/v3/membership/auth/social/apple/merge" {
		t.Fatalf("calls %#v", *calls)
	}
	want := map[string]any{"ticket": "tck_merge_1", "password": "book-club-1", "mode": "session"}
	if !reflect.DeepEqual((*calls)[0].body, want) {
		t.Errorf("body %#v", (*calls)[0].body)
	}
	if got.SessionId != "sess_1" || got.BearerToken != "" {
		t.Errorf("answer %#v", got)
	}
}

func TestMergeSocialSignInWithoutATicketOrAPasswordFailsBeforeACall(t *testing.T) {
	m, calls := exchangeServer(t, `{}`)

	for _, in := range []MergeSocialSignInInput{
		{Password: "book-club-1"},
		{Ticket: "tck_merge_1"},
		{},
	} {
		if _, err := m.MergeSocialSignIn(context.Background(), "google", in); err == nil {
			t.Errorf("%#v: want an error", in)
		}
	}
	if len(*calls) != 0 {
		t.Errorf("calls: %d", len(*calls))
	}
}

func TestParseSocialSignInReturnReadsAMergeRequiredReturn(t *testing.T) {
	got := ParseSocialSignInReturn(
		"https://app.example.com/oauth/callback?error=merge_required&provider=google&ticket=tck_merge_1&email=o%2A%2A%2A%40example.com")
	want := SocialSignInReturn{Error: "merge_required", Provider: "google", Ticket: "tck_merge_1", Email: "o***@example.com"}
	if got != want {
		t.Errorf("got  %#v\nwant %#v", got, want)
	}
	if !got.MergeRequired() {
		t.Error("MergeRequired() must be true")
	}
	// merge_required without a ticket is just an error; a ticket without the
	// error is not the merge step either.
	for _, back := range []string{"?error=merge_required&provider=google", "?ticket=tck_merge_1&provider=google", "?error=email_in_use"} {
		if ParseSocialSignInReturn(back).MergeRequired() {
			t.Errorf("%q: MergeRequired() must be false", back)
		}
	}
}

func TestCompleteSocialSignInHandsBackTheVerifierOnAMergeRequiredReturnWithoutACall(t *testing.T) {
	m, calls := exchangeServer(t, `{}`)

	res, err := m.CompleteSocialSignIn(context.Background(),
		"https://app.example.com/oauth/callback?error=merge_required&provider=google&ticket=tck_merge_1&email=o%2A%2A%2A%40example.com",
		testVerifier, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 0 {
		t.Fatalf("calls: %d, want none", len(*calls))
	}
	if res.Error != "merge_required" || res.SignedIn() || res.LinkCode != "" || res.Provider != "google" {
		t.Errorf("result %#v", res)
	}
	if !res.MergeRequired() || res.Merge == nil {
		t.Fatalf("Merge must be set: %#v", res)
	}
	want := SocialMergeRequired{Provider: "google", Ticket: "tck_merge_1", Email: "o***@example.com", CodeVerifier: testVerifier}
	if *res.Merge != want {
		t.Errorf("merge  %#v\nwant   %#v", *res.Merge, want)
	}

	// The password typed, the merge goes out with the ticket and that verifier.
	m2, calls2 := exchangeServer(t, `{"bearerToken":"a.b.c","userId":"usr_1"}`)
	token, err := m2.MergeSocialSignIn(context.Background(), res.Merge.Provider, MergeSocialSignInInput{
		Ticket: res.Merge.Ticket, Password: "book-club-1", CodeVerifier: res.Merge.CodeVerifier,
	})
	if err != nil {
		t.Fatal(err)
	}
	wantBody := map[string]any{"ticket": "tck_merge_1", "password": "book-club-1", "codeVerifier": testVerifier}
	if len(*calls2) != 1 || !reflect.DeepEqual((*calls2)[0].body, wantBody) || token.BearerToken != "a.b.c" {
		t.Errorf("calls %#v, token %#v", *calls2, token)
	}
}

func TestCompleteSocialSignInStillReturnsAMergeRequiredWithoutATicketAsAnError(t *testing.T) {
	m, calls := exchangeServer(t, `{}`)

	res, err := m.CompleteSocialSignIn(context.Background(), "?error=merge_required&provider=google", testVerifier, "")
	if err != nil || res.Error != "merge_required" || res.MergeRequired() || len(*calls) != 0 {
		t.Errorf("result %#v, err %v, calls %d", res, err, len(*calls))
	}
}

func TestMergeRequiredOfReadsTheGatewaysIdTokenAnswer(t *testing.T) {
	m, calls := exchangeServerWithStatus(t, http.StatusConflict, mergeRequiredBody)

	_, err := m.SignInWithIdToken(context.Background(), "google", IDTokenSignIn{IDToken: "h.p.s", RawNonce: "n0nce"})
	if err == nil {
		t.Fatal("want the 409")
	}
	if len(*calls) != 1 {
		t.Errorf("calls: %d, want exactly one (no retry of a refused sign-in)", len(*calls))
	}
	var base *norbixerr.Error
	if !stderrors.As(err, &base) || base.Status != http.StatusConflict || base.Code != norbixerr.CodeSocialMergeRequired {
		t.Fatalf("error %#v", err)
	}

	merge, ok := MergeRequiredOf(err)
	if !ok || merge == nil {
		t.Fatalf("MergeRequiredOf: %v, %#v", ok, merge)
	}
	if merge.Provider != "google" || merge.Ticket != "tck_merge_1" || merge.Email != "o***@example.com" || merge.CodeVerifier != "" {
		t.Errorf("merge %#v", merge)
	}
	if !strings.HasPrefix(merge.Message, "This e-mail already has an account") ||
		!strings.HasPrefix(merge.NextStep, "Ask the person for the password of the existing account (o***@example.com)") {
		t.Errorf("words %q / %q", merge.Message, merge.NextStep)
	}
}

func TestMergeRequiredOfIsFalseForEveryOtherError(t *testing.T) {
	m, _ := exchangeServerWithStatus(t, http.StatusBadRequest,
		mergeRefusalBody("CM-ERRORS-MEMBERSHIP-054", "email_in_use", ""))
	_, refused := m.SignInWithIdToken(context.Background(), "google", IDTokenSignIn{IDToken: "h.p.s"})
	if refused == nil {
		t.Fatal("want the 400")
	}
	// A 068 with no ticket anywhere (an answer with no error list, only the
	// top-level code) is not a merge step the app can finish.
	noTicket := norbixerr.FromBody([]byte(`{"responseStatus":{"errorCode":"CM-ERRORS-MEMBERSHIP-068","message":"Merge."}}`), http.StatusConflict)
	for name, err := range map[string]error{
		"email_in_use":  refused,
		"068 no ticket": noTicket,
		"plain":         stderrors.New("boom"),
		"nil":           nil,
		"sdk code":      norbixerr.New("offline", norbixerr.CodeNetwork),
	} {
		if merge, ok := MergeRequiredOf(err); ok || merge != nil {
			t.Errorf("%s: got %#v, %v", name, merge, ok)
		}
		if _, ok := MergeAttemptsLeft(err); ok {
			t.Errorf("%s: MergeAttemptsLeft must be false", name)
		}
	}
}

func TestMergeAttemptsLeftReadsAWrongPasswordAnswerOfTheMergeRoute(t *testing.T) {
	m, calls := exchangeServerWithStatus(t, http.StatusUnauthorized,
		mergeRefusalBody("CM-ERRORS-MEMBERSHIP-069", "wrong_password", `,"AttemptsLeft":"3"`))

	_, err := m.MergeSocialSignIn(context.Background(), "google", MergeSocialSignInInput{
		Ticket: "tck_merge_1", Password: "wrong", CodeVerifier: testVerifier,
	})
	if err == nil {
		t.Fatal("want the 401")
	}
	if len(*calls) != 1 {
		t.Errorf("calls: %d, want exactly one — a retry would burn a password try", len(*calls))
	}
	var auth *norbixerr.AuthenticationError
	if !stderrors.As(err, &auth) || auth.Base.Code != norbixerr.CodeSocialMergeWrongPassword {
		t.Fatalf("error %#v", err)
	}
	if left, ok := MergeAttemptsLeft(err); !ok || left != 3 {
		t.Errorf("attempts left: %d, %v; want 3, true", left, ok)
	}
	if merge, ok := MergeRequiredOf(err); ok || merge != nil {
		t.Errorf("a wrong password is not merge_required: %#v", merge)
	}

	// The fifth wrong password spends the ticket: 0 left.
	m0, _ := exchangeServerWithStatus(t, http.StatusUnauthorized,
		mergeRefusalBody("CM-ERRORS-MEMBERSHIP-069", "wrong_password", `,"AttemptsLeft":"0"`))
	_, err = m0.MergeSocialSignIn(context.Background(), "google", MergeSocialSignInInput{Ticket: "tck_merge_1", Password: "wrong"})
	if left, ok := MergeAttemptsLeft(err); !ok || left != 0 {
		t.Errorf("attempts left: %d, %v; want 0, true", left, ok)
	}
}

func TestMergeSocialSignInSurfacesATicketInvalidRefusal(t *testing.T) {
	m, _ := exchangeServerWithStatus(t, http.StatusBadRequest,
		mergeRefusalBody("CM-ERRORS-MEMBERSHIP-070", "ticket_invalid", ""))

	_, err := m.MergeSocialSignIn(context.Background(), "google", MergeSocialSignInInput{Ticket: "spent", Password: "book-club-1"})
	var base *norbixerr.Error
	if !stderrors.As(err, &base) || base.Code != norbixerr.CodeSocialMergeTicketInvalid || base.Status != http.StatusBadRequest {
		t.Fatalf("error %#v", err)
	}
	if base.Errors[0].Context["Reason"] != "ticket_invalid" {
		t.Errorf("context %#v", base.Errors[0].Context)
	}
}
