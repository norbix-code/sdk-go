package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/norbix-code/sdk-go/v2/norbix/api/dtos"
	"github.com/norbix-code/sdk-go/v2/norbix/internal/transport"
)

// The person's marketing choice on sign-up and on finishing an invitation
// (marketingOptIn). true = they agreed to news and offers. Leave it out and
// the person starts with marketing off: the field is then not in the body.
// Each case asserts the verb, the full path and whether the field is sent.
//
// Nothing leaves the process: every call goes to a local test server.

type marketingOptInCase struct {
	name string
	path string
	body map[string]any
	call func(ctx context.Context, m *MembershipModule, body map[string]any) error
}

func marketingOptInCases() []marketingOptInCase {
	return []marketingOptInCase{
		{"SaveEmailUser", "/v2/membership/auth/register/email",
			map[string]any{"email": "ana@example.test", "password": "S3cret-pass!"},
			func(ctx context.Context, m *MembershipModule, b map[string]any) error {
				return m.SaveEmailUser(ctx, b, nil)
			}},
		{"SaveUserNameUser", "/v2/membership/auth/register/user-name",
			map[string]any{"userName": "ana", "password": "S3cret-pass!"},
			func(ctx context.Context, m *MembershipModule, b map[string]any) error {
				return m.SaveUserNameUser(ctx, b, nil)
			}},
		{"SavePhoneUser", "/v2/membership/auth/register/phone",
			map[string]any{"phone": "+15550100"},
			func(ctx context.Context, m *MembershipModule, b map[string]any) error {
				return m.SavePhoneUser(ctx, b, nil)
			}},
		{"FinishInvitation", "/v2/membership/auth/invitation/finish",
			map[string]any{"token": "inv_tok", "password": "S3cret-pass!"},
			func(ctx context.Context, m *MembershipModule, b map[string]any) error {
				return m.FinishInvitation(ctx, b, nil)
			}},
	}
}

func sendMarketingOptInCase(t *testing.T, c marketingOptInCase, body map[string]any) (string, string, map[string]any) {
	t.Helper()
	var gotMethod, gotPath string
	var gotBody []byte
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()
	m := &MembershipModule{t: transport.New(&transport.Config{
		ProjectID:  "proj_1",
		APIKey:     "key_1",
		BaseURLAPI: srv.URL,
		BaseURLHub: srv.URL,
		APIVersion: "v2",
		HubVersion: "v2",
		Timeout:    5 * time.Second,
	}, nil)}
	if err := c.call(context.Background(), m, body); err != nil {
		t.Fatalf("%s: unexpected error: %v", c.name, err)
	}
	var got map[string]any
	if err := json.Unmarshal(gotBody, &got); err != nil {
		t.Fatalf("body is not JSON: %v (%s)", err, gotBody)
	}
	return gotMethod, gotPath, got
}

func TestMarketingOptInIsSentOnlyWhenSet(t *testing.T) {
	for _, c := range marketingOptInCases() {
		for _, choice := range []any{true, false, nil} {
			name := c.name + "/left-out"
			body := map[string]any{}
			for k, v := range c.body {
				body[k] = v
			}
			if choice != nil {
				name = c.name + "/" + map[bool]string{true: "true", false: "false"}[choice.(bool)]
				body["marketingOptIn"] = choice
			}
			t.Run(name, func(t *testing.T) {
				method, path, got := sendMarketingOptInCase(t, c, body)
				if method != http.MethodPost {
					t.Errorf("verb: got %q want POST", method)
				}
				if path != c.path {
					t.Errorf("path: got %q want %q", path, c.path)
				}
				v, sent := got["marketingOptIn"]
				if choice == nil {
					if sent {
						t.Errorf("marketingOptIn: sent %v, want it left out", v)
					}
					return
				}
				if !sent || v != choice {
					t.Errorf("marketingOptIn: got %v (sent %v) want %v", v, sent, choice)
				}
			})
		}
	}
}

// The typed requests carry the choice as *bool with omitempty: nil is left
// out, false is sent as false. UpdateUserRequest has no such field.
func TestMarketingOptInTypedFieldIsLeftOutWhenNil(t *testing.T) {
	off := false
	cases := []struct {
		name string
		v    any
		want string
	}{
		{"email nil", dtos.SaveEmailUser{Email: "ana@example.test"}, ""},
		{"email false", dtos.SaveEmailUser{SaveNewUser: dtos.SaveNewUser{MarketingOptIn: &off}}, "false"},
		{"user-name nil", dtos.SaveUserNameUser{UserName: "ana"}, ""},
		{"phone false", dtos.SavePhoneUser{SaveNewUser: dtos.SaveNewUser{MarketingOptIn: &off}}, "false"},
		{"guest nil", dtos.SaveGuestUser{}, ""},
		{"with roles false", dtos.SaveUserWithRolesBase{SaveNewUser: dtos.SaveNewUser{MarketingOptIn: &off}}, "false"},
		{"invitation nil", dtos.FinishInvitationRequest{Token: "inv_tok"}, ""},
		{"invitation false", dtos.FinishInvitationRequest{MarketingOptIn: &off}, "false"},
		{"update", dtos.UpdateUserRequest{}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			b, err := json.Marshal(c.v)
			if err != nil {
				t.Fatal(err)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal(b, &got); err != nil {
				t.Fatal(err)
			}
			v, sent := got["marketingOptIn"]
			if c.want == "" {
				if sent {
					t.Errorf("marketingOptIn: sent %s, want it left out", v)
				}
				return
			}
			if string(v) != c.want {
				t.Errorf("marketingOptIn: got %s want %s", v, c.want)
			}
		})
	}
}
