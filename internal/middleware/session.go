package middleware

import (
	"os"
	"time"

	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/google/uuid"
	"github.com/scharph/orda/internal/config"
	"gorm.io/gorm"
)

var (
	Store *session.Store
)

type Session struct {
	gorm.Model
	UserID    uint      `json:"user_id"`
	Token     string    `json:"token" gorm:"unique;not null"`
	ExpiresAt time.Time `json:"expires_at"`
}

func initSessionConfig() {

	key := "cookie:session_id"
	if os.Getenv("ENV") == "production" {
		key = "cookie:__Host-orda-session"
	}

	// Use default memory storage for sessions
	Store = session.New(session.Config{
		Expiration:     time.Hour * 24,
		CookieHTTPOnly: true,
		CookieSecure:   true,
		CookieSameSite: config.Cookie_sameSite,
		KeyGenerator:   func() string { return uuid.New().String() },
		KeyLookup:      key,
	})

}
