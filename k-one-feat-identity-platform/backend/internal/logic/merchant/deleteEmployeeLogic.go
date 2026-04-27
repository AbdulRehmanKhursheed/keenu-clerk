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

type DeleteEmployeeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteEmployeeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteEmployeeLogic {
	return &DeleteEmployeeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *DeleteEmployeeLogic) DeleteEmployee(req *types.EmployeeIDReq) error {
	authCtx := identity.AuthContext(l.ctx)

	if !authCtx.IsGrantedRole("owner") {
		return fmt.Errorf("only owners can delete employees")
	}

	orgID := authCtx.OrganizationID()
	mdCtx := metadata.AppendToOutgoingContext(l.ctx, "x-zitadel-orgid", orgID)

	// Deactivate user in Zitadel
	_, err := l.svcCtx.MerchantZitadel.Client.ManagementService().DeactivateUser(mdCtx, &management.DeactivateUserRequest{
		Id: req.ID,
	})
	if err != nil {
		return fmt.Errorf("deactivate user in Zitadel: %w", err)
	}

	// Remove branch assignment from our DB
	l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_user_id = ?", req.ID).
		Delete(&model.EmployeeBranch{})

	return nil
}
