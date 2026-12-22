// Package transport is the shared HTTP layer for the Norbix SDK.
//
// It mirrors the Python/JS transports: it injects auth + scope headers
// (norbix-project-id, norbix-account-id, norbix-env, nb-region), builds URLs from a
// templated path, serialises GET/DELETE params as the query string and
// POST/PUT/PATCH params as a JSON body, and retries idempotent requests on
// 429 / 5xx with exponential backoff.
package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"sync"
	"time"

	norbixerr "github.com/norbix-code/sdk-go/v2/norbix/errors"
)

// Target selects which base URL a request goes to.
type Target string

const (
	TargetAPI Target = "api"
	TargetHub Target = "hub"
)

// Scope describes the authentication requirement of an endpoint.
type Scope string

const (
	ScopeProject         Scope = "project"
	ScopeAccount         Scope = "account"
	ScopeUnauthenticated Scope = "unauthenticated"
	// ScopeOptional: auth is sent when the client has a token, never
	// required — used by the signed notification preview links.
	ScopeOptional Scope = "optional"
)

const (
	defaultMaxRetries = 3
	baseRetryDelay    = 250 * time.Millisecond
)

var idempotentVerbs = map[string]bool{http.MethodGet: true, http.MethodDelete: true}

// Config holds resolved client configuration. Fields the auth helpers mutate
// (bearer token, region, env, scope) are updated in place by the client.
type Config struct {
	APIKey      string
	BearerToken string
	// KeyBlocked stops the API key from standing in for a missing bearer
	// token. Set by a sign-out and for a function event's run-as client;
	// cleared by SetAPIKey. Guarded by Transport.mu.
	KeyBlocked bool
	ProjectID  string
	AccountID  string

	BaseURLAPI string
	BaseURLHub string
	APIVersion string
	HubVersion string

	Timeout time.Duration
	Env     string
	Region  string

	// Whether each base URL is the SDK default. Only a default gets the region
	// subdomain. BaseURLAPI is kept as given (or composed); each API call goes
	// to ProjectAPIBaseURL of it (see apiBase), browser links to its shared
	// form (NavigationURL).
	BaseURLAPIIsDefault bool
	BaseURLHubIsDefault bool

	DefaultHeaders map[string]string

	// OnSessionToken is called after the client swapped in a fresh bearer
	// token from the norbix-session-token answer header, so the app can save
	// it. Optional.
	OnSessionToken func(token string)
}

// SessionTokenHeader is the answer header that carries a fresh project
// sign-in token once the one sent is past half its window.
const SessionTokenHeader = "norbix-session-token"

// Transport performs requests against the Norbix API and Hub.
type Transport struct {
	Cfg    *Config
	client *http.Client
	// mu guards Cfg.BearerToken: an answer can replace it while other calls
	// on the same client read it.
	mu sync.Mutex
}

// BearerToken returns the stored bearer token.
func (t *Transport) BearerToken() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.Cfg.BearerToken
}

// SetBearerToken replaces the stored bearer token ("" clears it). Clearing a
// token the client held is a sign-out: from then on the API key is not used
// either (see credentials), until SetAPIKey gives one again.
func (t *Transport) SetBearerToken(token string) {
	t.mu.Lock()
	if token == "" && t.Cfg.BearerToken != "" {
		t.Cfg.KeyBlocked = true
	}
	t.Cfg.BearerToken = token
	t.mu.Unlock()
}

// SetAPIKey replaces the API key and allows it again after a sign-out.
func (t *Transport) SetAPIKey(key string) {
	t.mu.Lock()
	t.Cfg.APIKey = key
	t.Cfg.KeyBlocked = false
	t.mu.Unlock()
}

// credentials returns what a call may send: the stored bearer token, and the
// API key to use when there is no token. The key is "" for a client that
// acts for a person whose token is gone (signed out, or a function event
// without a run-as token): such a call must fail as not signed in, never run
// with the server's key.
func (t *Transport) credentials() (bearer, apiKey string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.Cfg.KeyBlocked {
		return t.Cfg.BearerToken, ""
	}
	return t.Cfg.BearerToken, t.Cfg.APIKey
}

// HasCredentials reports whether a call would carry a token or a key.
func (t *Transport) HasCredentials() bool {
	bearer, key := t.credentials()
	return bearer != "" || key != ""
}

