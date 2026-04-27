package model

import (
	"time"

	"github.com/google/uuid"
)

type Organization struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	ZitadelOrgID string    `gorm:"uniqueIndex;not null"`
	Slug         string    `gorm:"uniqueIndex;not null"`
	LegalName    string    `gorm:"not null"`
	NTN          string
	ContactPhone string
	ContactEmail string
	CreatedAt    time.Time `gorm:"autoCreateTime"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime"`

	Branches []Branch `gorm:"foreignKey:OrganizationID"`
}
