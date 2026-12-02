package linkedingo

import (
	"encoding/json"
	"testing"
)

func TestPublicIdentifiersOf(t *testing.T) {
	var resp struct {
		Included []dashProfile `json:"included"`
	}
	raw := `{"included":[{"entityUrn":"urn:li:fsd_profile:ACoAAErin1","publicIdentifier":"erin-example"},{"entityUrn":"urn:li:fsd_profile:ACoAAFrank1"}]}`
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatal(err)
	}
	got := publicIdentifiersOf(resp.Included)
	if len(got) != 1 || got["ACoAAErin1"] != "erin-example" {
		t.Fatalf("identifiers = %v", got)
	}
}

func TestMemberDistanceParses(t *testing.T) {
	var m MemberParticipantInfo
	if err := json.Unmarshal([]byte(`{"distance":"DISTANCE_1"}`), &m); err != nil || m.Distance != MemberDistanceFirst {
		t.Fatalf("distance = %q, %v", m.Distance, err)
	}
}