// swapSessionToken applies the norbix-session-token answer header. sent is
// the stored bearer token this request carried ("" when it carried an API
// key, a per-call token or nothing). The token is replaced only when the
// header has a value and the stored token is still the one sent, so an
// answer that arrives after Logout or SetBearerToken changes nothing.
func (t *Transport) swapSessionToken(sent string, h http.Header) {
	if sent == "" || h == nil {
		return
	}
	fresh := strings.TrimSpace(h.Get(SessionTokenHeader))
	if fresh == "" || fresh == sent {
		return
	}
	t.mu.Lock()
	if t.Cfg.BearerToken != sent {
		t.mu.Unlock()
		return
	}
	t.Cfg.BearerToken = fresh
	t.mu.Unlock()
	if t.Cfg.OnSessionToken != nil {
		t.Cfg.OnSessionToken(fresh)
	}
}

// New builds a Transport. Pass a nil http.Client to use a default one.
func New(cfg *Config, client *http.Client) *Transport {
	if client == nil {
		client = &http.Client{}
	}
	return &Transport{Cfg: cfg, client: client}
}

// Request is a single SDK call. Module methods build one of these.
type Request struct {
	Target     Target
	Path       string
	Method     string
	PathParams map[string]string
	// Body is sent as JSON for write verbs and as the query string for GET/DELETE.
	Body  map[string]any
	Scope Scope
	// Headers are extra request headers for this call only (for example
	// Mcp-Session-Id on the developer MCP endpoint). They are applied after
	// DefaultHeaders and before the auth / scope headers, so they never
	// replace Authorization or norbix-project-id.
	Headers map[string]string

	// Per-call overrides (empty means "use client default").
	Timeout     time.Duration
	BearerToken string
	Env         string
	Region      string
}

// rawResponse is the fully-buffered result of a request attempt.
type rawResponse struct {
	status  int
	body    []byte
	headers http.Header
}

// Send executes req and decodes the JSON response into out (which may be nil
// to discard the body, or a *map[string]any / pointer to a typed struct).
//
// Pass a *[]byte as out for an endpoint that answers with a file rather than
// a document — the raw bytes are copied into it and nothing is parsed.
func (t *Transport) Send(ctx context.Context, req Request, out any) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if req.Scope == ScopeAccount && t.Cfg.AccountID == "" {
		return norbixerr.New(
			"This endpoint is account-scoped. Configure AccountID on the client.",
			norbixerr.CodeAccountScope,
		)
	}

	base := t.apiBase()
	version := t.Cfg.APIVersion
	if req.Target == TargetHub {
		base = t.Cfg.BaseURLHub
		version = t.Cfg.HubVersion
	}

	urlStr, body, err := buildURLAndBody(base, req.Path, version, req.Method, req.PathParams, req.Body)
	if err != nil {
		return err
	}

	headers, sentToken, err := t.requestHeaders(req, "application/json")
	if err != nil {
		return err
	}

	if body != nil {
		headers["Content-Type"] = "application/json"
	}

	timeout := req.Timeout
	if timeout == 0 {
		timeout = t.Cfg.Timeout
	}

	resp, err := t.doWithRetries(ctx, req.Method, urlStr, headers, body, timeout)
	if err != nil {
		return norbixerr.New(err.Error(), norbixerr.CodeNetwork).WithWrapped(err)
	}
	t.swapSessionToken(sentToken, resp.headers)

	if resp.status >= 400 {
		return norbixerr.FromResponse(resp.body, resp.status, resp.headers)
	}

	// An endpoint that answers with a file, not a document: hand the bytes
	// over untouched. Without this a caller could only ever get "failed to
	// decode response", because a PDF is not JSON (10b-files slice SDK-2).
	// Those answers are not JSON, so the isSuccess check below does not apply
	// to them.
	if raw, ok := out.(*[]byte); ok {
		*raw = resp.body
		return nil
	}

	// A 2xx does not mean the call worked: the gateway answers a business
	// refusal with HTTP 200 and responseStatus.isSuccess=false, and that is a
	// failure the caller must see (10b-files, issue #67).
	if norbixerr.SaysItFailed(resp.body) {
		return norbixerr.FromResponse(resp.body, resp.status, resp.headers)
	}

	if out == nil || resp.status == http.StatusNoContent || len(resp.body) == 0 {
		return nil
	}
	if err := json.Unmarshal(resp.body, out); err != nil {
		return norbixerr.New("failed to decode response: "+err.Error(), norbixerr.CodeError).WithWrapped(err)
	}
	return nil
}

