package norbix

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	norbixerr "github.com/norbix-code/sdk-go/v2/norbix/errors"
)

// Sign-in code after the password: a project can ask every password sign-in
// for a 6-digit code sent by e-mail (project setting RequireSignInEmailCode).
// The gateway answers the first Login with HTTP 401 and
// CM-ERRORS-MEMBERSHIP-USERS-055; the client sends the same user name and
// password again with the code in meta.signInCode. The answers 055–059 are a
// *errors.SignInCodeError, which is still an *errors.AuthenticationError.
//
// Every case starts its own fake gateway; nothing leaves the process.

// The gateway's own answer for "code needed", byte for byte.
const signInCodeNeededBody = `{"responseStatus":{"errorCode":"CM-ERRORS-MEMBERSHIP-USERS-055","message":"A sign-in code was sent to to•••@bookclub.example. Enter it to finish signing in.","stackTrace":"\n","meta":{"method":"EmailCode","sentTo":"to•••@bookclub.example"}}}`

// signInGateway answers POST /auth with one status and body, and keeps every
// request it got.
type signInGateway struct {
	mu     sync.Mutex
	status int
	answer string
	bodies []string // raw request bodies, in order
	paths  []string
	auth   []string
}

func (g *signInGateway) requests() []string {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]string(nil), g.bodies...)
}

