package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"gorm.io/gorm"
)

type AssortmentService struct {
	products ports.IProductRepository
	groups   ports.IProductGroupRepository
}

var _ ports.IAssortmentService = (*AssortmentService)(nil)

func NewAssortmentService(products ports.IProductRepository, groups ports.IProductGroupRepository) *AssortmentService {
	return &AssortmentService{products, groups}
}

// Product Groups
func (s *AssortmentService) CreateProductGroup(ctx context.Context, tenantID string, productGroup ports.ProductGroupRequest) (*ports.ProductGroupResponse, error) {
	group := domain.ProductGroup{
		Name:     productGroup.Name,
		Desc:     productGroup.Desc,
		Priority: productGroup.Priority,
	}
	created, err := s.groups.Create(ctx, group)
	if err != nil {
		return nil, err
	}

	return &ports.ProductGroupResponse{
		ID:       created.ID,
		Name:     created.Name,
		Desc:     created.Desc,
		Priority: created.Priority,
	}, nil
}

func (s *AssortmentService) ReadProductGroups(ctx context.Context, tenantID string) ([]ports.ProductGroupResponse, error) {
	groups, err := s.groups.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	var response []ports.ProductGroupResponse
	for _, group := range groups {
		response = append(response, ports.ProductGroupResponse{
			ID:       group.ID,
			Name:     group.Name,
			Desc:     group.Desc,
			Priority: group.Priority,
		})
	}
	return response, nil
}

func (s *AssortmentService) ReadProductGroup(ctx context.Context, tenantID, id string) (*ports.ProductGroupResponse, error) {
	group, err := s.groups.ReadByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	deposit, err := s.products.GetDeposit(ctx, tenantID, id)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	res := &ports.ProductGroupResponse{
		ID:       group.ID,
		Name:     group.Name,
		Desc:     group.Desc,
		Priority: group.Priority,
	}
	if deposit != nil {
		res.Deposit = &ports.ProductResponse{
			Price:  deposit.Price,
			Active: deposit.Active,
		}
	}
	return res, nil
}

func (s *AssortmentService) UpdateProductGroup(ctx context.Context, tenantID, id string, productGroup ports.ProductGroupRequest) (*ports.ProductGroupResponse, error) {
	group := domain.ProductGroup{
		Base:     domain.Base{ID: id},
		Name:     productGroup.Name,
		Desc:     productGroup.Desc,
		Priority: productGroup.Priority,
	}

	updated, err := s.groups.Update(ctx, tenantID, group)
	if err != nil {
		return nil, err
	}

	return &ports.ProductGroupResponse{
		ID:       updated.ID,
		Name:     updated.Name,
		Desc:     updated.Desc,
		Priority: updated.Priority,
	}, nil
}

func (s *AssortmentService) DeleteProductGroup(ctx context.Context, tenantID, id string) error {
	group := domain.ProductGroup{
		Base: domain.Base{ID: id},
	}
	return s.groups.Delete(ctx, tenantID, group)
}

func (s *AssortmentService) SetDepositToGroup(ctx context.Context, tenantID, id string, dpr ports.DepositProduct) error {
	group, err := s.groups.ReadByID(ctx, tenantID, id)
	if err != nil {
		return err
	}
	_, err = s.products.SetOrUpdateDeposit(ctx, tenantID, group.ID, dpr.Price, dpr.Active)
	return err

}

func (s *AssortmentService) RemoveDepositFromGroup(ctx context.Context, tenantID, id string) error {
	group, err := s.groups.ReadByID(ctx, tenantID, id)
	if err != nil {
		return err
	}
	return s.products.DeleteDeposit(ctx, tenantID, group.ID)
}

// Products
func (s *AssortmentService) ReadProducts(ctx context.Context, tenantID string) ([]*ports.ProductResponse, error) {
	products, err := s.products.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	productResponse := make([]*ports.ProductResponse, 0)
	for _, product := range products {
		productResponse = append(productResponse, &ports.ProductResponse{
			ID:      product.ID,
			Name:    product.Name,
			Desc:    product.Desc,
			Price:   product.Price,
			Active:  product.Active,
			GroupId: product.ProductGroupID,
		})
	}
	return productResponse, nil
}

func (s *AssortmentService) ReadProductById(ctx context.Context, tenantID, id string) (*ports.ProductResponse, error) {
	product, err := s.products.ReadById(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	return &ports.ProductResponse{
		ID:     product.ID,
		Name:   product.Name,
		Desc:   product.Desc,
		Price:  product.Price,
		Active: product.Active,
	}, nil
}

func (s *AssortmentService) ReadProductsGroupById(ctx context.Context, tenantID, id string) ([]*ports.ProductResponse, error) {
	products, err := s.products.ReadByGroupId(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	productResponse := make([]*ports.ProductResponse, 0, len(products))
	for _, product := range products {
		productResponse = append(productResponse, &ports.ProductResponse{
			ID:      product.ID,
			Name:    product.Name,
			Desc:    product.Desc,
			Price:   product.Price,
			Active:  product.Active,
			GroupId: product.ProductGroupID,
		})
	}
	return productResponse, nil
}

func (s *AssortmentService) AddProductsToGroup(ctx context.Context, tenantID, id string, products ...ports.ProductRequest) error {
	var p []*domain.Product
	for _, product := range products {
		p = append(p, &domain.Product{
			Name:           product.Name,
			Desc:           product.Desc,
			Price:          product.Price,
			Active:         product.Active,
			ProductGroupID: id,
		})
	}

	group, err := s.groups.ReadByID(ctx, tenantID, id)
	if err != nil {
		return err
	}
	return s.groups.AppendProducts(ctx, group, p...)
}

func (s *AssortmentService) RemoveProduct(ctx context.Context, tenantID, id string) error {
	p := domain.Product{
		Base: domain.Base{ID: id},
	}
	return s.products.Delete(ctx, tenantID, p)
}

func (s *AssortmentService) UpdateProduct(ctx context.Context, tenantID string, product ports.ProductRequest) (*ports.ProductResponse, error) {
	p := domain.Product{
		Base:   domain.Base{ID: product.ID},
		Name:   product.Name,
		Desc:   product.Desc,
		Price:  product.Price,
		Active: product.Active,
	}

	updated, err := s.products.Update(ctx, tenantID, p)
	if err != nil {
		return nil, err
	}

	return &ports.ProductResponse{
		ID:     updated.ID,
		Name:   updated.Name,
		Desc:   updated.Desc,
		Price:  updated.Price,
		Active: updated.Active,
	}, nil
}

func (s *AssortmentService) ToggleProduct(ctx context.Context, tenantID, productID string) error {
	p, err := s.products.ReadById(ctx, tenantID, productID)

	if err != nil {
		return err
	}
	p.Active = !p.Active
	_, err = s.products.Update(ctx, tenantID, *p)
	return err
}

// Views
func (s *AssortmentService) SetProductViews(ctx context.Context, tenantID, id string, views ...*ports.ViewProductRequest) error {

	return fmt.Errorf("not implemented yet")
}

func (s *AssortmentService) AddProductViews(ctx context.Context, tenantID, id string, views ...*ports.ViewProductRequest) error {
	return fmt.Errorf("not implemented yet")
}

func (s *AssortmentService) RemoveProductViews(ctx context.Context, tenantID, id string, viewIds ...string) error {
	return s.products.RemoveProductViews(ctx, id, viewIds...)
}
