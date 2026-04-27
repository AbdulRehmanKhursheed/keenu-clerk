package clerk

import (
	"net/url"
	"regexp"
	"strings"
)

type Organization struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	CreatedBy string `json:"created_by"`
}

type CreateOrganizationParams struct {
	Name      string `json:"name"`
	CreatedBy string `json:"created_by"`
	Slug      string `json:"slug,omitempty"`
}

type ListOrganizationsResponse struct {
	Data       []Organization `json:"data"`
	TotalCount int            `json:"total_count"`
}

func (c *Client) CreateOrganization(p CreateOrganizationParams) (*Organization, error) {
	var out Organization
	if err := c.do("POST", "/organizations", p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListOrganizations(limit, offset int) (*ListOrganizationsResponse, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", itoa(limit))
	}
	if offset > 0 {
		q.Set("offset", itoa(offset))
	}
	path := "/organizations"
	if len(q) > 0 {
		path += "?" + q.Encode()
	}
	var out ListOrganizationsResponse
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// Slug turns "Pizza Palace" into "pizza-palace" — best-effort, Clerk does its
// own validation server-side and will reject anything that slips through.
var slugBad = regexp.MustCompile(`[^a-z0-9]+`)

func Slug(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = slugBad.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
