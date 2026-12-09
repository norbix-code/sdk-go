package api

import (
	"context"
	"encoding/json"
	stderrors "errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/norbix-code/sdk-go/v2/norbix/api/dtos"
	norbixerr "github.com/norbix-code/sdk-go/v2/norbix/errors"
	"github.com/norbix-code/sdk-go/v2/norbix/internal/transport"
)

// The eleven workflow (beta) routes on the API (gateway campaign
// audit/workflows, docs/architecture/Code.Workflows.md §7, item
// gw-wait-notify; the run routes since the Code + Scheduler coverage
// campaign, as in sdk-ts), the Marketplace function invoke (Code.Marketplace.md
// §8, as in sdk-ts 4.90.0) and the module method that calls each one. Each case
// asserts the verb, the fully-resolved path (version substituted, ids
// filled), the query string and the JSON body. The hub base URL is invalid,
// so a route sent to the wrong host fails here.
//
// Nothing leaves the process: every call goes to a local test server.

const (
	testAPIWorkflowID    = "wf_3kQ9mZ2vXc8LpR4wT7yH1n"
	testAPIWorkflowRunID = "wfr_4hT2b9QkLm3XcT1yRfGh7a"
	testAPIResumeToken   = "signed.resume.token"
	testAPIFunctionID    = "func_4hT2b9QkLm3XcT1yRfGh7a"
)

type apiCodeCase struct {
	name  string
	verb  string
	path  string
	query url.Values     // nil: no query string expected
	body  map[string]any // nil: no body expected
	call  func(ctx context.Context, m *CodeModule) error
}

func apiCodeCases() []apiCodeCase {
	resume := map[string]any{"stepId": "approve", "decision": "approved", "payload": map[string]any{"note": "ok"}}
	invoke := map[string]any{"payload": map[string]any{"orderId": "ord_1"}, "waitSeconds": 10, "runVersion": "draft"}
	byKey := map[string]any{"key": "order-ord_1", "decision": "rejected"}
	retry := map[string]any{"stepId": "charge"}
	cancel := map[string]any{"reason": "duplicate order"}
	marketplace := map[string]any{"payload": map[string]any{"text": "house", "target": "lt"}}
	return []apiCodeCase{
		{"GetCodeWorkflowWaitingRuns", http.MethodGet, "/v2/code/workflows/runs",
			url.Values{"assignee": {"me"}, "pageSize": {"20"}, "waitingKind": {"approval"}}, nil,
			func(ctx context.Context, m *CodeModule) error {
				return m.GetCodeWorkflowWaitingRuns(ctx, map[string]any{"assignee": "me", "waitingKind": "approval", "pageSize": 20}, nil)
			}},
		{"ResumeCodeWorkflowRun", http.MethodPost, "/v2/code/workflows/runs/" + testAPIWorkflowRunID + "/resume", nil, resume,
			func(ctx context.Context, m *CodeModule) error {
				return m.ResumeCodeWorkflowRun(ctx, testAPIWorkflowRunID, resume, nil)
			}},
		{"OpenCodeWorkflowResumeLink", http.MethodGet, "/v2/code/workflows/resume/" + testAPIResumeToken, nil, nil,
			func(ctx context.Context, m *CodeModule) error {
				return m.OpenCodeWorkflowResumeLink(ctx, testAPIResumeToken, nil, nil)
			}},
		{"UseCodeWorkflowResumeLink", http.MethodPost, "/v2/code/workflows/resume/" + testAPIResumeToken, nil, nil,
			func(ctx context.Context, m *CodeModule) error {
				return m.UseCodeWorkflowResumeLink(ctx, testAPIResumeToken, nil, nil)
			}},
		{"InvokeCodeWorkflow", http.MethodPost, "/v2/code/workflows/" + testAPIWorkflowID + "/invoke", nil, invoke,
			func(ctx context.Context, m *CodeModule) error {
				return m.InvokeCodeWorkflow(ctx, testAPIWorkflowID, invoke, nil)
			}},
		{"GetCodeWorkflowRuns", http.MethodGet, "/v2/code/workflows/" + testAPIWorkflowID + "/runs",
			url.Values{"pageSize": {"50"}, "status": {"failed"}}, nil,
			func(ctx context.Context, m *CodeModule) error {
				return m.GetCodeWorkflowRuns(ctx, testAPIWorkflowID, map[string]any{"status": "failed", "pageSize": 50}, nil)
			}},
		{"GetCodeWorkflowRuns workflowVersion", http.MethodGet, "/v2/code/workflows/" + testAPIWorkflowID + "/runs",
			url.Values{"workflowVersion": {"3"}}, nil,
			func(ctx context.Context, m *CodeModule) error {
				return m.GetCodeWorkflowRuns(ctx, testAPIWorkflowID, map[string]any{"workflowVersion": 3}, nil)
			}},
		{"GetCodeWorkflowRun", http.MethodGet, "/v2/code/workflows/runs/" + testAPIWorkflowRunID, nil, nil,
			func(ctx context.Context, m *CodeModule) error {
				return m.GetCodeWorkflowRun(ctx, testAPIWorkflowRunID, nil, nil)
			}},
		{"GetCodeWorkflowRunLogs", http.MethodGet, "/v2/code/workflows/runs/" + testAPIWorkflowRunID + "/logs",
			url.Values{"level": {"error"}, "stepId": {"approve"}}, nil,
			func(ctx context.Context, m *CodeModule) error {
				return m.GetCodeWorkflowRunLogs(ctx, testAPIWorkflowRunID, map[string]any{"stepId": "approve", "level": "error"}, nil)
			}},
		{"ResumeCodeWorkflowRunByKey", http.MethodPost, "/v2/code/workflows/" + testAPIWorkflowID + "/resume", nil, byKey,
			func(ctx context.Context, m *CodeModule) error {
				return m.ResumeCodeWorkflowRunByKey(ctx, testAPIWorkflowID, byKey, nil)
			}},
		{"RetryCodeWorkflowRunStep", http.MethodPost, "/v2/code/workflows/runs/" + testAPIWorkflowRunID + "/retry", nil, retry,
			func(ctx context.Context, m *CodeModule) error {
				return m.RetryCodeWorkflowRunStep(ctx, testAPIWorkflowRunID, retry, nil)
			}},
		{"CancelCodeWorkflowRun", http.MethodPost, "/v2/code/workflows/runs/" + testAPIWorkflowRunID + "/cancel", nil, cancel,
			func(ctx context.Context, m *CodeModule) error {
				return m.CancelCodeWorkflowRun(ctx, testAPIWorkflowRunID, cancel, nil)
			}},
		{"InvokeMarketplaceFunction", http.MethodPost, "/v2/code/marketplace/functions/" + testAPIFunctionID + "/invoke", nil, marketplace,
			func(ctx context.Context, m *CodeModule) error {
				return m.InvokeMarketplaceFunction(ctx, testAPIFunctionID, marketplace, nil)
			}},
	}
}

