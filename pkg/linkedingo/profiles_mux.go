package linkedingo

import (
	"context"
	"net/http"
	"net/url"
	"strings"
)

type dashProfile struct {
	EntityURN        URN    `json:"entityUrn"`
	PublicIdentifier string `json:"publicIdentifier"`
}

// GetPublicIdentifiers reads the public profile slugs (the <slug> of linkedin.com/in/<slug>) of
// members, by member ID, in one request. Callers decide when this request is warranted.
func (c *Client) GetPublicIdentifiers(ctx context.Context, profileURNs []URN) (map[string]string, error) {
	ids := make([]string, len(profileURNs))
	for i, urn := range profileURNs {
		ids[i] = url.QueryEscape(urn.AsFsdProfile().String())
	}
	var resp struct {
		Included []dashProfile `json:"included"`
	}
	_, err := c.newAuthedRequest(http.MethodGet, linkedInVoyagerIdentityDashProfilesURL).
		WithCSRF().
		WithXLIHeaders().
		WithRawQuery("ids=List("+strings.Join(ids, ",")+")").
		WithHeader("accept", contentTypeJSONLinkedInNormalized).
		WithHeader("x-restli-protocol-version", "2.0.0").
		Do(ctx, &resp)
	if err != nil {
		return nil, err
	}
	return publicIdentifiersOf(resp.Included), nil
}

func publicIdentifiersOf(profiles []dashProfile) map[string]string {
	identifiers := make(map[string]string, len(profiles))
	for _, profile := range profiles {
		if profile.PublicIdentifier != "" {
			identifiers[profile.EntityURN.ID()] = profile.PublicIdentifier
		}
	}
	return identifiers
}