// requestHeaders builds the headers of one call: Accept, the client's default
// headers, the call's own extra headers, then auth and the project / account /
// env / region selectors (the same for Send and Stream). sentToken is the
// stored bearer token the call carries, "" for an API key, a per-call token
// or no auth (see swapSessionToken).
func (t *Transport) requestHeaders(req Request, accept string) (headers map[string]string, sentToken string, err error) {
	headers = map[string]string{"Accept": accept}
	for k, v := range t.Cfg.DefaultHeaders {
		headers[k] = v
	}
	for k, v := range req.Headers {
		headers[k] = v
	}

	if req.Scope != ScopeUnauthenticated {
		token := req.BearerToken
		if token == "" {
			var apiKey string
			token, apiKey = t.credentials()
			sentToken = token
			if token == "" {
				token = apiKey
			}
		}
		if token == "" && req.Scope != ScopeOptional {
			return nil, "", norbixerr.New(
				"Not authenticated. Provide APIKey / BearerToken or login first.",
				norbixerr.CodeNotAuthenticated,
			)
		}
		if token != "" {
			headers["Authorization"] = "Bearer " + token
		}
	}

	headers["norbix-project-id"] = t.Cfg.ProjectID
	if t.Cfg.AccountID != "" {
		headers["norbix-account-id"] = t.Cfg.AccountID
	}

	// Environment selector: per-call override wins; "PROD" is the backend
	// default so the header is omitted for it.
	env := req.Env
	if env == "" {
		env = t.Cfg.Env
	}
	if env != "" && env != "PROD" {
		headers["norbix-env"] = env
	}

	// Region selector: per-call override wins; no default region exists, so the
	// header is omitted when unset.
	region := req.Region
	if region == "" {
		region = t.Cfg.Region
	}
	if region != "" {
		headers["nb-region"] = region
	}
	return headers, sentToken, nil
}

func (t *Transport) doWithRetries(
	ctx context.Context,
	method, urlStr string,
	headers map[string]string,
	body []byte,
	timeout time.Duration,
) (*rawResponse, error) {
	var last *rawResponse
	for attempt := 0; attempt < defaultMaxRetries; attempt++ {
		raw, err := t.doOnce(ctx, method, urlStr, headers, body, timeout)
		if err != nil {
			// Network/timeout error: retry only idempotent verbs.
			if !idempotentVerbs[method] || attempt >= defaultMaxRetries-1 {
				return nil, err
			}
			if sleepErr := backoff(ctx, attempt); sleepErr != nil {
				return nil, sleepErr
			}
			continue
		}
		last = raw
		if raw.status < 400 {
			return raw, nil
		}
		if raw.status < 500 && raw.status != 429 {
			return raw, nil
		}
		if !idempotentVerbs[method] || attempt >= defaultMaxRetries-1 {
			return raw, nil
		}
		if sleepErr := backoff(ctx, attempt); sleepErr != nil {
			return nil, sleepErr
		}
	}
	return last, nil
}

// doOnce performs a single request and buffers the whole body so the per-attempt
// timeout context can be released safely.
func (t *Transport) doOnce(
	ctx context.Context,
	method, urlStr string,
	headers map[string]string,
	body []byte,
	timeout time.Duration,
) (*rawResponse, error) {
	reqCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}
	httpReq, err := http.NewRequestWithContext(reqCtx, method, urlStr, reader)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		httpReq.Header.Set(k, v)
	}

	resp, err := t.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	buf, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	return &rawResponse{status: resp.StatusCode, body: buf, headers: resp.Header}, nil
}

