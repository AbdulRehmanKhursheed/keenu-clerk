package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/keenu-one/k-one/backend/internal/model"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"
	management "github.com/zitadel/zitadel-go/v3/pkg/client/zitadel/management"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

// Default permission sets for new organizations.
var defaultRolePermissions = map[string][]string{
	"owner":      {"pos.sale", "pos.refund", "pos.table_service", "pos.split_check", "cash.drawer.open", "staff.create", "staff.delete", "menu.edit", "billing.manage", "reports.view.sales", "reports.view.tax", "reports.export", "kds.read", "kds.update_ticket"},
	"manager":    {"pos.sale", "pos.refund", "cash.drawer.open", "menu.edit", "reports.view.sales", "staff.create"},
	"cashier":    {"pos.sale", "cash.drawer.open"},
	"waiter":     {"pos.table_service", "pos.split_check"},
	"kitchen":    {"kds.read", "kds.update_ticket"},
	"accountant": {"reports.view.sales", "reports.view.tax", "reports.export"},
}

type OnboardOrganizationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOnboardOrganizationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OnboardOrganizationLogic {
	return &OnboardOrganizationLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OnboardOrganizationLogic) OnboardOrganization(req *types.OnboardOrgReq) (resp *types.OnboardOrgResp, err error) {
	mgmt := l.svcCtx.MerchantZitadel.Client.ManagementService()
	projectID := l.svcCtx.MerchantZitadel.ProjectID

	// ── Step 1: Create organization in Zitadel ──────────────────────
	orgResp, err := mgmt.AddOrg(l.ctx, &management.AddOrgRequest{
		Name: req.Name,
	})
	if err != nil {
		return nil, fmt.Errorf("create org in Zitadel: %w", err)
	}
	zitadelOrgID := orgResp.GetId()
	l.Infof("created org %s (%s)", req.Name, zitadelOrgID)

	// All subsequent calls target the new org
	orgCtx := metadata.AppendToOutgoingContext(l.ctx, "x-zitadel-orgid", zitadelOrgID)

	// ── Step 2: Grant project to the new org ────────────────────────
	roleKeys := []string{"owner", "manager", "cashier", "waiter", "kitchen", "accountant"}
	_, err = mgmt.AddProjectGrant(orgCtx, &management.AddProjectGrantRequest{
		ProjectId:    projectID,
		GrantedOrgId: zitadelOrgID,
		RoleKeys:     roleKeys,
	})
	if err != nil {
		return nil, fmt.Errorf("grant project to org: %w", err)
	}
	l.Infof("granted project %s to org %s", projectID, zitadelOrgID)

	// ── Step 3: Add service account as Org Owner ────────────────────
	// The service account userId is in the key file
	saUserID := l.svcCtx.MerchantZitadel.ServiceAccountUserID()
	if saUserID != "" {
		_, err = mgmt.AddOrgMember(orgCtx, &management.AddOrgMemberRequest{
			UserId: saUserID,
			Roles:  []string{"ORG_OWNER"},
		})
		if err != nil {
			l.Errorf("add service account as org member: %v", err)
			// Non-fatal — continue
		}
	}

	// ── Step 4: Set default role permission metadata ────────────────
	metadataEntries := make([]*management.BulkSetOrgMetadataRequest_Metadata, 0, len(defaultRolePermissions))
	for role, perms := range defaultRolePermissions {
		val, _ := json.Marshal(perms)
		metadataEntries = append(metadataEntries, &management.BulkSetOrgMetadataRequest_Metadata{
			Key:   "role_perms_" + role,
			Value: val,
		})
	}
	_, err = mgmt.BulkSetOrgMetadata(orgCtx, &management.BulkSetOrgMetadataRequest{
		Metadata: metadataEntries,
	})
	if err != nil {
		l.Errorf("set org metadata: %v", err)
		// Non-fatal
	}

	// ── Step 5: Create owner user in the new org ────────────────────
	firstName, lastName := req.OwnerName, "-"
	if parts := strings.SplitN(req.OwnerName, " ", 2); len(parts) == 2 {
		firstName = parts[0]
		lastName = parts[1]
	}

	userResp, err := mgmt.AddHumanUser(orgCtx, &management.AddHumanUserRequest{
		UserName: req.OwnerEmail,
		Profile: &management.AddHumanUserRequest_Profile{
			FirstName:   firstName,
			LastName:    lastName,
			DisplayName: req.OwnerName,
		},
		Email: &management.AddHumanUserRequest_Email{
			Email:           req.OwnerEmail,
			IsEmailVerified: true,
		},
		InitialPassword: req.OwnerPassword,
	})
	if err != nil {
		return nil, fmt.Errorf("create owner user: %w", err)
	}
	ownerUserID := userResp.GetUserId()
	l.Infof("created owner user %s (%s)", req.OwnerEmail, ownerUserID)

	// ── Step 6: Grant owner role to the user ────────────────────────
	_, err = mgmt.AddUserGrant(orgCtx, &management.AddUserGrantRequest{
		UserId:    ownerUserID,
		ProjectId: projectID,
		RoleKeys:  []string{"owner"},
	})
	if err != nil {
		return nil, fmt.Errorf("grant owner role: %w", err)
	}

	// ── Step 7: Insert organization in our DB ───────────────────────
	org := model.Organization{
		ID:           uuid.New(),
		ZitadelOrgID: zitadelOrgID,
		Slug:         req.Slug,
		LegalName:    req.LegalName,
		NTN:          req.NTN,
		ContactPhone: req.ContactPhone,
		ContactEmail: req.ContactEmail,
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Create(&org).Error; err != nil {
		return nil, fmt.Errorf("insert org in DB: %w", err)
	}

	// ── Step 8: Create branches ─────────────────────────────────────
	branchIDs := make([]string, 0, len(req.Branches))
	for _, b := range req.Branches {
		branch := model.Branch{
			ID:             uuid.New(),
			OrganizationID: org.ID,
			Name:           b.Name,
			Address:        b.Address,
			ContactPhone:   b.Phone,
			Timezone:       "Asia/Karachi",
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Create(&branch).Error; err != nil {
			l.Errorf("create branch %s: %v", b.Name, err)
			continue
		}
		branchIDs = append(branchIDs, branch.ID.String())
	}

	// ── Step 9: Create employee_branches for the owner ──────────────
	if len(branchIDs) > 0 {
		primaryBranchID, _ := uuid.Parse(branchIDs[0])
		eb := model.EmployeeBranch{
			ZitadelUserID:   ownerUserID,
			OrganizationID:  org.ID,
			PrimaryBranchID: primaryBranchID,
		}
		l.svcCtx.DB.WithContext(l.ctx).Create(&eb)
	}

	return &types.OnboardOrgResp{
		OrgID:    zitadelOrgID,
		Slug:     req.Slug,
		OwnerID:  ownerUserID,
		Branches: branchIDs,
	}, nil
}
