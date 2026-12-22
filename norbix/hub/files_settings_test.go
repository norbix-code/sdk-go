package hub

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// UpdateFilesMaxUploadSize sends the limit as a number in the JSON body.
func TestUpdateFilesMaxUploadSize(t *testing.T) {
	var method, path string
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		method, path = r.Method, r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srv.Close()

	m := &FilesModule{t: newModuleToggleTransport(srv.URL)}
	if err := m.UpdateFilesMaxUploadSize(context.Background(), map[string]any{"maxUploadSizeMb": 1024}, nil); err != nil {
		t.Fatal(err)
	}
	if method != http.MethodPatch || path != "/v2/files/settings/max-upload-size" {
		t.Fatalf("got %s %s", method, path)
	}
	if len(body) != 1 || body["maxUploadSizeMb"] != float64(1024) {
		t.Fatalf("body = %v", body)
	}
}
