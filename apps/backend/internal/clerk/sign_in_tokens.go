package clerk

type SignInToken struct {
	ID     string `json:"id"`
	Token  string `json:"token"`
	URL    string `json:"url"`
	UserID string `json:"user_id"`
	Status string `json:"status"`
}

type CreateSignInTokenParams struct {
	UserID           string `json:"user_id"`
	ExpiresInSeconds int    `json:"expires_in_seconds,omitempty"`
}

func (c *Client) CreateSignInToken(p CreateSignInTokenParams) (*SignInToken, error) {
	var out SignInToken
	if err := c.do("POST", "/sign_in_tokens", p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
