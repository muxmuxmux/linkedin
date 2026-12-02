package connector

import (
	"encoding/json"
	"testing"

	"go.mau.fi/mautrix-linkedin/pkg/linkedingo"
)

func TestMemberExtraProfile(t *testing.T) {
	member := &linkedingo.MemberParticipantInfo{Headline: linkedingo.AttributedText{Text: " Engineer at Example "}, Pronoun: "SHE_HER"}
	var fields map[string]string
	if err := json.Unmarshal(memberExtraProfile(member)["io.most.profile"], &fields); err != nil {
		t.Fatal(err)
	}
	if fields["headline"] != "Engineer at Example" || fields["pronouns"] != "she/her" {
		t.Fatalf("fields = %v", fields)
	}
	if got := memberPronouns(map[string]any{"customPronoun": "xe/xem"}); got != "xe/xem" {
		t.Errorf("custom = %q", got)
	}
	if got := memberPronouns(42.0); got != "" {
		t.Errorf("unknown shape = %q", got)
	}
	if memberExtraProfile(&linkedingo.MemberParticipantInfo{}) != nil {
		t.Error("empty member should set no profile")
	}
}
