package merchant

import (
	"context"
	"fmt"

	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/model"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListBranchesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListBranchesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBranchesLogic {
	return &ListBranchesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListBranchesLogic) ListBranches() (resp *types.BranchListResp, err error) {
	authCtx := identity.AuthContext(l.ctx)

	var org model.Organization
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_org_id = ?", authCtx.OrganizationID()).
		First(&org).Error; err != nil {
		return nil, fmt.Errorf("organization not found")
	}

	var branches []model.Branch
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("organization_id = ?", org.ID).
		Find(&branches).Error; err != nil {
		return nil, err
	}

	items := make([]types.BranchResp, len(branches))
	for i, b := range branches {
		items[i] = types.BranchResp{
			ID:       b.ID.String(),
			Name:     b.Name,
			Address:  b.Address,
			Phone:    b.ContactPhone,
			Timezone: b.Timezone,
		}
	}

	return &types.BranchListResp{Branches: items}, nil
}
