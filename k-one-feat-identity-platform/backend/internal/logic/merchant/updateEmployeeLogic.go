package merchant

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/model"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"

	"github.com/lib/pq"
	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateEmployeeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateEmployeeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateEmployeeLogic {
	return &UpdateEmployeeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateEmployeeLogic) UpdateEmployee(req *types.UpdateEmployeeReq) (resp *types.EmployeeResp, err error) {
	authCtx := identity.AuthContext(l.ctx)

	if !authCtx.IsGrantedRole("owner") && !authCtx.IsGrantedRole("manager") {
		return nil, fmt.Errorf("only owners and managers can update employees")
	}

	// Update branch assignment in our DB
	var eb model.EmployeeBranch
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_user_id = ?", req.ID).
		First(&eb).Error; err != nil {
		return nil, fmt.Errorf("employee not found")
	}

	if req.PrimaryBranchID != "" {
		branchID, err := uuid.Parse(req.PrimaryBranchID)
		if err != nil {
			return nil, fmt.Errorf("invalid branch ID")
		}
		eb.PrimaryBranchID = branchID
	}

	if len(req.AuthorizedBranches) > 0 {
		eb.AuthorizedBranchIDs = pq.StringArray(req.AuthorizedBranches)
	}

	if err := l.svcCtx.DB.WithContext(l.ctx).Save(&eb).Error; err != nil {
		return nil, fmt.Errorf("update employee: %w", err)
	}

	// TODO: If req.Role changed, update Zitadel user grant via Management API

	return &types.EmployeeResp{
		ID:                 req.ID,
		PrimaryBranchID:    eb.PrimaryBranchID.String(),
		AuthorizedBranches: eb.AuthorizedBranchIDs,
		Role:               req.Role,
		IsActive:           true,
	}, nil
}
