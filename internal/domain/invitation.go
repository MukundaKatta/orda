package domain

import (
	"database/sql"
	"fmt"
)

type Invitation struct {
	Base
	TenantID  string       `gorm:"size:36;index;not null"`
	Tenant    Tenant       `gorm:"foreignKey:TenantID"`
	Token     string       `gorm:"size:64;uniqueIndex;not null"`
	Roles     []Role       `gorm:"many2many:invitation_roles;"`
	MaxUses   int          `gorm:"default:0"`
	Uses      int          `gorm:"default:0"`
	ExpiresAt sql.NullTime
	Active    bool         `gorm:"default:true"`
}

func (i Invitation) String() string {
	return fmt.Sprintf("[%s] token:%s tenant:%s uses:%d/%d", i.ID, i.Token, i.TenantID, i.Uses, i.MaxUses)
}
