package dtos

import (
	"encoding/json"
	"testing"
)

// Project home contract (gateway home-health-support): the support case list
// request carries an optional project and "needs you" filter, and a list row
// says who wrote last. Unset filters stay off the wire.
func TestGetSupportCasesFiltersOnTheWire(t *testing.T) {
	needs := true
	got, err := json.Marshal(GetSupportCases{ProjectId: "pr_3dmq99Q8Qqk93jitChgNGW", NeedsCustomer: &needs})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"projectId":"pr_3dmq99Q8Qqk93jitChgNGW","needsCustomer":true}`; string(got) != want {
		t.Fatalf("got %s, want %s", got, want)
	}

	empty, err := json.Marshal(GetSupportCases{})
	if err != nil {
		t.Fatal(err)
	}
	if string(empty) != `{}` {
		t.Fatalf("unset filters went out: %s", empty)
	}
}

func TestSupportCaseRowSaysWhoWroteLast(t *testing.T) {
	var row SupportCaseListProjection
	if err := json.Unmarshal([]byte(`{"viewId":"sup_2KXqEEG3gA3rXiSnJjmYJR","lastMessageAuthorKind":"Staff"}`), &row); err != nil {
		t.Fatal(err)
	}
	if row.LastMessageAuthorKind != SupportMessageAuthorKindStaff {
		t.Fatalf("lastMessageAuthorKind = %q", row.LastMessageAuthorKind)
	}
	var dto SupportCaseDto
	if err := json.Unmarshal([]byte(`{"lastMessageAuthorKind":"Ai"}`), &dto); err != nil {
		t.Fatal(err)
	}
	if dto.LastMessageAuthorKind != SupportMessageAuthorKindAi {
		t.Fatalf("lastMessageAuthorKind = %q", dto.LastMessageAuthorKind)
	}
}
