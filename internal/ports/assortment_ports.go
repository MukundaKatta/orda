package ports

import (
	"context"

	"github.com/gofiber/fiber/v2"
	"github.com/scharph/orda/internal/domain"
)

type ProductGroupRequest struct {
	Name     string `json:"name"`
	Desc     string `json:"desc"`
	Priority int    `json:"priority"`
}

type ProductGroupResponse struct {
	ID       string            `json:"id"`
	Name     string            `json:"name"`
	Desc     string            `json:"desc"`
	Deposit  *ProductResponse  `json:"deposit,omitempty"`
	Products []ProductResponse `json:"products,omitempty"`
	Priority int               `json:"priority"`
}

type ProductRequest struct {
	ID      string `json:"id,omitempty"`
	Name    string `json:"name"`
	Desc    string `json:"desc"`
	Price   int32  `json:"price"`
	Active  bool   `json:"active"`
	Deposit bool   `json:"deposit"`
}

type ProductResponse struct {
	ID      string `json:"id,omitempty"`
	Name    string `json:"name,omitempty"`
	Desc    string `json:"desc,omitempty"`
	Price   int32  `json:"price"`
	Active  bool   `json:"active,omitempty"`
	GroupId string `json:"group_id,omitzero"`
}

type DepositProduct struct {
	Price  int32 `json:"price"`
	Active bool  `json:"active"`
}

type IProductGroupRepository interface {
	Create(ctx context.Context, productGroup domain.ProductGroup) (*domain.ProductGroup, error)
	Read(ctx context.Context, tenantID string) ([]*domain.ProductGroup, error)
	ReadByID(ctx context.Context, tenantID, id string) (*domain.ProductGroup, error)
	Update(ctx context.Context, tenantID string, productGroup domain.ProductGroup) (*domain.ProductGroup, error)
	Delete(ctx context.Context, tenantID string, productGroup domain.ProductGroup) error
	AppendProducts(ctx context.Context, group *domain.ProductGroup, products ...*domain.Product) error
	RemoveProducts(ctx context.Context, group *domain.ProductGroup, products ...*domain.Product) error
	ReadProducts(ctx context.Context, group *domain.ProductGroup) (domain.Products, error)
}

type IProductRepository interface {
	Read(ctx context.Context, tenantID string) ([]*domain.Product, error)
	ReadById(ctx context.Context, tenantID, id string) (*domain.Product, error)
	ReadByIds(ctx context.Context, tenantID string, ids ...string) (domain.Products, error)
	ReadByGroupId(ctx context.Context, tenantID, id string) (domain.Products, error)
	Update(ctx context.Context, tenantID string, p domain.Product) (*domain.Product, error)
	Delete(ctx context.Context, tenantID string, p domain.Product) error

	// Deposit
	GetDeposit(ctx context.Context, tenantID, groupid string) (*domain.Product, error)
	SetOrUpdateDeposit(ctx context.Context, tenantID, groupid string, price int32, active bool) (*domain.Product, error)
	DeleteDeposit(ctx context.Context, tenantID, groupid string) error

	// Views
	GetProductViews(ctx context.Context, p *domain.Product) ([]*domain.ViewProduct, error)
	AppendProductViews(ctx context.Context, p *domain.Product, vps ...*domain.ViewProduct) error
	ReplaceProductViews(ctx context.Context, p *domain.Product, vps ...*domain.ViewProduct) error
	RemoveProductViews(ctx context.Context, id string, viewIds ...string) error
}

type IAssortmentService interface {
	// Product Groups
	CreateProductGroup(ctx context.Context, tenantID string, productGroup ProductGroupRequest) (*ProductGroupResponse, error)
	ReadProductGroups(ctx context.Context, tenantID string) ([]ProductGroupResponse, error)
	ReadProductGroup(ctx context.Context, tenantID, id string) (*ProductGroupResponse, error)
	UpdateProductGroup(ctx context.Context, tenantID, id string, productGroup ProductGroupRequest) (*ProductGroupResponse, error)
	DeleteProductGroup(ctx context.Context, tenantID, id string) error

	//Deposit
	SetDepositToGroup(ctx context.Context, tenantID, id string, dpr DepositProduct) error
	RemoveDepositFromGroup(ctx context.Context, tenantID, id string) error

	// Products
	ReadProducts(ctx context.Context, tenantID string) ([]*ProductResponse, error)
	ReadProductById(ctx context.Context, tenantID, id string) (*ProductResponse, error)
	ReadProductsGroupById(ctx context.Context, tenantID, id string) ([]*ProductResponse, error)
	AddProductsToGroup(ctx context.Context, tenantID, id string, products ...ProductRequest) error
	RemoveProduct(ctx context.Context, tenantID, id string) error
	UpdateProduct(ctx context.Context, tenantID string, product ProductRequest) (*ProductResponse, error)
	ToggleProduct(ctx context.Context, tenantID, productID string) error

	// Views
	SetProductViews(ctx context.Context, tenantID, id string, views ...*ViewProductRequest) error
	AddProductViews(ctx context.Context, tenantID, id string, views ...*ViewProductRequest) error
	RemoveProductViews(ctx context.Context, tenantID, id string, viewsIds ...string) error
}

type IAssortmentHandlers interface {
	// Product Group
	CreateGroup(c *fiber.Ctx) error
	ReadGroups(c *fiber.Ctx) error
	ReadGroup(c *fiber.Ctx) error
	UpdateGroup(c *fiber.Ctx) error
	DeleteGroup(c *fiber.Ctx) error

	// Deposit
	SetDeposit(c *fiber.Ctx) error
	RemoveDeposit(c *fiber.Ctx) error

	// Products
	ReadProducts(c *fiber.Ctx) error
	AddProducts(c *fiber.Ctx) error
	RemoveProduct(c *fiber.Ctx) error
	ReadProductById(c *fiber.Ctx) error
	UpdateProduct(c *fiber.Ctx) error
	ToggleProduct(c *fiber.Ctx) error

	// Views
	SetOrAddViews(c *fiber.Ctx) error
	RemoveViews(c *fiber.Ctx) error
}
