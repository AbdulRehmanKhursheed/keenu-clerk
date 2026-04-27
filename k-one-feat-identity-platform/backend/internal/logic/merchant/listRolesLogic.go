package merchant

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"
	management "github.com/zitadel/zitadel-go/v3/pkg/client/zitadel/management"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/metadata"
)

type ListRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRolesLogic {
	return &ListRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListRolesLogic) ListRoles() (resp *types.RoleListResp, err error) {
	authCtx := identity.AuthContext(l.ctx)
	orgID := authCtx.OrganizationID()
	mdCtx := metadata.AppendToOutgoingContext(l.ctx, "x-zitadel-orgid", orgID)

	// Get org metadata from Zitadel — each role_perms_* key holds a JSON array of permissions
	metaResp, err := l.svcCtx.MerchantZitadel.Client.ManagementService().ListOrgMetadata(mdCtx, &management.ListOrgMetadataRequest{})
	if err != nil {
		return nil, fmt.Errorf("list org metadata: %w", err)
	}

	roles := make([]types.RoleResp, 0)
	for _, m := range metaResp.Result {
		if !strings.HasPrefix(m.Key, "role_perms_") {
			continue
		}
		roleName := strings.TrimPrefix(m.Key, "role_perms_")
		var perms []string
		if err := json.Unmarshal(m.Value, &perms); err != nil {
			l.Errorf("invalid permissions metadata for role %s: %v", roleName, err)
			continue
		}
		roles = append(roles, types.RoleResp{
			Role:        roleName,
			Permissions: perms,
		})
	}

	return &types.RoleListResp{Roles: roles}, nil
}
