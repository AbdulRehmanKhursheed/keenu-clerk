package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// EmployeeBranch maps a Zitadel user to their branch assignment.
// All other employee data (email, name, role, active) comes from Zitadel.
type EmployeeBranch struct {
	ZitadelUserID       string         `gorm:"primaryKey"`
	OrganizationID      uuid.UUID      `gorm:"type:uuid;not null;index"`
	PrimaryBranchID     uuid.UUID      `gorm:"type:uuid;not null;index"`
	AuthorizedBranchIDs pq.StringArray `gorm:"type:uuid[];not null;default:'{}'"`
	CreatedAt           time.Time      `gorm:"autoCreateTime"`
	UpdatedAt           time.Time      `gorm:"autoUpdateTime"`

	Organization  Organization `gorm:"foreignKey:OrganizationID"`
	PrimaryBranch Branch       `gorm:"foreignKey:PrimaryBranchID"`
}

func (EmployeeBranch) TableName() string {
	return "employee_branches"
}
