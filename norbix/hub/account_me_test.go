package hub

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/norbix-code/sdk-go/v2/norbix/hub/dtos"
)

// The signed-in account user's own profile and phone, and the team list.
// The gateway takes the account from the session for all three
// (Hub.Account/Account/Team/GetAll.cs and the account/me services), so the
// client needs only a token: every test here runs WITHOUT an AccountID and
// the call must still go out. Nothing leaves the process.

type capturedRequest struct {
	method string
	path   string
	query  map[string][]string
	body   map[string]any
}

func captureAccount(t *testing.T, answer string, call func(m *AccountModule) error) capturedRequest {
	t.Helper()
	var got capturedRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got.method = r.Method
		got.path = r.URL.Path
		got.query = r.URL.Query()
		raw, _ := io.ReadAll(r.Body)
		if len(raw) > 0 {
			_ = json.Unmarshal(raw, &got.body)
		}
		if answer == "" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(answer))
	}))
	defer srv.Close()

	if err := call(newProjectTestModule(srv.URL, "")); err != nil {
		t.Fatalf("unexpected error (no AccountID set): %v", err)
	}
	return got
}

func TestGetMyAccountUserProfileReadsTheProfileAndPhone(t *testing.T) {
	var out dtos.GetMyAccountUserProfileResponse
	got := captureAccount(t,
		`{"item":{"id":"user_1","email":"ada@example.test","generalInfo":{"phone":"+37060000000"}}}`,
		func(m *AccountModule) error {
			return m.GetMyAccountUserProfile(context.Background(), nil, &out)
		})

	if got.method != http.MethodGet || got.path != "/v2/account/me" {
		t.Errorf("route: got %s %s want GET /v2/account/me", got.method, got.path)
	}
	if out.Item == nil || out.Item.Email != "ada@example.test" {
		t.Fatalf("profile not decoded: %+v", out.Item)
	}
	if out.Item.GeneralInfo == nil || out.Item.GeneralInfo.Phone != "+37060000000" {
		t.Errorf("phone not decoded: %+v", out.Item.GeneralInfo)
	}
}

func TestUpdateMyAccountUserPhoneSendsThePhoneInAPutBody(t *testing.T) {
	got := captureAccount(t, "", func(m *AccountModule) error {
		return m.UpdateMyAccountUserPhone(context.Background(), map[string]any{"phone": "+37060000000"}, nil)
	})

	if got.method != http.MethodPut || got.path != "/v2/account/me/phone" {
		t.Errorf("route: got %s %s want PUT /v2/account/me/phone", got.method, got.path)
	}
	assertFields(t, got.body, map[string]any{"phone": "+37060000000"})
}

// The team list pages with flat query fields (no nested "pagingArgs") and can
// be narrowed to one project's collaborators.
func TestGetAccountCollaboratorsSendsFlatPagingAndTheProjectFilter(t *testing.T) {
	got := captureAccount(t, "", func(m *AccountModule) error {
		return m.GetAccountCollaborators(context.Background(), map[string]any{
			"projectId":     "proj_2",
			"pageSize":      50,
			"startingAfter": "member_20",
		}, nil)
	})

	if got.method != http.MethodGet || got.path != "/v2/account/collaborators" {
		t.Errorf("route: got %s %s want GET /v2/account/collaborators", got.method, got.path)
	}
	want := map[string]string{"projectId": "proj_2", "pageSize": "50", "startingAfter": "member_20"}
	for k, v := range want {
		if vals := got.query[k]; len(vals) != 1 || vals[0] != v {
			t.Errorf("query %s: got %v want %q", k, vals, v)
		}
	}
	if _, ok := got.query["pagingArgs"]; ok {
		t.Errorf("query must not carry pagingArgs: %v", got.query)
	}
}

func TestGetTeamMemberReadsOneMember(t *testing.T) {
	var out dtos.GetTeamMemberResponse
	got := captureAccount(t,
		`{"item":{"id":"mem_1","email":"ada@example.test","phone":"+37060000000"}}`,
		func(m *AccountModule) error {
			return m.GetTeamMember(context.Background(), "mem_1", nil, &out)
		})

	if got.method != http.MethodGet || got.path != "/v2/account/team/member/mem_1" {
		t.Errorf("route: got %s %s want GET /v2/account/team/member/mem_1", got.method, got.path)
	}
	if out.Item == nil || out.Item.Email != "ada@example.test" {
		t.Fatalf("member not decoded: %+v", out.Item)
	}
}

