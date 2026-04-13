package router

import (
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/filesystem"
	"github.com/gofiber/fiber/v2/middleware/healthcheck"
	"github.com/gofiber/fiber/v2/middleware/logger"

	"github.com/scharph/orda/internal/build"
	"github.com/scharph/orda/internal/middleware"
	"github.com/scharph/orda/web/client"
)

func (s *Server) SetupRoutes(app *fiber.App) {

	app.Use("/", filesystem.New(filesystem.Config{
		Root:       http.FS(client.Assets),
		PathPrefix: "dist/client/browser",
		Browse:     true,
		Index:      "index.html",
	}))

	app.Use(cors.New(cors.Config{
		AllowOrigins:     "http://localhost:4200",
		AllowCredentials: true,
		AllowMethods:     "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders:     "Content-Type, Authorization, X-Requested-With",
	}))

	app.Use(healthcheck.New(healthcheck.Config{
		LivenessProbe: func(c *fiber.Ctx) bool {
			return true
		},
		LivenessEndpoint: "/live",
		ReadinessProbe: func(c *fiber.Ctx) bool {
			return true
		},
		ReadinessEndpoint: "/ready",
	}))

	app.Use(func(c *fiber.Ctx) error {
		sess, err := middleware.Store.Get(c)
		if err != nil {
			return err
		}
		c.Locals("session", sess)
		return c.Next()
	})

	// Auth routes (public)
	auth := app.Group("/auth", logger.New(logger.Config{
		Format: "[auth] ${time} ${status} - ${latency} ${method} ${path}\n",
	}))
	auth.Post("/tenant/login", s.authHandlers.TenantLogin)
	auth.Post("/user/login", s.authHandlers.UserLogin)
	auth.Post("/user/switch", s.authHandlers.UserSwitch)
	auth.Post("/system/login", s.authHandlers.SystemLogin)
	auth.Post("/logout", s.authHandlers.Logout)
	auth.Get("/session", s.authHandlers.Session)
	auth.Get("/policy", s.authHandlers.RequireUserAuth, s.authHandlers.Policy)

	// Public invitation endpoints (no auth required)
	join := app.Group("/api/v1/invitations", logger.New(logger.Config{
		Format: "[join] ${time} ${status} - ${latency} ${method} ${path}\n",
	}))
	join.Get("/:token/info", s.invitationHandlers.GetInfo)
	join.Post("/:token/register", s.invitationHandlers.Register)

	// Protected API routes (require tenant + user auth)
	api := app.Group("/api/v1", logger.New(logger.Config{
		Format: "[api] ${time} ${status} - ${latency} ${method} ${path}\n",
	}), s.authHandlers.RequireUserAuth)

	api.Get("/version", func(c *fiber.Ctx) error {
		return c.Status(http.StatusOK).JSON(
			fiber.Map{
				"version": build.GetVersion(),
				"time":    build.GetTime(),
				"build":   build.GetBuild(),
			})
	})

	// User
	user := api.Group("/user", s.authHandlers.RequirePermission("users", "read"))
	user.Get("/", s.userHandlers.GetAll)
	user.Post("/", s.authHandlers.RequirePermission("users", "write"), s.userHandlers.Register)
	user.Get("/:id", s.userHandlers.GetOne)
	user.Put("/:id", s.authHandlers.RequirePermission("users", "write"), s.userHandlers.Update)
	user.Delete("/:id", s.authHandlers.RequirePermission("users", "delete"), s.userHandlers.Delete)

	// Role
	role := api.Group("/role", s.authHandlers.RequirePermission("roles", "read"))
	role.Get("/", s.roleHandlers.GetAll)
	role.Post("/", s.authHandlers.RequirePermission("roles", "write"), s.roleHandlers.Create)
	role.Put("/:id", s.authHandlers.RequirePermission("roles", "write"), s.roleHandlers.Update)
	role.Get("/:id", s.roleHandlers.GetOne)
	role.Delete("/:id", s.authHandlers.RequirePermission("roles", "delete"), s.roleHandlers.Delete)

	// Account
	account := api.Group("/account")
	account.Get("/", s.authHandlers.RequirePermission("accounts", "read"), s.accountHandlers.GetAll)
	account.Get("/:id", s.authHandlers.RequirePermission("accounts", "read"), s.accountHandlers.GetById)
	account.Put("/:id", s.authHandlers.RequirePermission("accounts", "write"), s.accountHandlers.Update)
	account.Post("/", s.authHandlers.RequirePermission("accounts", "write"), s.accountHandlers.Create)
	account.Post("/:id/deposit", s.authHandlers.RequirePermission("accounts", "write"), s.accountHandlers.Deposit)
	account.Post("/deposit", s.authHandlers.RequirePermission("accounts", "write"), s.accountHandlers.DepositMany)
	account.Post("/:id/correct", s.authHandlers.RequirePermission("accounts", "write"), s.accountHandlers.Correct)
	account.Delete("/:id", s.authHandlers.RequirePermission("accounts", "delete"), s.accountHandlers.Delete)

	accountHistory := api.Group("/account-history")
	accountHistory.Get("/", s.authHandlers.RequirePermission("accounts", "read"), s.accountHandlers.GetHistory)

	// Account Group
	accountGroup := api.Group("/account-group")
	accountGroup.Get("/", s.authHandlers.RequirePermission("accounts", "read"), s.accountHandlers.GetAllGroups)
	accountGroup.Get("/:id", s.authHandlers.RequirePermission("accounts", "read"), s.accountHandlers.GetGroupAccounts)
	accountGroup.Post("/", s.authHandlers.RequirePermission("accounts", "write"), s.accountHandlers.CreateGroup)
	accountGroup.Post("/:id/deposit", s.authHandlers.RequirePermission("accounts", "write"), s.accountHandlers.DepositGroup)
	accountGroup.Delete("/:id", s.authHandlers.RequirePermission("accounts", "delete"), s.accountHandlers.DeleteGroup)

	// Assortment
	assortmentGroup := api.Group("/assortment")

	group := assortmentGroup.Group("/group")
	group.Get("/", s.authHandlers.RequirePermission("assortment", "read"), s.assortmentHandlers.ReadGroups)
	group.Get("/:id", s.authHandlers.RequirePermission("assortment", "read"), s.assortmentHandlers.ReadGroup)
	group.Post("/", s.authHandlers.RequirePermission("assortment", "write"), s.assortmentHandlers.CreateGroup)
	group.Put("/:id", s.authHandlers.RequirePermission("assortment", "write"), s.assortmentHandlers.UpdateGroup)
	group.Delete("/:id", s.authHandlers.RequirePermission("assortment", "delete"), s.assortmentHandlers.DeleteGroup)
	group.Post("/:id/products", s.authHandlers.RequirePermission("assortment", "write"), s.assortmentHandlers.AddProducts)
	group.Put("/:id/deposit", s.authHandlers.RequirePermission("assortment", "write"), s.assortmentHandlers.SetDeposit)
	group.Delete("/:id/deposit", s.authHandlers.RequirePermission("assortment", "delete"), s.assortmentHandlers.RemoveDeposit)

	product := assortmentGroup.Group("/product")
	product.Get("/", s.authHandlers.RequirePermission("assortment", "read"), s.assortmentHandlers.ReadProducts)
	product.Get("/:id", s.authHandlers.RequirePermission("assortment", "read"), s.assortmentHandlers.ReadProductById)
	product.Put("/:id", s.authHandlers.RequirePermission("assortment", "write"), s.assortmentHandlers.UpdateProduct)
	product.Patch("/:id/toggle", s.authHandlers.RequirePermission("assortment", "write"), s.assortmentHandlers.ToggleProduct)
	product.Delete("/:id", s.authHandlers.RequirePermission("assortment", "delete"), s.assortmentHandlers.RemoveProduct)
	product.Patch("/:id/views", s.authHandlers.RequirePermission("assortment", "write"), s.assortmentHandlers.SetOrAddViews)
	product.Delete("/:id/views", s.authHandlers.RequirePermission("assortment", "delete"), s.assortmentHandlers.RemoveViews)

	// Transactions
	transactions := api.Group("/transactions")
	transactions.Get("/", s.authHandlers.RequirePermission("transactions", "read"), s.transactionHandlers.Read)
	transactions.Get("/summary", s.authHandlers.RequirePermission("transactions", "read"), s.transactionHandlers.ReadSummaryFromTo)
	transactions.Get("/summarybydate", s.authHandlers.RequirePermission("transactions", "read"), s.transactionHandlers.ReadSummaryAt)
	transactions.Post("/", s.authHandlers.RequirePermission("transactions", "write"), s.transactionHandlers.Create)
	transactions.Get("/:id", s.authHandlers.RequirePermission("transactions", "read"), s.transactionHandlers.ReadById)
	transactions.Delete("/:id", s.authHandlers.RequirePermission("transactions", "delete"), s.transactionHandlers.Delete)

	// Views
	views := api.Group("/views")
	views.Post("/", s.authHandlers.RequirePermission("views", "write"), s.viewHandlers.Create)
	views.Get("/", s.authHandlers.RequirePermission("views", "read"), s.viewHandlers.ReadMany)
	views.Get("/:id", s.authHandlers.RequirePermission("views", "read"), s.viewHandlers.ReadOne)
	views.Put("/:id", s.authHandlers.RequirePermission("views", "write"), s.viewHandlers.Update)
	views.Delete("/:id", s.authHandlers.RequirePermission("views", "delete"), s.viewHandlers.Delete)

	views.Get("/:id/roles", s.authHandlers.RequirePermission("views", "read"), s.viewHandlers.GetRoles)
	views.Put("/:id/roles", s.authHandlers.RequirePermission("views", "write"), s.viewHandlers.SetRoles)
	views.Delete("/:id/roles", s.authHandlers.RequirePermission("views", "delete"), s.viewHandlers.RemoveRoles)

	views.Get("/:id/products", s.authHandlers.RequirePermission("views", "read"), s.viewHandlers.GetProducts)
	views.Put("/:id/products", s.authHandlers.RequirePermission("views", "write"), s.viewHandlers.SetOrAddProducts)
	views.Delete("/:id/products", s.authHandlers.RequirePermission("views", "delete"), s.viewHandlers.RemoveProducts)

	// Order
	order := api.Group("/order")
	order.Get("/views", s.orderHandlers.GetOrderViews)
	order.Get("/views/:id", s.orderHandlers.GetOrderViewProducts)
	order.Post("/checkout", s.authHandlers.RequirePermission("transactions", "write"), s.transactionHandlers.Create)

	// Statistics
	stats := api.Group("/stats", s.authHandlers.RequirePermission("statistics", "read"))
	stats.Get("/transactions/qty", s.statisticsHandlers.GetTransactionCntDates)
	stats.Get("/transactions/dates", s.statisticsHandlers.GetTransactionDates)
	stats.Get("/products", s.statisticsHandlers.GetProductsForDateRange)
	stats.Get("/products/qty", s.statisticsHandlers.GetProductsQtyForDateRange)
	stats.Get("/paymentoptions", s.statisticsHandlers.GetPaymentOptionsForDateRange)

	// Invitations (tenant-scoped, protected)
	invitations := api.Group("/invitations")
	invitations.Get("/", s.authHandlers.RequirePermission("invitations", "read"), s.invitationHandlers.GetAll)
	invitations.Post("/", s.authHandlers.RequirePermission("invitations", "write"), s.invitationHandlers.Create)
	invitations.Delete("/:id", s.authHandlers.RequirePermission("invitations", "delete"), s.invitationHandlers.Delete)

	// Super admin routes (system auth only)
	system := app.Group("/api/v1/system", logger.New(logger.Config{
		Format: "[system] ${time} ${status} - ${latency} ${method} ${path}\n",
	}), s.authHandlers.RequireSystemAuth)
	system.Get("/tenants", s.tenantHandlers.GetAll)
	system.Post("/tenants", s.tenantHandlers.Create)
	system.Get("/tenants/:id", s.tenantHandlers.GetOne)
	system.Put("/tenants/:id", s.tenantHandlers.Update)
	system.Delete("/tenants/:id", s.tenantHandlers.Delete)
}
