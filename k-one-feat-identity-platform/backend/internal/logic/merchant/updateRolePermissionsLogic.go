package merchant

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"
	management "github.com/zitadel/zitadel-go/v3/pkg/client/zitadel/management"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type UpdateRolePermissionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateRolePermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateRolePermissionsLogic {
	return &UpdateRolePermissionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdateRolePermissionsLogic) UpdateRolePermissions(req *types.UpdateRolePermissionsReq) (resp *types.RoleResp, err error) {
	authCtx := identity.AuthContext(l.ctx)

	if !authCtx.IsGrantedRole("owner") {
		return nil, fmt.Errorf("only owners can update role permissions")
	}

	orgID := authCtx.OrganizationID()
	mdCtx := metadata.AppendToOutgoingContext(l.ctx, "x-zitadel-orgid", orgID)

	// Serialize permissions to JSON and store as org metadata
	permsJSON, err := json.Marshal(req.Permissions)
	if err != nil {
		return nil, fmt.Errorf("marshal permissions: %w", err)
	}

	key := "role_perms_" + req.Role
	_, err = l.svcCtx.MerchantZitadel.Client.ManagementService().SetOrgMetadata(mdCtx, &management.SetOrgMetadataRequest{
		Key:   key,
		Value: permsJSON,
	})
	if err != nil {
		return nil, fmt.Errorf("set org metadata: %w", err)
	}

	return &types.RoleResp{
		Role:        req.Role,
		Permissions: req.Permissions,
	}, nil
}
