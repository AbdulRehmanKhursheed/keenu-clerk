// Package clerk is a tiny HTTP client for Clerk's Backend API.
//
// We don't use Clerk's official Go SDK because it keeps API keys in process-
// global state, which is awkward when one binary talks to three Clerk
// applications (admin, merchant, storefront) each with its own secret key.
// A dedicated client per app is simpler and fully explicit.
package clerk

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"
)

const baseURL = "https://api.clerk.com/v1"

type Client struct {
	secretKey string
	http      *http.Client
}

func NewClient(secretKey string) *Client {
	return &Client{
		secretKey: secretKey,
		http:      &http.Client{Timeout: 10 * time.Second},
	}
}

// Err is returned for non-2xx responses from the Clerk API.
type Err struct {
	Status int
	Body   string
}

func (e *Err) Error() string {
	return fmt.Sprintf("clerk api: %d %s", e.Status, e.Body)
}

func (c *Client) do(method, path string, body any, out any) error {
	if c.secretKey == "" {
		return errors.New("clerk: secret key not configured")
	}

	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(buf)
	}

	req, err := http.NewRequest(method, baseURL+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.secretKey)
	req.Header.Set("Content-Type", "application/json")

	res, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	raw, _ := io.ReadAll(res.Body)
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return &Err{Status: res.StatusCode, Body: string(raw)}
	}
	if out != nil && len(raw) > 0 {
		return json.Unmarshal(raw, out)
	}
	return nil
}
