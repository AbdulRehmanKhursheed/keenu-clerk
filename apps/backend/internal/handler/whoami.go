package handler

import (
	"net/http"

	"github.com/bazaartech/keenu-identity/backend/internal/auth"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type WhoamiResponse struct {
	Kind      string `json:"kind"`
	UserID    string `json:"userId"`
	SessionID string `json:"sessionId,omitempty"`
	OrgID     string `json:"orgId,omitempty"`
	OrgSlug   string `json:"orgSlug,omitempty"`
	OrgRole   string `json:"orgRole,omitempty"`
	AdminRole string `json:"adminRole,omitempty"`
}

func Whoami() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := auth.FromContext(r.Context())
		if !ok {
			httpx.ErrorCtx(r.Context(), w, http.ErrNoCookie)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, WhoamiResponse{
			Kind:      id.Kind,
			UserID:    id.UserID,
			SessionID: id.SessionID,
			OrgID:     id.OrgID,
			OrgSlug:   id.OrgSlug,
			OrgRole:   id.OrgRole,
			AdminRole: id.AdminRole,
		})
	}
}
