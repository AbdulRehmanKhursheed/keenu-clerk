package consumer

import (
	"context"

	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsumerMeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConsumerMeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsumerMeLogic {
	return &ConsumerMeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConsumerMeLogic) ConsumerMe() (resp *types.ConsumerMeResp, err error) {
	authCtx := identity.AuthContext(l.ctx)

	return &types.ConsumerMeResp{
		ID:          authCtx.UserID(),
		Email:       authCtx.Email,
		DisplayName: authCtx.Name,
	}, nil
}