func newSignInClient(t *testing.T, status int, answer string) (*Client, *signInGateway) {
	t.Helper()
	t.Setenv("NORBIX_API_KEY", "")
	t.Setenv("NORBIX_BEARER_TOKEN", "")
	g := &signInGateway{status: status, answer: answer}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		g.mu.Lock()
		g.bodies = append(g.bodies, string(raw))
		g.paths = append(g.paths, r.Method+" "+r.URL.Path)
		g.auth = append(g.auth, r.Header.Get("Authorization"))
		status, answer := g.status, g.answer
		g.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(answer))
	}))
	t.Cleanup(srv.Close)
	c, err := New(Options{ProjectID: "proj_1", BaseURLAPI: srv.URL, BaseURLHub: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	return c, g
}

func tomSignsIn(c *Client, code string) error {
	_, err := c.Login(context.Background(), LoginCredentials{
		UserName: "tom.baker@bookclub.example", Password: "book-club-1", SignInCode: code,
	})
	return err
}

func signInCodeBody(code string) string {
	return fmt.Sprintf(`{"responseStatus":{"errorCode":%q,"message":"Sign-in stopped.","stackTrace":"\n"}}`, code)
}

func TestSignInCodeConstantsAreTheGatewayCodes(t *testing.T) {
	want := map[string]string{
		norbixerr.CodeSignInCodeNeeded:     "CM-ERRORS-MEMBERSHIP-USERS-055",
		norbixerr.CodeSignInCodeWrong:      "CM-ERRORS-MEMBERSHIP-USERS-056",
		norbixerr.CodeSignInCodeLocked:     "CM-ERRORS-MEMBERSHIP-USERS-057",
		norbixerr.CodeSignInCodeTooMany:    "CM-ERRORS-MEMBERSHIP-USERS-058",
		norbixerr.CodeSignInCodeCannotSend: "CM-ERRORS-MEMBERSHIP-USERS-059",
	}
	if len(want) != 5 {
		t.Fatalf("two constants share a value: %v", want)
	}
	for got, code := range want {
		if got != code {
			t.Errorf("constant: got %q want %q", got, code)
		}
	}
}

func TestLoginThatNeedsACodeFailsWithASignInCodeError(t *testing.T) {
	c, g := newSignInClient(t, http.StatusUnauthorized, signInCodeNeededBody)

	err := tomSignsIn(c, "")

	var codeErr *norbixerr.SignInCodeError
	if !stderrors.As(err, &codeErr) {
		t.Fatalf("type: got %T (%v) want *errors.SignInCodeError", err, err)
	}
	if codeErr.Kind != norbixerr.SignInCodeNeeded || string(norbixerr.SignInCodeNeeded) != "codeNeeded" {
		t.Errorf("kind: got %q", codeErr.Kind)
	}
	if codeErr.Method != "EmailCode" {
		t.Errorf("method: got %q", codeErr.Method)
	}
	if codeErr.SentTo != "to•••@bookclub.example" {
		t.Errorf("sentTo: got %q", codeErr.SentTo)
	}
	if codeErr.Base.Code != norbixerr.CodeSignInCodeNeeded {
		t.Errorf("code: got %q", codeErr.Base.Code)
	}
	if codeErr.Base.Status != http.StatusUnauthorized || codeErr.Base.HTTPStatus() != http.StatusUnauthorized {
		t.Errorf("status: got %d", codeErr.Base.Status)
	}
	wantMessage := "A sign-in code was sent to to•••@bookclub.example. Enter it to finish signing in."
	if codeErr.Base.Message != wantMessage {
		t.Errorf("message: got %q", codeErr.Base.Message)
	}
	if string(codeErr.Base.Body) != signInCodeNeededBody {
		t.Errorf("body not kept: %s", codeErr.Base.Body)
	}
	if err.Error() != "CM-ERRORS-MEMBERSHIP-USERS-055 (401): "+wantMessage {
		t.Errorf("Error(): got %q", err.Error())
	}
	if !norbixerr.IsSignInCode(err) {
		t.Error("IsSignInCode: got false")
	}

	// Nobody is signed in, and the sign-in was sent once: a second request
	// would e-mail a second code.
	if c.BearerToken() != "" {
		t.Errorf("a token was stored: %q", c.BearerToken())
	}
	if got := g.requests(); len(got) != 1 {
		t.Fatalf("requests: got %d want 1", len(got))
	}
	if g.paths[0] != "POST /auth" || g.auth[0] != "" {
		t.Errorf("request: got %q with Authorization %q", g.paths[0], g.auth[0])
	}
}

func TestASignInCodeErrorIsStillAnAuthenticationErrorAndAnError(t *testing.T) {
	c, _ := newSignInClient(t, http.StatusUnauthorized, signInCodeNeededBody)
	err := tomSignsIn(c, "")

	for name, e := range map[string]error{"plain": err, "wrapped": fmt.Errorf("sign in: %w", err)} {
		var auth *norbixerr.AuthenticationError
		if !stderrors.As(e, &auth) {
			t.Fatalf("%s: not an *errors.AuthenticationError: %T", name, e)
		}
		if auth.Base.Code != norbixerr.CodeSignInCodeNeeded || auth.Base.Status != http.StatusUnauthorized {
			t.Errorf("%s: auth error: got %q (%d)", name, auth.Base.Code, auth.Base.Status)
		}
		var base *norbixerr.Error
		if !stderrors.As(e, &base) {
			t.Fatalf("%s: not an *errors.Error: %T", name, e)
		}
		var codeErr *norbixerr.SignInCodeError
		if !stderrors.As(e, &codeErr) || codeErr.Base != base || auth.Base != base {
			t.Errorf("%s: the three views do not share one *Error", name)
		}
		if !norbixerr.IsSignInCode(e) {
			t.Errorf("%s: IsSignInCode: got false", name)
		}
		if norbixerr.IsEmailNotVerified(e) {
			t.Errorf("%s: IsEmailNotVerified: got true", name)
		}
	}
}

func TestTheOtherSignInCodeAnswersHaveTheirKind(t *testing.T) {
	cases := []struct {
		code string
		kind norbixerr.SignInCodeKind
		text string
	}{
		{norbixerr.CodeSignInCodeWrong, norbixerr.SignInCodeWrong, "wrongCode"},
		{norbixerr.CodeSignInCodeLocked, norbixerr.SignInCodeLocked, "locked"},
		{norbixerr.CodeSignInCodeTooMany, norbixerr.SignInCodeTooMany, "tooManyCodes"},
		{norbixerr.CodeSignInCodeCannotSend, norbixerr.SignInCodeCannotSend, "cannotSend"},
	}
	for _, tc := range cases {
		c, g := newSignInClient(t, http.StatusUnauthorized, signInCodeBody(tc.code))
		err := tomSignsIn(c, "123456")

		var codeErr *norbixerr.SignInCodeError
		if !stderrors.As(err, &codeErr) {
			t.Fatalf("%s: type: got %T", tc.code, err)
		}
		if codeErr.Kind != tc.kind || string(codeErr.Kind) != tc.text {
			t.Errorf("%s: kind: got %q want %q", tc.code, codeErr.Kind, tc.text)
		}
		if codeErr.Method != "" || codeErr.SentTo != "" {
			t.Errorf("%s: method %q / sentTo %q, want none", tc.code, codeErr.Method, codeErr.SentTo)
		}
		if codeErr.Base.Code != tc.code || codeErr.Base.Status != http.StatusUnauthorized {
			t.Errorf("%s: got %q (%d)", tc.code, codeErr.Base.Code, codeErr.Base.Status)
		}
		if got := g.requests(); len(got) != 1 {
			t.Errorf("%s: requests: got %d want 1", tc.code, len(got))
		}
	}
}

func TestASignInCodeAnswerInTheErrorListIsRecognisedWithItsContext(t *testing.T) {
	c, _ := newSignInClient(t, http.StatusUnauthorized, `{"responseStatus":{"isSuccess":false,"errors":[
		{"errorCode":"CM-ERRORS-MEMBERSHIP-USERS-055","message":"A sign-in code was sent.",
		 "context":{"method":"EmailCode","sentTo":"an•••@bookclub.example"}}]}}`)

	var codeErr *norbixerr.SignInCodeError
	if err := tomSignsIn(c, ""); !stderrors.As(err, &codeErr) {
		t.Fatalf("type: got %T", err)
	}
	if codeErr.Kind != norbixerr.SignInCodeNeeded || codeErr.Method != "EmailCode" || codeErr.SentTo != "an•••@bookclub.example" {
		t.Errorf("got %+v", codeErr)
	}
	if len(codeErr.Base.Errors) != 1 {
		t.Errorf("error list not kept: %v", codeErr.Base.Errors)
	}
}

func TestAWrongPasswordStaysAPlainAuthenticationError(t *testing.T) {
	c, g := newSignInClient(t, http.StatusUnauthorized,
		`{"responseStatus":{"errorCode":"Unauthorized","message":"Invalid Username or Password","stackTrace":"\n"}}`)

	err := tomSignsIn(c, "")

	if _, ok := err.(*norbixerr.AuthenticationError); !ok {
		t.Fatalf("type: got %T want *errors.AuthenticationError", err)
	}
	var codeErr *norbixerr.SignInCodeError
	if stderrors.As(err, &codeErr) || norbixerr.IsSignInCode(err) {
		t.Errorf("a wrong password is not a sign-in code answer: %v", err)
	}
	if base := baseError(t, err); base.Code != "Unauthorized" || base.Message != "Invalid Username or Password" {
		t.Errorf("got %q / %q", base.Code, base.Message)
	}
	if got := g.requests(); len(got) != 1 {
		t.Errorf("requests: got %d want 1", len(got))
	}
}

func TestASignInCodeCodeOutsideA401IsNotASignInCodeError(t *testing.T) {
	c, _ := newSignInClient(t, http.StatusBadRequest, signInCodeBody(norbixerr.CodeSignInCodeWrong))

	err := tomSignsIn(c, "123456")
	if norbixerr.IsSignInCode(err) {
		t.Errorf("a 400 is not a sign-in code answer: %T", err)
	}
	if _, ok := err.(*norbixerr.ValidationError); !ok {
		t.Errorf("type: got %T want *errors.ValidationError", err)
	}
	if norbixerr.IsSignInCode(nil) || norbixerr.IsSignInCode(stderrors.New(norbixerr.CodeSignInCodeNeeded)) {
		t.Error("IsSignInCode: nil and a plain error are not sign-in code answers")
	}
}

func TestLoginWithACodeSendsItInMeta(t *testing.T) {
	c, g := newSignInClient(t, http.StatusOK, `{"bearerToken":"jwt_signed_in","userId":"u_1"}`)

	if err := tomSignsIn(c, "123456"); err != nil {
		t.Fatal(err)
	}
	if c.BearerToken() != "jwt_signed_in" {
		t.Errorf("login token not stored: %q", c.BearerToken())
	}
	got := g.requests()
	if len(got) != 1 {
		t.Fatalf("requests: got %d want 1", len(got))
	}
	want := `{"meta":{"signInCode":"123456"},"password":"book-club-1","provider":"credentials","rememberMe":false,"userName":"tom.baker@bookclub.example"}`
	if got[0] != want {
		t.Errorf("body:\n got %s\nwant %s", got[0], want)
	}
	var body map[string]any
	if err := json.Unmarshal([]byte(got[0]), &body); err != nil {
		t.Fatal(err)
	}
	if _, top := body["signInCode"]; top {
		t.Error("signInCode must travel in meta only")
	}
}

func TestLoginWithoutACodeSendsTheSameBodyAsBefore(t *testing.T) {
	c, g := newSignInClient(t, http.StatusOK, `{"bearerToken":"jwt_signed_in","userId":"u_1"}`)

	if err := tomSignsIn(c, ""); err != nil {
		t.Fatal(err)
	}
	want := `{"password":"book-club-1","provider":"credentials","rememberMe":false,"userName":"tom.baker@bookclub.example"}`
	if got := g.requests(); len(got) != 1 || got[0] != want {
		t.Errorf("body:\n got %v\nwant %s", got, want)
	}
}

func TestTheTwoStepsOfASignInWithACode(t *testing.T) {
	c, g := newSignInClient(t, http.StatusUnauthorized, signInCodeNeededBody)

	err := tomSignsIn(c, "")
	var codeErr *norbixerr.SignInCodeError
	if !stderrors.As(err, &codeErr) || codeErr.Kind != norbixerr.SignInCodeNeeded {
		t.Fatalf("first step: got %v", err)
	}

	g.mu.Lock()
	g.status, g.answer = http.StatusOK, `{"bearerToken":"jwt_signed_in","userId":"u_1"}`
	g.mu.Unlock()
	if err := tomSignsIn(c, "123456"); err != nil {
		t.Fatalf("second step: %v", err)
	}

	got := g.requests()
	if len(got) != 2 {
		t.Fatalf("requests: got %d want 2", len(got))
	}
	var first, second map[string]any
	_ = json.Unmarshal([]byte(got[0]), &first)
	_ = json.Unmarshal([]byte(got[1]), &second)
	if _, has := first["meta"]; has {
		t.Errorf("first request carries meta: %s", got[0])
	}
	meta, _ := second["meta"].(map[string]any)
	if meta["signInCode"] != "123456" || len(meta) != 1 {
		t.Errorf("second request meta: got %v", second["meta"])
	}
	for _, key := range []string{"userName", "password", "provider", "rememberMe"} {
		if first[key] != second[key] {
			t.Errorf("%s changed between the steps: %v -> %v", key, first[key], second[key])
		}
	}
	if c.BearerToken() != "jwt_signed_in" {
		t.Errorf("not signed in after the second step: %q", c.BearerToken())
	}
}

func TestAPIAndHubClientLoginSendTheCodeToo(t *testing.T) {
	t.Setenv("NORBIX_API_KEY", "")
	t.Setenv("NORBIX_BEARER_TOKEN", "")
	var mu sync.Mutex
	var bodies []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		mu.Lock()
		bodies = append(bodies, string(raw))
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(signInCodeBody(norbixerr.CodeSignInCodeWrong)))
	}))
	t.Cleanup(srv.Close)
	opts := Options{ProjectID: "proj_1", BaseURLAPI: srv.URL, BaseURLHub: srv.URL}
	creds := LoginCredentials{UserName: "anna@bookclub.example", Password: "book-club-2", SignInCode: "654321"}

	apiClient, err := NewAPI(opts)
	if err != nil {
		t.Fatal(err)
	}
	hubClient, err := NewHub(opts)
	if err != nil {
		t.Fatal(err)
	}
	_, apiErr := apiClient.Login(context.Background(), creds)
	_, hubErr := hubClient.Login(context.Background(), creds)

	for name, e := range map[string]error{"api": apiErr, "hub": hubErr} {
		var codeErr *norbixerr.SignInCodeError
		if !stderrors.As(e, &codeErr) || codeErr.Kind != norbixerr.SignInCodeWrong {
			t.Errorf("%s: got %T (%v)", name, e, e)
		}
	}
	want := `{"meta":{"signInCode":"654321"},"password":"book-club-2","provider":"credentials","rememberMe":false,"userName":"anna@bookclub.example"}`
	if len(bodies) != 2 || bodies[0] != want || bodies[1] != want {
		t.Errorf("bodies: got %v", bodies)
	}
}

func TestASignInCodeErrorKeepsTheRetryAfterHeader(t *testing.T) {
	err := norbixerr.FromResponse([]byte(signInCodeBody(norbixerr.CodeSignInCodeLocked)),
		http.StatusUnauthorized, http.Header{"Retry-After": []string{"1800"}})

	var codeErr *norbixerr.SignInCodeError
	if !stderrors.As(err, &codeErr) || codeErr.Kind != norbixerr.SignInCodeLocked {
		t.Fatalf("got %T (%v)", err, err)
	}
	if codeErr.Base.RetryAfterSeconds == nil || *codeErr.Base.RetryAfterSeconds != 1800 {
		t.Errorf("RetryAfterSeconds: got %v", codeErr.Base.RetryAfterSeconds)
	}
}
