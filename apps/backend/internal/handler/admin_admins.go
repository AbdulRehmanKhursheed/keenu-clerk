package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/bazaartech/keenu-identity/backend/internal/auth"
	"github.com/bazaartech/keenu-identity/backend/internal/clerk"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type CreateAdminRequest struct {
	Email     string `json:"email"`
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
}

type CreateAdminResponse struct {
	UserID    string `json:"userId"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	SignInURL string `json:"signInUrl"`
	Message   string `json:"message"`
}

type AdminSummary struct {
	UserID    string `json:"userId"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	FirstName string `json:"firstName,omitempty"`
	LastName  string `json:"lastName,omitempty"`
}

type ListAdminsResponse struct {
	Admins []AdminSummary `json:"admins"`
	Total  int            `json:"total"`
}

// CreateAdmin: POST /api/admin/admins
// Gated by RequireAdminRole("super_admin"). Creates a new user in the
// keenu-admin Clerk app, stamps publicMetadata.role = "admin", and returns a
// sign-in token URL so the super-admin can hand it to the new admin.
// The returned URL points at admin-web's own /sign-in route with the ticket
// as a query param, so the Clerk Next.js SDK consumes it in-app (bypassing
// Clerk's hosted accounts.dev landing).
func CreateAdmin(adminApp auth.ClerkApp, adminWebURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateAdminRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.ErrorCtx(r.Context(), w, errors.New("invalid json body"))
			return
		}
		req.Email = strings.TrimSpace(strings.ToLower(req.Email))
		if req.Email == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("email is required"))
			return
		}
		if adminApp.SecretKey == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("keenu-admin Clerk app not configured on backend"))
			return
		}

		client := clerk.NewClient(adminApp.SecretKey)

		user, err := client.CreateUser(clerk.CreateUserParams{
			EmailAddress:       []string{req.Email},
			Password:           randomPassword(),
			SkipPasswordChecks: true,
			FirstName:          req.FirstName,
			LastName:           req.LastName,
			PublicMetadata:     map[string]any{"role": "admin"},
		})
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		tok, err := client.CreateSignInToken(clerk.CreateSignInTokenParams{
			UserID:           user.ID,
			ExpiresInSeconds: 3 * 24 * 60 * 60,
		})
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		signInURL := adminWebURL + "/sign-in?__clerk_ticket=" + tok.Token
		httpx.OkJsonCtx(r.Context(), w, CreateAdminResponse{
			UserID:    user.ID,
			Email:     req.Email,
			Role:      "admin",
			SignInURL: signInURL,
			Message:   "Send the sign-in URL to the new admin — it expires in 3 days.",
		})
	}
}

// ListAdmins: GET /api/admin/admins
// Returns all users in the keenu-admin Clerk app, filtered/annotated with
// their role. Super-admin only — listing every admin is a privileged read.
func ListAdmins(adminApp auth.ClerkApp) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if adminApp.SecretKey == "" {
			httpx.OkJsonCtx(r.Context(), w, ListAdminsResponse{Admins: []AdminSummary{}, Total: 0})
			return
		}
		client := clerk.NewClient(adminApp.SecretKey)
		list, err := client.ListUsers(100, 0)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		out := make([]AdminSummary, 0, len(list.Data))
		for _, u := range list.Data {
			email := ""
			if len(u.EmailAddresses) > 0 {
				email = u.EmailAddresses[0].EmailAddress
			}
			role, _ := u.PublicMetadata["role"].(string)
			out = append(out, AdminSummary{
				UserID:    u.ID,
				Email:     email,
				Role:      role,
				FirstName: u.FirstName,
				LastName:  u.LastName,
			})
		}
		httpx.OkJsonCtx(r.Context(), w, ListAdminsResponse{Admins: out, Total: len(out)})
	}
}
