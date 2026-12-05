package hub

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/norbix-code/sdk-go/v2/norbix/hub/dtos"
	"github.com/norbix-code/sdk-go/v2/norbix/internal/transport"
)

// A user import row carries the person's marketing choice (marketingOptIn).
// Leave it out and the person starts with marketing off: the field is then
// not in the row. Nothing leaves the process.
func TestImportUsersSendsTheMarketingChoiceOnlyWhenSet(t *testing.T) {
	var gotHost, gotMethod, gotPath string
	var gotBody []byte
	handler := func(host string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			gotHost, gotMethod, gotPath = host, r.Method, r.URL.Path
			gotBody, _ = io.ReadAll(r.Body)
			w.WriteHeader(http.StatusNoContent)
		}
	}
	api := httptest.NewServer(handler("api"))
	defer api.Close()
	hubSrv := httptest.NewServer(handler("hub"))
	defer hubSrv.Close()

	m := &MembershipModule{t: transport.New(&transport.Config{
		ProjectID:  "proj_1",
		APIKey:     "key_1",
		BaseURLAPI: api.URL,
		BaseURLHub: hubSrv.URL,
		APIVersion: "v2",
		HubVersion: "v2",
		Timeout:    5 * time.Second,
	}, nil)}

	on := true
	rows := []dtos.ImportUserRowDto{
		{Email: "ana@example.test", MarketingOptIn: &on},
		{Email: "grace@example.test"},
	}
	req := map[string]any{"dryRun": true, "users": rows}
	if err := m.ImportUsers(context.Background(), req, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if gotHost != "hub" || gotMethod != http.MethodPost || gotPath != "/v2/membership/users/import" {
		t.Fatalf("got %s %s on %s, want POST /v2/membership/users/import on hub", gotMethod, gotPath, gotHost)
	}
	var body struct {
		Users []map[string]any `json:"users"`
	}
	if err := json.Unmarshal(gotBody, &body); err != nil {
		t.Fatalf("body is not JSON: %v (%s)", err, gotBody)
	}
	if len(body.Users) != 2 {
		t.Fatalf("users: got %d want 2", len(body.Users))
	}
	if v, ok := body.Users[0]["marketingOptIn"]; !ok || v != true {
		t.Errorf("row 1 marketingOptIn: got %v (sent %v) want true", v, ok)
	}
	if v, ok := body.Users[1]["marketingOptIn"]; ok {
		t.Errorf("row 2 marketingOptIn: sent %v, want it left out", v)
	}
}
