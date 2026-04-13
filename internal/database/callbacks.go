package database

import (
	"fmt"
	"reflect"

	"gorm.io/gorm"
)

// RegisterTenantCallbacks registers GORM callbacks that enforce tenant_id is set on create.
// This acts as a safety net to prevent accidental cross-tenant data leakage.
func RegisterTenantCallbacks(db *gorm.DB) {
	db.Callback().Create().Before("gorm:create").Register("tenant:validate_create", validateTenantOnCreate)
}

func validateTenantOnCreate(db *gorm.DB) {
	if db.Statement.Schema == nil {
		return
	}

	// Check if the model has a TenantID field
	field := db.Statement.Schema.LookUpField("TenantID")
	if field == nil {
		return
	}

	// Get the destination value
	dest := db.Statement.ReflectValue
	if !dest.IsValid() {
		return
	}

	switch dest.Kind() {
	case reflect.Struct:
		tenantField := dest.FieldByName("TenantID")
		if tenantField.IsValid() && tenantField.String() == "" {
			_ = db.AddError(fmt.Errorf("tenant_id must be set when creating %s", db.Statement.Schema.Name))
		}
	case reflect.Slice:
		for i := 0; i < dest.Len(); i++ {
			elem := dest.Index(i)
			if elem.Kind() == reflect.Ptr {
				elem = elem.Elem()
			}
			tenantField := elem.FieldByName("TenantID")
			if tenantField.IsValid() && tenantField.String() == "" {
				_ = db.AddError(fmt.Errorf("tenant_id must be set when creating %s", db.Statement.Schema.Name))
				return
			}
		}
	}
}
