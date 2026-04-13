package domain

type Summary struct {
	Base
	TenantID string `gorm:"size:36;index;not null"`
	Tenant   Tenant `gorm:"foreignKey:TenantID"`
	Type     uint8
	Content map[string]any `gorm:"serializer:json"`
}
