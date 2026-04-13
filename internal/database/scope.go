package database

import "gorm.io/gorm"

// TenantScope returns a GORM scope that filters queries by tenant_id.
// Apply to all tenant-aware queries: db.Scopes(TenantScope(tenantID)).Find(&results)
func TenantScope(tenantID string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("tenant_id = ?", tenantID)
	}
}
