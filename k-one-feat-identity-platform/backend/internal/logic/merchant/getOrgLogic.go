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

type GetOrgLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetOrgLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOrgLogic {
	return &GetOrgLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetOrgLogic) GetOrg() (resp *types.OrgResp, err error) {
	authCtx := identity.AuthContext(l.ctx)

	var org model.Organization
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_org_id = ?", authCtx.OrganizationID()).
		First(&org).Error; err != nil {
		return nil, fmt.Errorf("organization not found")
	}

	return &types.OrgResp{
		ID:        org.ID.String(),
		Slug:      org.Slug,
		LegalName: org.LegalName,
		NTN:       org.NTN,
		Phone:     org.ContactPhone,
		Email:     org.ContactEmail,
	}, nil
}