func TestGetMyEmailPreferencesReadsThePreferences(t *testing.T) {
	var out dtos.MyEmailPreferencesResponse
	got := captureAccount(t,
		`{"item":{"gettingStartedTips":true,"newsAndOffers":false,"alwaysSent":["Security","Billing"]}}`,
		func(m *AccountModule) error {
			return m.GetMyEmailPreferences(context.Background(), nil, &out)
		})

	if got.method != http.MethodGet || got.path != "/v2/account/me/email-preferences" {
		t.Errorf("route: got %s %s want GET /v2/account/me/email-preferences", got.method, got.path)
	}
	if out.Item == nil || !out.Item.GettingStartedTips || out.Item.NewsAndOffers {
		t.Fatalf("preferences not decoded: %+v", out.Item)
	}
	if len(out.Item.AlwaysSent) != 2 || out.Item.AlwaysSent[0] != "Security" {
		t.Errorf("alwaysSent not decoded: %v", out.Item.AlwaysSent)
	}
}

// A field left out keeps its value on the gateway, so only the sent field
// goes into the PUT body.
func TestUpdateMyEmailPreferencesSendsOnlyTheGivenFieldsInAPutBody(t *testing.T) {
	var out dtos.MyEmailPreferencesResponse
	got := captureAccount(t,
		`{"item":{"gettingStartedTips":true,"newsAndOffers":false,"alwaysSent":[]}}`,
		func(m *AccountModule) error {
			return m.UpdateMyEmailPreferences(context.Background(), map[string]any{"newsAndOffers": false}, &out)
		})

	if got.method != http.MethodPut || got.path != "/v2/account/me/email-preferences" {
		t.Errorf("route: got %s %s want PUT /v2/account/me/email-preferences", got.method, got.path)
	}
	assertFields(t, got.body, map[string]any{"newsAndOffers": false})
	if _, ok := got.body["gettingStartedTips"]; ok {
		t.Errorf("body must not carry gettingStartedTips: %v", got.body)
	}
	if out.Item == nil || !out.Item.GettingStartedTips {
		t.Fatalf("saved preferences not decoded: %+v", out.Item)
	}
}

// The typed request leaves a nil field out of the JSON, so a Go caller can
// change one preference without touching the other.
func TestUpdateMyEmailPreferencesRequestLeavesNilFieldsOut(t *testing.T) {
	off := false
	raw, err := json.Marshal(dtos.UpdateMyEmailPreferencesRequest{NewsAndOffers: &off})
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != `{"newsAndOffers":false}` {
		t.Errorf("got %s want {\"newsAndOffers\":false}", raw)
	}
}

func TestGetAccountCurrentMonthCostsReadsTheCosts(t *testing.T) {
	var out dtos.GetAccountCurrentMonthCostsResponse
	got := captureAccount(t,
		`{"item":{"period":"2026-12","plan":{"bundle":"Growth","billingPeriod":"Monthly","isTrial":false,"enabledProjects":3,"projectCap":10,"regions":[{"code":"nb-us-virginia","name":"Virginia"}]},`+
			`"extraUsage":{"totalCents":1250,"lines":[{"name":"Atlas","clusterId":"cl_1","cents":1250}]},`+
			`"clusters":[{"id":"cl_1","displayName":"Main","tierCode":"M10","databaseCount":1,"thisMonthCents":5700,"databases":[{"projectId":"pr_1","projectName":"Shop","env":"PROD","integrationName":"Primary"}]}],`+
			`"addOns":[{"code":"extra-region","name":"Extra region","quantity":1}],`+
			`"otherRegions":[{"region":{"code":"nb-eu-germany","name":"Frankfurt"},"projectCount":1,"clusters":[]}]}}`,
		func(m *AccountModule) error {
			return m.GetAccountCurrentMonthCosts(context.Background(), nil, &out)
		})

	if got.method != http.MethodGet || got.path != "/v2/account/costs/current-month" {
		t.Errorf("route: got %s %s want GET /v2/account/costs/current-month", got.method, got.path)
	}
	c := out.Item
	if c == nil || c.Period != "2026-12" || c.Plan == nil || c.Plan.ProjectCap != 10 {
		t.Fatalf("costs not decoded: %+v", c)
	}
	if c.ExtraUsage == nil || c.ExtraUsage.TotalCents != 1250 || len(c.ExtraUsage.Lines) != 1 {
		t.Errorf("extra usage not decoded: %+v", c.ExtraUsage)
	}
	if len(c.Clusters) != 1 || len(c.Clusters[0].Databases) != 1 || c.Clusters[0].Databases[0].ProjectName != "Shop" {
		t.Errorf("clusters not decoded: %+v", c.Clusters)
	}
	if len(c.AddOns) != 1 || len(c.OtherRegions) != 1 || c.OtherRegions[0].Region.Code != "nb-eu-germany" {
		t.Errorf("add-ons / other regions not decoded: %+v %+v", c.AddOns, c.OtherRegions)
	}
}
