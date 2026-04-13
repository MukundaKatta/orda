package middleware

import (
	"fmt"
	"log"
	"os"

	"github.com/scharph/orda/internal/database"
	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/util"
)

func AuthInit() {
	initSessionConfig()

	db := database.DB

	// Create system admin user (tenant_id = "SYSTEM") for super admin access
	var adminUser domain.User
	if db.Where("tenant_id = ? AND username = ?", "SYSTEM", "admin").First(&adminUser).RowsAffected == 0 {
		initialPassword := "admin"
		if os.Getenv("APP_ENV") == "production" {
			initialPassword = util.PasswordGenerator(30)
		} else {
			fmt.Println("# # # # # # # # # # # # # # # # # # # # # # # # # #")
			fmt.Println("# # # DEVELOPMENT MODE - UNSAFE PASSWORD USED # # #")
			fmt.Println("# # # # # # # # # # # # # # # # # # # # # # # # # #")
		}

		hashed, err := util.HashPassword(initialPassword)
		if err != nil {
			log.Fatalf("Error hashing password: %v\n", err)
		}

		if db.Create(&domain.User{
			TenantID: "SYSTEM",
			Username: "admin",
			Password: hashed,
			Role: domain.Role{
				TenantID: "SYSTEM",
				Name:     "superadmin",
			},
		}).Error != nil {
			log.Fatalf("Error creating system admin user: %v\n", err)
			panic(1)
		}
		log.Println("System admin user created")
		log.Printf("Initial Password: '%s'", initialPassword)
	} else if os.Getenv("APP_ENV") != "production" {
		log.Println("-------------------------------------------")
		log.Println()
		log.Println("NON PRODUCTION ENVIRONMENT")
		log.Println("OVERWRITE ADMIN PASSWORD TO 'admin'")
		log.Println("This is not recommended in production environment")
		log.Println()
		log.Println("-------------------------------------------")
		adminUser.Password, _ = util.HashPassword("admin")
		if err := db.Save(&adminUser).Error; err != nil {
			log.Fatalf("Error saving admin user: %v\n", err)
		}
	} else {
		log.Println("System admin user already exists")
	}

	// Seed default tenant admin if a default tenant exists
	if database.DefaultTenantID != "" {
		var tenantAdmin domain.User
		if db.Where("tenant_id = ? AND username = ?", database.DefaultTenantID, "admin").First(&tenantAdmin).RowsAffected == 0 {
			initialPassword := "admin"
			if os.Getenv("APP_ENV") == "production" {
				initialPassword = util.PasswordGenerator(30)
			}

			hashed, err := util.HashPassword(initialPassword)
			if err != nil {
				log.Fatalf("Error hashing password: %v\n", err)
			}

			if err := db.Create(&domain.User{
				TenantID: database.DefaultTenantID,
				Username: "admin",
				Password: hashed,
				Role: domain.Role{
					TenantID: database.DefaultTenantID,
					Name:     "tenant_admin",
				},
			}).Error; err != nil {
				log.Printf("Warning: could not create default tenant admin: %v\n", err)
			} else {
				log.Printf("Default tenant admin created (password: '%s')\n", initialPassword)
			}
		}
	}
}
