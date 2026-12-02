package connector

import (
	"slices"
	"testing"
)

func TestWithPublicIdentifier(t *testing.T) {
	base := []string{"linkedin:ACoAAExample1"}
	if got := withPublicIdentifier(base, "Alice-Example-1a2b", "ACoAAExample1"); !slices.Equal(got, []string{"linkedin:ACoAAExample1", "linkedin-public:alice-example-1a2b"}) {
		t.Errorf("slug = %v", got)
	}
	for _, slug := range []string{"", "acoaaexample1", "alice/example", "alice example", "alice?x=1"} {
		if got := withPublicIdentifier(base, slug, "ACoAAExample1"); len(got) != 1 {
			t.Errorf("%q added %v", slug, got)
		}
	}
}

func TestProfileURLSlug(t *testing.T) {
	cases := map[string]string{
		"https://www.linkedin.com/in/alice-example":   "alice-example",
		"https://ca.linkedin.com/in/alice-example/":   "alice-example",
		"https://www.linkedin.com/in/ACoAAExample1":   "ACoAAExample1",
		"https://www.linkedin.com/company/example":    "",
		"https://example.com/in/alice-example":        "",
		"https://www.linkedin.com/in/alice/details/x": "",
		"not a url": "",
	}
	for in, want := range cases {
		if got := profileURLSlug(in); got != want {
			t.Errorf("profileURLSlug(%q) = %q, want %q", in, got, want)
		}
	}
}
