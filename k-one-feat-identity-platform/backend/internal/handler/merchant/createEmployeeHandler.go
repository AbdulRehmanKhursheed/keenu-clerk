package merchant

import (
	"net/http"

	"github.com/keenu-one/k-one/backend/internal/logic/merchant"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CreateEmployeeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateEmployeeReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := merchant.NewCreateEmployeeLogic(r.Context(), svcCtx)
		resp, err := l.CreateEmployee(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
