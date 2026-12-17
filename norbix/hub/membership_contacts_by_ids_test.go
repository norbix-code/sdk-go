package hub

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/norbix-code/sdk-go/v2/norbix/internal/transport"
)

// Review batch 6: the contacts list looks contacts up by exact ids — contact
// ids (ct_…) or login ids (usr_…), at most 200 — so a screen can name the
// usr_… ids it shows in one call. Each id is its own query entry. Nothing
// leaves the process: the call goes to a local test server.
func TestHubGetAllContactsSendsEachIdAsItsOwnQueryEntry(t *testing.T) {
	ids := []string{"ct_3dmq99Q8Qqk93jitChgNGW", "usr_2R5So1Lbfc7MNr5lkY522S"}
	var gotHost, gotMethod, gotPath string
	var gotQuery url.Values
	handler := func(host string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			gotHost, gotMethod, gotPath, gotQuery = host, r.Method, r.URL.Path, r.URL.Query()
			w.WriteHeader(http.StatusNoContent)
		}
	}
	api := httptest.NewServer(handler("api"))
	defer api.Close()
	hub := httptest.NewServer(handler("hub"))
	defer hub.Close()

	m := &MembershipModule{t: transport.New(&transport.Config{
		ProjectID:  "proj_1",
		APIKey:     "key_1",
		BaseURLAPI: api.URL,
		BaseURLHub: hub.URL,
		APIVersion: "v2",
		HubVersion: "v2",
		Timeout:    5 * time.Second,
		Env:        "PROD",
	}, nil)}
	if err := m.GetAllContacts(context.Background(), map[string]any{"ids": ids, "pageSize": len(ids)}, nil); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := url.Values{"ids": ids, "pageSize": {"2"}}
	if gotHost != "hub" || gotMethod != http.MethodGet || gotPath != "/v2/membership/users" || !reflect.DeepEqual(gotQuery, want) {
		t.Errorf("got %s %s %s %v, want hub GET /v2/membership/users %v", gotHost, gotMethod, gotPath, gotQuery, want)
	}
}
