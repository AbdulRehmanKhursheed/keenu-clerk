package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// ConsumerProfile stores per-restaurant consumer data (lazy-created on first visit).
// Consumer identity (email, name, phone) comes from Zitadel.
type ConsumerProfile struct {
	ID             uuid.UUID      `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	ZitadelUserID  string         `gorm:"not null;uniqueIndex:idx_consumer_org"`
	OrganizationID uuid.UUID      `gorm:"type:uuid;not null;uniqueIndex:idx_consumer_org"`
	LoyaltyTier    string         `gorm:"not null;default:none"`
	SavedAddresses datatypes.JSON `gorm:"not null;default:'[]'"`
	CreatedAt      time.Time      `gorm:"autoCreateTime"`
	UpdatedAt      time.Time      `gorm:"autoUpdateTime"`

	Organization Organization `gorm:"foreignKey:OrganizationID"`
}
