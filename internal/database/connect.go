package database

import (
	"fmt"
	"log"
	"os"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/scharph/orda/internal/config"
	"github.com/scharph/orda/internal/domain"
)

var DB *gorm.DB

// ConnectDB connect to db
func Connect() {
	var err error

	c := config.GetConfig().Database

	// refer https://github.com/go-sql-driver/mysql#dsn-data-source-name for details
	// "user:pass@tcp(127.0.0.1:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local"
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		c.User,
		c.Password,
		c.Host,
		c.Port,
		c.Name,
	)
	/*
		NOTE:
		To handle time.Time correctly, you need to include parseTime as a parameter. (more parameters)
		To fully support UTF-8 encoding, you need to change charset=utf8 to charset=utf8mb4. See this product for a detailed explanation
	*/

	newLogger := logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags), // io writer
		logger.Config{
			SlowThreshold:             time.Second,   // Slow SQL threshold
			LogLevel:                  logger.Silent, // Log level
			IgnoreRecordNotFoundError: true,          // Ignore ErrRecordNotFound error for logger
			ParameterizedQueries:      true,          // Don't include params in the SQL log
			Colorful:                  true,          // Disable color
		},
	)

	DB, err = gorm.Open(mysql.New(
		mysql.Config{
			DSN: dsn,
		},
	), &gorm.Config{
		Logger: newLogger,
		NowFunc: func() time.Time {
			tz, err := time.LoadLocation(config.GetConfig().Server.TZ)
			if err != nil {
				log.Fatal("Failed to load timezone. \n", err)
				os.Exit(2)
			}
			return time.Now().In(tz)
		},
	})

	if err != nil {
		log.Println("Failed to connect to mysql database. FALLBACK to SQLite\n", err)

		DB, err = gorm.Open(sqlite.Open("orda-local.db"), &gorm.Config{})
		if err != nil {
			log.Fatal("Failed to connect to sqlite database. \n", err)
			os.Exit(2)
		}
	}

	log.Println("Connection Opened to Database")

	if err := DB.AutoMigrate(
		&domain.Tenant{},
		&domain.Invitation{},

		&domain.Role{},
		&domain.User{},

		&domain.Transaction{},
		&domain.TransactionItem{},

		&domain.AccountGroup{},
		&domain.Account{},

		&domain.AccountHistory{},

		&domain.ProductGroup{},
		&domain.Product{},

		&domain.View{},
		&domain.ViewRole{},
		&domain.ViewProduct{},

		&domain.TransactionHistory{},
		&domain.Summary{},
	); err != nil {
		log.Fatal("Failed to migrate database. \n", err)
		return
	}
	log.Println("Database Migrated")

	RegisterTenantCallbacks(DB)

	DatabaseInit(DB)
}

// DefaultTenantID is the ID of the default tenant created on first startup.
// Used for migration of pre-multi-tenant data.
var DefaultTenantID string

func DatabaseInit(db *gorm.DB) {
	// Ensure default tenant exists
	defaultTenant := &domain.Tenant{
		Name:   "Default",
		Slug:   "default",
		Email:  "admin@localhost",
		Active: true,
	}
	if db.Where("slug = ?", defaultTenant.Slug).First(defaultTenant).RowsAffected == 0 {
		// Set a placeholder password (super admin will change it)
		defaultTenant.Password = "$2a$10$placeholder"
		if err := db.Create(defaultTenant).Error; err != nil {
			log.Fatalln("Error creating default tenant:", err)
		}
		log.Printf("Default tenant '%s' created", defaultTenant.Name)
	}
	DefaultTenantID = defaultTenant.ID

	// Backfill tenant_id for any existing rows that have empty tenant_id
	backfillTenantID(db, DefaultTenantID)

	// Ensure default account group exists for the default tenant
	defaultAccountGroup := &domain.AccountGroup{
		Name:     "Default",
		TenantID: DefaultTenantID,
	}
	if db.Where("name = ? AND tenant_id = ?", defaultAccountGroup.Name, DefaultTenantID).First(defaultAccountGroup).RowsAffected == 0 {
		if err := db.Create(defaultAccountGroup).Error; err != nil {
			log.Fatalln("Error creating default account group:", err)
		}
		log.Printf("Account group '%s' created for default tenant", defaultAccountGroup.Name)
	}
}

// backfillTenantID assigns the default tenant to any rows with empty tenant_id.
// This handles migration from the pre-multi-tenant schema.
func backfillTenantID(db *gorm.DB, tenantID string) {
	tables := []string{
		"roles", "users", "accounts", "account_groups",
		"account_histories", "product_groups", "products",
		"views", "transactions", "transaction_histories", "summaries",
	}
	for _, table := range tables {
		result := db.Exec(
			fmt.Sprintf("UPDATE %s SET tenant_id = ? WHERE tenant_id = '' OR tenant_id IS NULL", table),
			tenantID,
		)
		if result.RowsAffected > 0 {
			log.Printf("Backfilled %d rows in %s with default tenant_id", result.RowsAffected, table)
		}
	}
}
