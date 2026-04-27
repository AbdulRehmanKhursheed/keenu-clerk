package merchant

import (
	"net/http"

	"github.com/keenu-one/k-one/backend/internal/logic/merchant"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListEmployeesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := merchant.NewListEmployeesLogic(r.Context(), svcCtx)
		resp, err := l.ListEmployees()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
