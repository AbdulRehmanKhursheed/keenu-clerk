package clerk

type User struct {
	ID             string             `json:"id"`
	EmailAddresses []UserEmailAddress `json:"email_addresses"`
	FirstName      string             `json:"first_name,omitempty"`
	LastName       string             `json:"last_name,omitempty"`
	PublicMetadata map[string]any     `json:"public_metadata,omitempty"`
}

type UserEmailAddress struct {
	ID           string `json:"id"`
	EmailAddress string `json:"email_address"`
}

type CreateUserParams struct {
	EmailAddress            []string       `json:"email_address"`
	Password                string         `json:"password,omitempty"`
	SkipPasswordChecks      bool           `json:"skip_password_checks,omitempty"`
	SkipPasswordRequirement bool           `json:"skip_password_requirement,omitempty"`
	FirstName               string         `json:"first_name,omitempty"`
	LastName                string         `json:"last_name,omitempty"`
	PublicMetadata          map[string]any `json:"public_metadata,omitempty"`
}

func (c *Client) CreateUser(p CreateUserParams) (*User, error) {
	var out User
	if err := c.do("POST", "/users", p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type UpdateUserMetadataParams struct {
	PublicMetadata  map[string]any `json:"public_metadata,omitempty"`
	PrivateMetadata map[string]any `json:"private_metadata,omitempty"`
}

// UpdateUserMetadata merges the given public/private metadata onto an existing
// user. Clerk's PATCH /users/{id}/metadata endpoint is additive: keys not
// present are left untouched, keys set to null are removed.
func (c *Client) UpdateUserMetadata(userID string, p UpdateUserMetadataParams) (*User, error) {
	var out User
	if err := c.do("PATCH", "/users/"+userID+"/metadata", p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type ListUsersResponse struct {
	Data       []User `json:"data"`
	TotalCount int    `json:"total_count"`
}

// ListUsers returns all users (paged). For the admin-web "list admins" view —
// the secret key is scoped to the keenu-admin Clerk app, so this only returns
// admin-app users.
func (c *Client) ListUsers(limit, offset int) (*ListUsersResponse, error) {
	path := "/users"
	q := ""
	if limit > 0 {
		q = "?limit=" + itoa(limit)
	}
	if offset > 0 {
		if q == "" {
			q = "?"
		} else {
			q += "&"
		}
		q += "offset=" + itoa(offset)
	}
	var data []User
	if err := c.do("GET", path+q, nil, &data); err != nil {
		return nil, err
	}
	return &ListUsersResponse{Data: data, TotalCount: len(data)}, nil
}
