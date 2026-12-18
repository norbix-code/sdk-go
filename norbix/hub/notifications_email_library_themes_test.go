package hub

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"

	"github.com/norbix-code/sdk-go/v2/norbix/hub/dtos"
	"github.com/norbix-code/sdk-go/v2/norbix/internal/transport"
)

// Email Templates Library restyle: system templates come in five themes —
// Modern and Midnight next to Text, Branded and Creative. A list with the new
// themes decodes into the typed response and compares equal to the new
// constants. Nothing leaves the process: the call goes to a local test server.
func TestHubGetSystemEmailTemplatesReadsModernAndMidnightThemes(t *testing.T) {
	var gotMethod, gotPath string
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"list":{"items":[` +
			`{"id":"tpl_modern","displayName":"Receipt","theme":"Modern"},` +
			`{"id":"tpl_midnight","displayName":"Black Friday","theme":"Midnight"}` +
			`],"hasMore":false,"hasPrevious":false}}`))
	}))
	defer hub.Close()

	m := &NotificationsModule{t: transport.New(&transport.Config{
		ProjectID:  "proj_1",
		APIKey:     "key_1",
		BaseURLAPI: hub.URL,
		BaseURLHub: hub.URL,
		APIVersion: "v2",
		HubVersion: "v2",
		Timeout:    5 * time.Second,
		Env:        "PROD",
	}, nil)}
	var out dtos.GetSystemEmailTemplatesResponse
	if err := m.GetSystemEmailTemplates(context.Background(), map[string]any{}, &out); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var got []dtos.SystemEmailTemplateTheme
	for _, item := range out.List.Items {
		got = append(got, item.Theme)
	}
	want := []dtos.SystemEmailTemplateTheme{dtos.SystemEmailTemplateThemeModern, dtos.SystemEmailTemplateThemeMidnight}
	if gotMethod != http.MethodGet || gotPath != "/v2/notifications/email/system-templates" || !reflect.DeepEqual(got, want) {
		t.Errorf("got %s %s %v, want GET /v2/notifications/email/system-templates %v", gotMethod, gotPath, got, want)
	}
}
