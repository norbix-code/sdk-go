package hub

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// Composio listings and discovery (gateway campaign feat/composio,
// docs/architecture/Code.Marketplace.md §10.10 / §10.11): the browse `sources`
// filter, the catalog paging of route 14 and the Composio key fields of the
// Enable request travel where the gateway reads them. Nothing leaves the process.

func captureCodeCall(t *testing.T, call func(m *CodeModule) error) (url.Values, map[string]any) {
	t.Helper()
	var rawQuery string
	var body []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rawQuery = r.URL.RawQuery
		body, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	if err := call(newCodeTestModule(srv.URL)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	q, _ := url.ParseQuery(rawQuery)
	var b map[string]any
	if len(body) > 0 {
		if err := json.Unmarshal(body, &b); err != nil {
			t.Fatalf("body is not JSON: %v (%s)", err, body)
		}
	}
	return q, b
}

func TestMarketplaceListingsSendsSourcesInTheQuery(t *testing.T) {
	q, _ := captureCodeCall(t, func(m *CodeModule) error {
		return m.GetMarketplaceListings(context.Background(), map[string]any{"sources": []string{"Composio", "Mcp"}, "tag": "email"}, nil)
	})
	if got := q["sources"]; len(got) != 2 || got[0] != "Composio" || got[1] != "Mcp" {
		t.Fatalf("sources: got %v want [Composio Mcp] (one query value per item)", got)
	}
	if q.Get("tag") != "email" {
		t.Errorf("tag: got %q want email", q.Get("tag"))
	}
}

func TestMarketplaceFunctionCatalogSendsPaging(t *testing.T) {
	q, _ := captureCodeCall(t, func(m *CodeModule) error {
		return m.GetMarketplaceFunctionCatalog(context.Background(), "int_6Qp1dW2kRm8NsT4vYc0Hb",
			map[string]any{"pageSize": 25, "startingAfter": "GMAIL_FETCH_EMAILS", "prefix": "GMAIL_"}, nil)
	})
	want := url.Values{"pageSize": {"25"}, "startingAfter": {"GMAIL_FETCH_EMAILS"}, "prefix": {"GMAIL_"}}
	gq, _ := json.Marshal(q)
	wq, _ := json.Marshal(want)
	if string(gq) != string(wq) {
		t.Errorf("query: got %s want %s", gq, wq)
	}
}

func TestSaveMarketplaceIntegrationCarriesTheComposioKey(t *testing.T) {
	_, b := captureCodeCall(t, func(m *CodeModule) error {
		return m.SaveMarketplaceIntegration(context.Background(), map[string]any{
			"integration":             map[string]any{"listingViewId": "ml_composio_gmail_v1"},
			"composioApiKey":          "placeholder-not-a-key",
			"composioIntegrationName": "Composio",
		}, nil)
	})
	// The gateway reads the listing from SaveMarketplaceIntegration.Integration (a MarketplaceIntegrationDto);
	// the Composio key fields sit next to it at the top level.
	integration, ok := b["integration"].(map[string]any)
	if !ok || integration["listingViewId"] != "ml_composio_gmail_v1" {
		t.Errorf("integration.listingViewId: got %v", b["integration"])
	}
	if _, flat := b["listingViewId"]; flat {
		t.Errorf("listingViewId must not be at the top level of the body: %v", b)
	}
	if b["composioApiKey"] != "placeholder-not-a-key" || b["composioIntegrationName"] != "Composio" {
		t.Errorf("body: got %v", b)
	}
}
