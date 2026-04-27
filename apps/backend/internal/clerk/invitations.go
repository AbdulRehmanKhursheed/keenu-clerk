package clerk

type OrganizationInvitation struct {
	ID             string `json:"id"`
	EmailAddress   string `json:"email_address"`
	OrganizationID string `json:"organization_id"`
	Role           string `json:"role"`
	Status         string `json:"status"`
	URL            string `json:"url,omitempty"`
}

type CreateOrganizationInvitationParams struct {
	EmailAddress    string         `json:"email_address"`
	Role            string         `json:"role"`
	InviterUserID   string         `json:"inviter_user_id,omitempty"`
	RedirectURL     string         `json:"redirect_url,omitempty"`
	PublicMetadata  map[string]any `json:"public_metadata,omitempty"`
	PrivateMetadata map[string]any `json:"private_metadata,omitempty"`
}

// CreateOrganizationInvitation invites a user by email into an organization
// with the given Clerk role key (e.g. "org:admin", "org:cashier"). If the
// email is not yet a Clerk user, they'll be prompted to sign up after
// clicking the invitation link; if they already exist, they join directly.
func (c *Client) CreateOrganizationInvitation(orgID string, p CreateOrganizationInvitationParams) (*OrganizationInvitation, error) {
	var out OrganizationInvitation
	if err := c.do("POST", "/organizations/"+orgID+"/invitations", p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type ListOrganizationInvitationsResponse struct {
	Data       []OrganizationInvitation `json:"data"`
	TotalCount int                      `json:"total_count"`
}

func (c *Client) ListOrganizationInvitations(orgID string) (*ListOrganizationInvitationsResponse, error) {
	var out ListOrganizationInvitationsResponse
	if err := c.do("GET", "/organizations/"+orgID+"/invitations", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type OrganizationMembership struct {
	ID           string `json:"id"`
	Role         string `json:"role"`
	PublicUserID string `json:"-"`
	PublicUser   struct {
		UserID       string `json:"user_id"`
		FirstName    string `json:"first_name"`
		LastName     string `json:"last_name"`
		Identifier   string `json:"identifier"`
		ImageURL     string `json:"image_url"`
	} `json:"public_user_data"`
}

type ListOrganizationMembershipsResponse struct {
	Data       []OrganizationMembership `json:"data"`
	TotalCount int                      `json:"total_count"`
}

func (c *Client) ListOrganizationMemberships(orgID string) (*ListOrganizationMembershipsResponse, error) {
	var out ListOrganizationMembershipsResponse
	if err := c.do("GET", "/organizations/"+orgID+"/memberships", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
