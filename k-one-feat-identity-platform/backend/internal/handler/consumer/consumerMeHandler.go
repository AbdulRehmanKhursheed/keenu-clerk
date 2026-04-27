package consumer

import (
	"net/http"

	"github.com/keenu-one/k-one/backend/internal/logic/consumer"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ConsumerMeHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := consumer.NewConsumerMeLogic(r.Context(), svcCtx)
		resp, err := l.ConsumerMe()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