func newAPICodeTestModule(baseURL, apiKey string) *CodeModule {
	return &CodeModule{t: transport.New(&transport.Config{
		ProjectID:  "proj_1",
		APIKey:     apiKey,
		BaseURLAPI: baseURL,
		BaseURLHub: "http://hub.invalid",
		APIVersion: "v2",
		HubVersion: "v2",
		Timeout:    5 * time.Second,
		Env:        "PROD",
	}, nil)}
}

func TestAPICodeWorkflowEndpointsHitTheExpectedRoute(t *testing.T) {
	for _, c := range apiCodeCases() {
		t.Run(c.name, func(t *testing.T) {
			var gotMethod, gotPath, gotRawQuery string
			var gotBody []byte
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotMethod = r.Method
				gotPath = r.URL.Path
				gotRawQuery = r.URL.RawQuery
				gotBody, _ = io.ReadAll(r.Body)
				w.WriteHeader(http.StatusNoContent)
			}))
			defer srv.Close()

			if err := c.call(context.Background(), newAPICodeTestModule(srv.URL, "key_1")); err != nil {
				t.Fatalf("%s: unexpected error: %v", c.name, err)
			}
			if gotMethod != c.verb {
				t.Errorf("verb: got %q want %q", gotMethod, c.verb)
			}
			if gotPath != c.path {
				t.Errorf("path: got %q want %q", gotPath, c.path)
			}
			if c.query == nil && gotRawQuery != "" {
				t.Errorf("query: got %q want none", gotRawQuery)
			}
			if c.query != nil {
				gotQuery, _ := url.ParseQuery(gotRawQuery)
				gq, _ := json.Marshal(gotQuery)
				wq, _ := json.Marshal(c.query)
				if string(gq) != string(wq) {
					t.Errorf("query: got %s want %s", gq, wq)
				}
			}
			if c.body == nil {
				if len(gotBody) != 0 {
					t.Errorf("body: got %s want none", gotBody)
				}
				return
			}
			var got map[string]any
			if err := json.Unmarshal(gotBody, &got); err != nil {
				t.Fatalf("body is not JSON: %v (%s)", err, gotBody)
			}
			gb, _ := json.Marshal(got)
			wb, _ := json.Marshal(c.body)
			if string(gb) != string(wb) {
				t.Errorf("body: got %s want %s", gb, wb)
			}
		})
	}
}

