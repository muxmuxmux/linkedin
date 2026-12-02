package connector

import (
	"net/url"
	"strings"
	"unicode"
)

// publicIdentifierPrefix marks a member's public profile slug, the <slug> of
// linkedin.com/in/<slug>, among a ghost's identifiers. It is reported only when LinkedIn's
// response already holds it; the connector makes no extra request for it.
const publicIdentifierPrefix = "linkedin-public:"

// firstDegreeIdentifier marks a messaging participant LinkedIn reports as a first-degree
// connection of the logged-in user.
const firstDegreeIdentifier = "linkedin-degree:1"

// withPublicIdentifier appends the member's public profile slug to its identifiers. A slug that
// is only the member ID, as in the linkedin.com/in/<member ID> links of messaging participants,
// is not a public identifier and is left out.
func withPublicIdentifier(identifiers []string, slug, memberID string) []string {
	slug = cleanPublicIdentifier(slug)
	if slug == "" || strings.EqualFold(slug, memberID) {
		return identifiers
	}
	return append(identifiers, publicIdentifierPrefix+slug)
}

// cleanPublicIdentifier keeps a lowercased slug of letters, digits, "-" and "_", or returns "".
func cleanPublicIdentifier(slug string) string {
	slug = strings.TrimSpace(slug)
	if slug == "" || len(slug) > 300 {
		return ""
	}
	for _, r := range slug {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return ""
		}
	}
	return strings.ToLower(slug)
}

// profileURLSlug reads the <slug> of a linkedin.com/in/<slug> profile URL.
func profileURLSlug(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host != "linkedin.com" && !strings.HasSuffix(host, ".linkedin.com") {
		return ""
	}
	slug, ok := strings.CutPrefix(strings.TrimSuffix(u.Path, "/"), "/in/")
	if !ok || strings.Contains(slug, "/") {
		return ""
	}
	return slug
}
