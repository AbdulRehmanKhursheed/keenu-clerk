package consumer

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/keenu-one/k-one/backend/internal/identity"
	"github.com/keenu-one/k-one/backend/internal/model"
	"github.com/keenu-one/k-one/backend/internal/svc"
	"github.com/keenu-one/k-one/backend/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type GetConsumerProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetConsumerProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConsumerProfileLogic {
	return &GetConsumerProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetConsumerProfileLogic) GetConsumerProfile(req *types.OrgSlugReq) (resp *types.ConsumerProfileResp, err error) {
	authCtx := identity.AuthContext(l.ctx)

	// Find organization by slug
	var org model.Organization
	if err := l.svcCtx.DB.WithContext(l.ctx).
		Where("slug = ?", req.Slug).
		First(&org).Error; err != nil {
		return nil, fmt.Errorf("restaurant not found")
	}

	// Lazy-create consumer profile for this restaurant
	var profile model.ConsumerProfile
	err = l.svcCtx.DB.WithContext(l.ctx).
		Where("zitadel_user_id = ? AND organization_id = ?", authCtx.UserID(), org.ID).
		First(&profile).Error

	if err == gorm.ErrRecordNotFound {
		profile = model.ConsumerProfile{
			ID:             uuid.New(),
			ZitadelUserID:  authCtx.UserID(),
			OrganizationID: org.ID,
			LoyaltyTier:    "none",
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Create(&profile).Error; err != nil {
			return nil, fmt.Errorf("create profile: %w", err)
		}
	} else if err != nil {
		return nil, err
	}

	return &types.ConsumerProfileResp{
		OrgSlug:     org.Slug,
		OrgName:     org.LegalName,
		LoyaltyTier: profile.LoyaltyTier,
	}, nil
}