// The signed resume link needs no session: an app with no API key and no
// signed-in user still sends both link routes, with no Authorization header.
func TestAPICodeWorkflowResumeLinkNeedsNoSignIn(t *testing.T) {
	calls := []apiCodeCase{apiCodeCases()[2], apiCodeCases()[3]}
	for _, c := range calls {
		t.Run(c.name, func(t *testing.T) {
			var gotPath string
			var sawAuth bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotPath = r.URL.Path
				_, sawAuth = r.Header["Authorization"]
				w.WriteHeader(http.StatusNoContent)
			}))
			defer srv.Close()

			if err := c.call(context.Background(), newAPICodeTestModule(srv.URL, "")); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if gotPath != c.path {
				t.Errorf("path: got %q want %q", gotPath, c.path)
			}
			if sawAuth {
				t.Error("authorization header sent without credentials")
			}
		})
	}
}

// Without a key the project routes still refuse before sending: only the
// link routes are public.
func TestAPICodeWorkflowInboxNeedsSignIn(t *testing.T) {
	m := newAPICodeTestModule("http://127.0.0.1:1", "")
	if err := m.GetCodeWorkflowWaitingRuns(context.Background(), nil, nil); err == nil {
		t.Fatal("expected a not-authenticated error")
	}
}

func TestAPICodeSurfaceSize(t *testing.T) {
	// One case per route; a name with a space is an extra case for a query
	// option of a route already counted (workflowVersion).
	const want = 12
	got := 0
	for _, c := range apiCodeCases() {
		if !strings.Contains(c.name, " ") {
			got++
		}
	}
	if got != want {
		t.Errorf("api code case count: got %d want %d", got, want)
	}
	if got := reflect.TypeOf(&CodeModule{}).NumMethod(); got != want {
		t.Errorf("api CodeModule method count: got %d want %d", got, want)
	}
}

// One user is over a built-in's per-user limit: the gateway answers 429
// CM-ERRORS-MARKETPLACE-055 with Retry-After. The SDK hands back a
// RateLimitError carrying the code, the message and the seconds, after one
// request — a POST is not resent, so the call is not paid twice.
func TestAPICodeInvokeMarketplaceFunctionOverAUsersLimit(t *testing.T) {
	const limit = "One user may call this function 30 times a minute, and that is used up. Try again in 41 seconds."
	var calls int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&calls, 1)
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Retry-After", "41")
		w.WriteHeader(http.StatusTooManyRequests)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"isSuccess": false,
			"output":    map[string]any{"reason": "limit", "message": limit},
			"responseStatus": map[string]any{
				"errorCode": "CM-ERRORS-MARKETPLACE-055",
				"message":   limit,
				"errors": []any{map[string]any{
					"errorCode": "CM-ERRORS-MARKETPLACE-055",
					"message":   limit,
					"context":   map[string]any{"Limit": "perMinute", "Max": "30"},
				}},
			},
		})
	}))
	defer srv.Close()

	var out dtos.InvokeMarketplaceFunctionResponse
	err := newAPICodeTestModule(srv.URL, "key_1").InvokeMarketplaceFunction(context.Background(), testAPIFunctionID,
		map[string]any{"payload": map[string]any{"text": "house", "target": "lt"}}, &out)

	var rl *norbixerr.RateLimitError
	if !stderrors.As(err, &rl) {
		t.Fatalf("error: got %T %v, want *errors.RateLimitError", err, err)
	}
	if rl.Base.Status != http.StatusTooManyRequests || rl.Base.Code != "CM-ERRORS-MARKETPLACE-055" || rl.Base.Message != limit {
		t.Errorf("error: got status %d code %q message %q", rl.Base.Status, rl.Base.Code, rl.Base.Message)
	}
	if got := rl.RetryAfterSeconds(); got == nil || *got != 41 {
		t.Errorf("RetryAfterSeconds(): got %v want 41", got)
	}
	if n := atomic.LoadInt32(&calls); n != 1 {
		t.Errorf("calls: got %d want 1 (a POST is not resent)", n)
	}
}
