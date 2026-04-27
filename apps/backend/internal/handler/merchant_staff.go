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

// staffRoles maps the role keys we expose to the merchant UI to the Clerk
// organization role slugs. Clerk custom org roles must be configured on the
// keenu-merchant application (Dashboard → Organizations → Roles). The default
// org:admin and org:member roles are created by Clerk automatically; the three
// custom roles below need to be added.
//
// We reject anything not in this map to stop callers from granting themselves
// org:admin via a crafted request.
var staffRoles = map[string]string{
	"cashier":      "org:cashier",
	"menu_editor":  "org:menu_editor",
	"order_viewer": "org:order_viewer",
}

type InviteStaffRequest struct {
	Email string `json:"email"`
	Role  string `json:"role"` // cashier | menu_editor | order_viewer
}

type InviteStaffResponse struct {
	InvitationID string `json:"invitationId"`
	Email        string `json:"email"`
	OrgRole      string `json:"orgRole"`
	Status       string `json:"status"`
	URL          string `json:"url,omitempty"`
	Message      string `json:"message"`
}

// InviteStaff: POST /api/merchant/staff
// Gated by RequireKind(merchant) + RequireOrgRole("org:admin"). Invites a new
// staff member to the caller's active org with a Clerk org role that maps
// from the role key in the request body.
func InviteStaff(merchantApp auth.ClerkApp) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := auth.FromContext(r.Context())

		var req InviteStaffRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			httpx.ErrorCtx(r.Context(), w, errors.New("invalid json body"))
			return
		}
		req.Email = strings.TrimSpace(strings.ToLower(req.Email))
		req.Role = strings.TrimSpace(req.Role)
		if req.Email == "" || req.Role == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("email and role are required"))
			return
		}
		orgRole, ok := staffRoles[req.Role]
		if !ok {
			httpx.ErrorCtx(r.Context(), w, errors.New("role must be one of: cashier, menu_editor, order_viewer"))
			return
		}

		if merchantApp.SecretKey == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("merchant Clerk app secret not configured"))
			return
		}

		client := clerk.NewClient(merchantApp.SecretKey)
		inv, err := client.CreateOrganizationInvitation(id.OrgID, clerk.CreateOrganizationInvitationParams{
			EmailAddress:  req.Email,
			Role:          orgRole,
			InviterUserID: id.UserID,
		})
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		httpx.OkJsonCtx(r.Context(), w, InviteStaffResponse{
			InvitationID: inv.ID,
			Email:        inv.EmailAddress,
			OrgRole:      inv.Role,
			Status:       inv.Status,
			URL:          inv.URL,
			Message:      "Invitation created. Clerk will email the invitee; they'll join the org after accepting.",
		})
	}
}

type StaffMember struct {
	MembershipID string `json:"membershipId"`
	UserID       string `json:"userId"`
	Email        string `json:"email,omitempty"`
	FirstName    string `json:"firstName,omitempty"`
	LastName     string `json:"lastName,omitempty"`
	OrgRole      string `json:"orgRole"`
}

type ListStaffResponse struct {
	Members     []StaffMember `json:"members"`
	Invitations []Pending     `json:"pendingInvitations"`
}

type Pending struct {
	InvitationID string `json:"invitationId"`
	Email        string `json:"email"`
	OrgRole      string `json:"orgRole"`
	Status       string `json:"status"`
}

// ListStaff: GET /api/merchant/staff
// Returns current members + pending invitations for the caller's active org.
func ListStaff(merchantApp auth.ClerkApp) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := auth.FromContext(r.Context())
		if merchantApp.SecretKey == "" {
			httpx.ErrorCtx(r.Context(), w, errors.New("merchant Clerk app secret not configured"))
			return
		}

		client := clerk.NewClient(merchantApp.SecretKey)
		mems, err := client.ListOrganizationMemberships(id.OrgID)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		invs, err := client.ListOrganizationInvitations(id.OrgID)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		members := make([]StaffMember, 0, len(mems.Data))
		for _, m := range mems.Data {
			members = append(members, StaffMember{
				MembershipID: m.ID,
				UserID:       m.PublicUser.UserID,
				Email:        m.PublicUser.Identifier,
				FirstName:    m.PublicUser.FirstName,
				LastName:     m.PublicUser.LastName,
				OrgRole:      m.Role,
			})
		}
		pending := make([]Pending, 0, len(invs.Data))
		for _, i := range invs.Data {
			if i.Status == "pending" {
				pending = append(pending, Pending{
					InvitationID: i.ID,
					Email:        i.EmailAddress,
					OrgRole:      i.Role,
					Status:       i.Status,
				})
			}
		}
		httpx.OkJsonCtx(r.Context(), w, ListStaffResponse{Members: members, Invitations: pending})
	}
}
