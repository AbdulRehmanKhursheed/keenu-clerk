package merchant

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/model"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateBranchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateBranchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBranchLogic {
	return &CreateBranchLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateBranchLogic) CreateBranch(req *types.CreateBranchReq) (resp *types.BranchResp, err error) {
	authCtx := identity.AuthContext(l.ctx)

	if !authCtx.IsGrantedRole("owner") {
		return nil, fmt.Errorf("only owners can create branches")
	}

	var org model.Organization
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_org_id = ?", authCtx.OrganizationID()).
		First(&org).Error; err != nil {
		return nil, fmt.Errorf("organization not found")
	}

	tz := req.Timezone
	if tz == "" {
		tz = "Asia/Karachi"
	}

	branch := model.Branch{
		ID:             uuid.New(),
		OrganizationID: org.ID,
		Name:           req.Name,
		Address:        req.Address,
		ContactPhone:   req.Phone,
		Timezone:       tz,
	}

	if err := l.svcCtx.DB.WithContext(l.ctx).Create(&branch).Error; err != nil {
		return nil, fmt.Errorf("create branch: %w", err)
	}

	return &types.BranchResp{
		ID:       branch.ID.String(),
		Name:     branch.Name,
		Address:  branch.Address,
		Phone:    branch.ContactPhone,
		Timezone: branch.Timezone,
	}, nil
}
