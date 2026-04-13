package domain

import "fmt"

type Tenant struct {
	Base
	Name     string `gorm:"size:100;not null"`
	Slug     string `gorm:"size:50;uniqueIndex;not null"`
	Email    string `gorm:"size:255;uniqueIndex;not null"`
	Password string `gorm:"size:255;not null" json:"-"`
	Active   bool   `gorm:"default:true"`
}

func (t Tenant) String() string {
	return fmt.Sprintf("[%s] %s (%s)", t.ID, t.Name, t.Email)
}
