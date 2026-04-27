package merchant

import (
	"context"
	"errors"

	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/model"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type MerchantMeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMerchantMeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MerchantMeLogic {
	return &MerchantMeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *MerchantMeLogic) MerchantMe() (resp *types.MerchantMeResp, err error) {
	authCtx := identity.AuthContext(l.ctx)

	role := identity.UserRole(authCtx)
	perms := identity.UserPermissions(authCtx)

	// If Action didn't inject permissions, resolve server-side from org metadata
	if len(perms) == 0 {
		perms = identity.ResolvePermissions(l.ctx, l.svcCtx.MerchantZitadel, authCtx.OrganizationID(), role)
	}

	resp = &types.MerchantMeResp{
		UserID:      authCtx.UserID(),
		Email:       authCtx.Email,
		DisplayName: authCtx.Name,
		OrgID:       authCtx.OrganizationID(),
		Role:        role,
		Permissions: perms,
	}

	// Look up org slug from our DB
	var org model.Organization
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_org_id = ?", authCtx.OrganizationID()).
		First(&org).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	} else if err == nil {
		resp.OrgSlug = org.Slug
		resp.OrgName = org.LegalName
	}

	// Look up branch assignment from our DB
	var eb model.EmployeeBranch
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_user_id = ?", authCtx.UserID()).
		First(&eb).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	} else if err == nil {
		resp.PrimaryBranchID = eb.PrimaryBranchID.String()
		resp.AuthorizedBranches = eb.AuthorizedBranchIDs
	}

	return resp, nil
}
