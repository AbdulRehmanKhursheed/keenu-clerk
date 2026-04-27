package handler

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/bazaartech/keenu-identity/backend/internal/auth"
	"github.com/bazaartech/keenu-identity/backend/internal/clerk"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// randomPassword returns a URL-safe random string suitable as a placeholder
// Clerk password. The owner never sees this — they sign in via the sign-in
// token link and can reset to their own password afterwards. Clerk still
// requires a password on file because we don't want to enable passwordless
// sign-in on the merchant instance.
func randomPassword() string {
	var b [24]byte
	_, _ = rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

type CreateMerchantRequest struct {
	Name       string `json:"name"`
	OwnerEmail string `json:"ownerEmail"`
}

type CreateMerchantResponse struct {
	OrgID       string `json:"orgId"`
	OrgSlug     string `json:"orgSlug"`
	OwnerUserID string `json:"ownerUserId"`
	OwnerEmail  string `json:"ownerEmail"`
	SignInURL   string `json:"signInUrl"`
	Message     string `json:"message"`
}

type ListMerchantsResponse struct {
	Merchants []MerchantSummary `json:"merchants"`
	Total     int               `json:"total"`
}

type MerchantSummary struct {
	OrgID     string `json:"orgId"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	CreatedBy string `json:"createdBy"`
}

// CreateMerchant: POST /api/admin/merchants
// Gated by the caller-side middleware stack: ClerkAuth + RequireKind(admin).
// Returns an in-app sign-in ticket URL pointing at merchant-web's /sign-in
// route so the Clerk Next.js SDK consumes the ticket in-app.
func CreateMerchant(merchantApp auth.ClerkApp, merchantWebURL string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req CreateMerchantRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.ErrorCtx(r.Context(), w, errors.New("invalid json body"))
			return
		}
		req.Name = strings.TrimSpace(req.Name)
		req.OwnerEmail = strings.TrimSpace(strings.ToLower(req.OwnerEmail))
		if req.Name == "" || req.OwnerEmail == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("name and ownerEmail are required"))
			return
		}
		if merchantApp.SecretKey == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("keenu-merchant Clerk app not configured on backend"))
			return
		}

		client := clerk.NewClient(merchantApp.SecretKey)

		user, err := client.CreateUser(clerk.CreateUserParams{
			EmailAddress:       []string{req.OwnerEmail},
			Password:           randomPassword(),
			SkipPasswordChecks: true,
		})
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		org, err := client.CreateOrganization(clerk.CreateOrganizationParams{
			Name:      req.Name,
			CreatedBy: user.ID,
			Slug:      clerk.Slug(req.Name),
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

		signInURL := merchantWebURL + "/sign-in?__clerk_ticket=" + tok.Token
		httpx.OkJsonCtx(r.Context(), w, CreateMerchantResponse{
			OrgID:       org.ID,
			OrgSlug:     org.Slug,
			OwnerUserID: user.ID,
			OwnerEmail:  req.OwnerEmail,
			SignInURL:   signInURL,
			Message:     "Send the sign-in URL to the owner — it expires in 3 days.",
		})
	}
}

// ListMerchants: GET /api/admin/merchants
func ListMerchants(merchantApp auth.ClerkApp) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if merchantApp.SecretKey == "" {
			httpx.OkJsonCtx(r.Context(), w, ListMerchantsResponse{Merchants: []MerchantSummary{}, Total: 0})
			return
		}
		client := clerk.NewClient(merchantApp.SecretKey)
		list, err := client.ListOrganizations(100, 0)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		out := make([]MerchantSummary, 0, len(list.Data))
		for _, o := range list.Data {
			out = append(out, MerchantSummary{
				OrgID: o.ID, Name: o.Name, Slug: o.Slug, CreatedBy: o.CreatedBy,
			})
		}
		httpx.OkJsonCtx(r.Context(), w, ListMerchantsResponse{Merchants: out, Total: list.TotalCount})
	}
}
