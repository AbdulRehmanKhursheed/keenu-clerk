package merchant

import (
	"context"
	"fmt"

	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/model"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"
	management "github.com/zitadel/zitadel-go/v3/pkg/client/zitadel/management"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type ListEmployeesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListEmployeesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListEmployeesLogic {
	return &ListEmployeesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListEmployeesLogic) ListEmployees() (resp *types.EmployeeListResp, err error) {
	authCtx := identity.AuthContext(l.ctx)
	orgID := authCtx.OrganizationID()

	// Set the org context header for Zitadel Management API
	mdCtx := metadata.AppendToOutgoingContext(l.ctx, "x-zitadel-orgid", orgID)

	// List user grants for this org from Zitadel
	grantsResp, err := l.svcCtx.MerchantZitadel.Client.ManagementService().ListUserGrants(mdCtx, &management.ListUserGrantRequest{})
	if err != nil {
		return nil, fmt.Errorf("list user grants: %w", err)
	}

	// Get branch assignments from our DB
	var org model.Organization
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_org_id = ?", orgID).
		First(&org).Error; err != nil {
		return nil, fmt.Errorf("organization not found")
	}

	var branches []model.EmployeeBranch
	l.svcCtx.DB.WithContext(l.ctx).Where("organization_id = ?", org.ID).Find(&branches)
	branchMap := make(map[string]model.EmployeeBranch)
	for _, b := range branches {
		branchMap[b.ZitadelUserID] = b
	}

	employees := make([]types.EmployeeResp, 0, len(grantsResp.Result))
	for _, grant := range grantsResp.Result {
		role := ""
		if len(grant.RoleKeys) > 0 {
			role = grant.RoleKeys[0]
		}

		emp := types.EmployeeResp{
			ID:          grant.UserId,
			Email:       grant.UserName,
			DisplayName: grant.DisplayName,
			Role:        role,
			IsActive:    true,
		}

		if eb, ok := branchMap[grant.UserId]; ok {
			emp.PrimaryBranchID = eb.PrimaryBranchID.String()
			emp.AuthorizedBranches = eb.AuthorizedBranchIDs
		}

		employees = append(employees, emp)
	}

	return &types.EmployeeListResp{Employees: employees}, nil
}