func backoff(ctx context.Context, attempt int) error {
	delay := time.Duration(float64(baseRetryDelay)*pow2(attempt)) +
		time.Duration(rand.Int63n(int64(100*time.Millisecond)))
	select {
	case <-time.After(delay):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func pow2(n int) float64 {
	r := 1.0
	for i := 0; i < n; i++ {
		r *= 2
	}
	return r
}

// NavigationURL is the full URL of a GET route that a browser navigates to (a
// link or a redirect, not a call). A navigation carries no headers, so the
// project id and a non-PROD env go into the query (?projectId=…&env=…),
// followed by query in order; empty values are left out.
//
// A link goes to the same host as the API calls (apiBase): the project's own
// host wherever the address serves one. The gateway runs the social sign-in
// start and its callback there (one host, so its host-only cookie comes
// back). The shared host is one region, and its region gate refuses a
// project of another region (CM-ERRORS-PROJECTS-040) before the start runs
// (support case sup_5mQE).
func (t *Transport) NavigationURL(target Target, path string, pathParams map[string]string, query [][2]string) (string, error) {
	base := t.apiBase()
	version := t.Cfg.APIVersion
	if target == TargetHub {
		base = t.Cfg.BaseURLHub
		version = t.Cfg.HubVersion
	}
	escaped := make(map[string]string, len(pathParams))
	for k, v := range pathParams {
		escaped[k] = url.PathEscape(v)
	}
	full, _, err := buildURLAndBody(base, path, version, http.MethodGet, escaped, nil)
	if err != nil {
		return "", err
	}
	params := [][2]string{{"projectId", t.Cfg.ProjectID}}
	if t.Cfg.Env != "" && t.Cfg.Env != "PROD" {
		params = append(params, [2]string{"env", t.Cfg.Env})
	}
	params = append(params, query...)
	parts := make([]string, 0, len(params))
	for _, p := range params {
		if p[1] != "" {
			parts = append(parts, url.QueryEscape(p[0])+"="+url.QueryEscape(p[1]))
		}
	}
	if len(parts) == 0 {
		return full, nil
	}
	return full + "?" + strings.Join(parts, "&"), nil
}

// buildURLAndBody substitutes path params, fills {version}, then either
// query-encodes (GET/DELETE) or JSON-encodes (others) the remaining body.
func buildURLAndBody(
	base, path, version, method string,
	pathParams map[string]string,
	request map[string]any,
) (string, []byte, error) {
	normalized := strings.ReplaceAll(path, "{version}", version)

	for {
		start := strings.Index(normalized, "{")
		if start < 0 {
			break
		}
		rel := strings.Index(normalized[start:], "}")
		if rel < 0 {
			break
		}
		end := start + rel
		token := normalized[start+1 : end]
		val, ok := pathParams[token]
		if !ok {
			return "", nil, norbixerr.New(
				fmt.Sprintf("Missing path parameter '%s' for path %s", token, path),
				norbixerr.CodeMissingPathParam,
			)
		}
		normalized = normalized[:start] + val + normalized[end+1:]
	}

	full := strings.TrimRight(base, "/") + "/" + strings.TrimLeft(normalized, "/")

	remaining := map[string]any{}
	for k, v := range request {
		if v != nil {
			remaining[k] = v
		}
	}

	if method == http.MethodGet || method == http.MethodDelete {
		if len(remaining) == 0 {
			return full, nil, nil
		}
		q := url.Values{}
		for k, v := range remaining {
			for _, item := range toIterable(v) {
				q.Add(k, stringify(item))
			}
		}
		return full + "?" + q.Encode(), nil, nil
	}

	if len(remaining) == 0 {
		return full, nil, nil
	}
	b, err := json.Marshal(remaining)
	if err != nil {
		return "", nil, norbixerr.New("failed to encode request body: "+err.Error(), norbixerr.CodeError)
	}
	return full, b, nil
}

// toIterable expands a list into one query value per item. Any slice or
// array counts ([]string, []int, []any …), not only []any, so a typed list
// goes on the query as roleNames=a&roleNames=b instead of "[a b]".
// []byte is a value, not a list.
func toIterable(v any) []any {
	if list, ok := v.([]any); ok {
		return list
	}
	rv := reflect.ValueOf(v)
	if (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array) && rv.Type().Elem().Kind() != reflect.Uint8 {
		out := make([]any, rv.Len())
		for i := range out {
			out[i] = rv.Index(i).Interface()
		}
		return out
	}
	return []any{v}
}

func stringify(v any) string {
	switch t := v.(type) {
	case bool:
		if t {
			return "true"
		}
		return "false"
	case string:
		return t
	default:
		return fmt.Sprintf("%v", v)
	}
}
