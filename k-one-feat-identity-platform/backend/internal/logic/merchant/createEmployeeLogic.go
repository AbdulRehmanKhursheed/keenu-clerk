package merchant

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/model"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"
	management "github.com/zitadel/zitadel-go/v3/pkg/client/zitadel/management"

	"github.com/lib/pq"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type CreateEmployeeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateEmployeeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateEmployeeLogic {
	return &CreateEmployeeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *CreateEmployeeLogic) CreateEmployee(req *types.CreateEmployeeReq) (resp *types.EmployeeResp, err error) {
	authCtx := identity.AuthContext(l.ctx)

	if !authCtx.IsGrantedRole("owner") && !authCtx.IsGrantedRole("manager") {
		return nil, fmt.Errorf("only owners and managers can create employees")
	}

	orgID := authCtx.OrganizationID()
	mdCtx := metadata.AppendToOutgoingContext(l.ctx, "x-zitadel-orgid", orgID)

	// 1. Create user in Zitadel
	// Split display name into first/last (Zitadel requires non-empty last name)
	firstName, lastName := req.DisplayName, "-"
	if parts := strings.SplitN(req.DisplayName, " ", 2); len(parts) == 2 {
		firstName = parts[0]
		lastName = parts[1]
	}

	addReq := &management.AddHumanUserRequest{
		UserName: req.Email,
		Profile: &management.AddHumanUserRequest_Profile{
			FirstName:   firstName,
			LastName:    lastName,
			DisplayName: req.DisplayName,
		},
		Email: &management.AddHumanUserRequest_Email{
			Email:           req.Email,
			IsEmailVerified: true,
		},
		InitialPassword: req.Password,
	}
	if req.Phone != "" {
		addReq.Phone = &management.AddHumanUserRequest_Phone{
			Phone:           req.Phone,
			IsPhoneVerified: true,
		}
	}
	userResp, err := l.svcCtx.MerchantZitadel.Client.ManagementService().AddHumanUser(mdCtx, addReq)
	if err != nil {
		return nil, fmt.Errorf("create user in Zitadel: %w", err)
	}

	// 2. Grant project role to the user
	_, err = l.svcCtx.MerchantZitadel.Client.ManagementService().AddUserGrant(mdCtx, &management.AddUserGrantRequest{
		UserId:    userResp.UserId,
		ProjectId: l.svcCtx.MerchantZitadel.ProjectID,
		RoleKeys:  []string{req.Role},
	})
	if err != nil {
		return nil, fmt.Errorf("grant role in Zitadel: %w", err)
	}

	// 3. Save branch assignment in our DB
	var org model.Organization
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_org_id = ?", orgID).
		First(&org).Error; err != nil {
		return nil, fmt.Errorf("organization not found")
	}

	branchID, err := uuid.Parse(req.PrimaryBranchID)
	if err != nil {
		return nil, fmt.Errorf("invalid branch ID")
	}

	eb := model.EmployeeBranch{
		ZitadelUserID:       userResp.UserId,
		OrganizationID:      org.ID,
		PrimaryBranchID:     branchID,
		AuthorizedBranchIDs: pq.StringArray(req.AuthorizedBranches),
	}
	if len(eb.AuthorizedBranchIDs) == 0 {
		eb.AuthorizedBranchIDs = pq.StringArray{req.PrimaryBranchID}
	}

	if err := l.svcCtx.DB.WithContext(l.ctx).Create(&eb).Error; err != nil {
		return nil, fmt.Errorf("save branch assignment: %w", err)
	}

	return &types.EmployeeResp{
		ID:                 userResp.UserId,
		Email:              req.Email,
		DisplayName:        req.DisplayName,
		PrimaryBranchID:    req.PrimaryBranchID,
		AuthorizedBranches: eb.AuthorizedBranchIDs,
		Role:               req.Role,
		IsActive:           true,
	}, nil
}
