package merchant

import (
	"net/http"

	"github.com/keenu-one/k-one/backend/internal/logic/merchant"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func UpdateRolePermissionsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.UpdateRolePermissionsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := merchant.NewUpdateRolePermissionsLogic(r.Context(), svcCtx)
		resp, err := l.UpdateRolePermissions(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
