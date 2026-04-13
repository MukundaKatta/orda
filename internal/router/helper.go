package router

import (
	"github.com/scharph/orda/internal/accesscontrol"
	"github.com/scharph/orda/internal/database"
	"github.com/scharph/orda/internal/handlers"
	"github.com/scharph/orda/internal/middleware"
	"github.com/scharph/orda/internal/ports"
	"github.com/scharph/orda/internal/repository/account"
	"github.com/scharph/orda/internal/repository/assortment"
	"github.com/scharph/orda/internal/repository/invitation"
	"github.com/scharph/orda/internal/repository/statistics"
	"github.com/scharph/orda/internal/repository/tenant"
	"github.com/scharph/orda/internal/repository/transaction"
	"github.com/scharph/orda/internal/repository/user"
	"github.com/scharph/orda/internal/repository/view"
	"github.com/scharph/orda/internal/service"
)

type Server struct {
	userHandlers        ports.IUserHandlers
	authHandlers        ports.IAuthHandlers
	roleHandlers        ports.IRoleHandlers
	accountHandlers     ports.IAccountHandlers
	assortmentHandlers  ports.IAssortmentHandlers
	viewHandlers        ports.IViewHandlers
	transactionHandlers ports.ITransactionHandlers
	orderHandlers       ports.IOrderHandlers
	statisticsHandlers  ports.IStatisticsHandlers
	tenantHandlers      ports.ITenantHandlers
	invitationHandlers  ports.IInvitationHandlers
}

func NewServer() *Server {

	db := database.DB

	// repositories
	userRepo := user.NewUserRepo(db)
	roleRepo := user.NewRoleRepo(db)
	accountRepo := account.NewAccountRepo(db)
	accountGroupRepo := account.NewAccountGroupRepo(db)
	accountHistoryRepo := account.NewAccountHistoryRepo(db)
	productGroupRepo := assortment.NewProductGroupRepo(db)
	productRepo := assortment.NewProductRepo(db)
	viewRepo := view.NewViewRepository(db)
	viewProductRepo := view.NewViewProductRepo(db)
	transactionRepo := transaction.NewTransactionRepository(db)
	transactionItemRepo := transaction.NewTransactionItemRepository(db)
	tenantRepo := tenant.NewTenantRepo(db)
	invitationRepo := invitation.NewInvitationRepo(db)

	rawDB, _ := db.DB()
	statisticsRepo, err := statistics.NewStatisticsRepo(rawDB)
	if err != nil {
		panic(err)
	}

	// services
	userService := service.NewUserService(userRepo, roleRepo)
	roleService := service.NewRoleService(roleRepo)
	accountService := service.NewAccountService(accountRepo, accountGroupRepo, accountHistoryRepo)
	assortmentService := service.NewAssortmentService(productRepo, productGroupRepo)
	viewService := service.NewViewService(viewRepo, viewProductRepo)
	transactionService := service.NewTransactionService(transactionRepo, transactionItemRepo, productRepo, accountService)
	orderService := service.NewOrderService(viewRepo, viewProductRepo, transactionRepo, accountRepo, productRepo)
	statisticsService := service.NewStatisticsService(statisticsRepo)
	tenantService := service.NewTenantService(tenantRepo)
	invitationService := service.NewInvitationService(invitationRepo, roleRepo, userRepo)

	// handlers
	userHandlers := handlers.NewUserHandlers(userService)
	roleHandlers := handlers.NewRoleHandlers(roleService)
	authHandlers := handlers.NewAuthHandlers(userService, tenantService, *middleware.Store, accesscontrol.PolicySyncInstance)
	accountHandlers := handlers.NewAccountHandlers(accountService)
	assortmentHandlers := handlers.NewAssortmentHandler(assortmentService)
	viewHandlers := handlers.NewViewHandlers(viewService)
	transactionHandlers := handlers.NewTransactionHandler(transactionService)
	orderHandlers := handlers.NewOrderHandlers(orderService)
	statisticsHandlers := handlers.NewStatisticsHandler(statisticsService)
	tenantHandlers := handlers.NewTenantHandlers(tenantService)
	invitationHandlers := handlers.NewInvitationHandlers(invitationService)

	return &Server{
		userHandlers:        userHandlers,
		authHandlers:        authHandlers,
		roleHandlers:        roleHandlers,
		accountHandlers:     accountHandlers,
		assortmentHandlers:  assortmentHandlers,
		viewHandlers:        viewHandlers,
		transactionHandlers: transactionHandlers,
		orderHandlers:       orderHandlers,
		statisticsHandlers:  statisticsHandlers,
		tenantHandlers:      tenantHandlers,
		invitationHandlers:  invitationHandlers,
	}
}
