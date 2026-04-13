package domain

import (
	"fmt"
)

type Role struct {
	Base
	TenantID string `gorm:"size:36;index;not null"`
	Tenant   Tenant `gorm:"foreignKey:TenantID"`
	Name     string
	Users    []User `gorm:"foreignKey:RoleId;constraint:OnDelete:CASCADE;"`
}

func (r Role) String() string {
	return fmt.Sprintf("[%s] %s (%d users)", r.ID, r.Name, len(r.Users))
}

type User struct {
	Base
	TenantID string `gorm:"size:36;not null;uniqueIndex:idx_tenant_username"`
	Tenant   Tenant `gorm:"foreignKey:TenantID"`
	Username string `gorm:"not null;size:50;uniqueIndex:idx_tenant_username" validate:"required,min=3,max=50"`
	Password string `gorm:"size:255;" validate:"max=255"`
	PIN      string `gorm:"size:255;" json:"-"`
	RoleId   string `gorm:"not null;size:36;"`
	Role     Role   `gorm:"foreignKey:RoleId"`
}

func (u User) String() string {
	return fmt.Sprintf("[%s] %s (role: %s)", u.ID, u.Username, u.Role.Name)
}
