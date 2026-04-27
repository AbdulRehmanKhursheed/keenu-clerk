package consumer

import (
	"net/http"

	"github.com/keenu-one/k-one/backend/internal/logic/consumer"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetConsumerProfileHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.OrgSlugReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := consumer.NewGetConsumerProfileLogic(r.Context(), svcCtx)
		resp, err := l.GetConsumerProfile(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
