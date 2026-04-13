package account

import (
	"context"

	"github.com/scharph/orda/internal/database"
	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"gorm.io/gorm"
)

type AccountGroupRepository struct {
	db *gorm.DB
}

var _ ports.IAccountGroupRepository = (*AccountGroupRepository)(nil)

func NewAccountGroupRepo(db *gorm.DB) *AccountGroupRepository {
	return &AccountGroupRepository{db}
}

func (r *AccountGroupRepository) Create(ctx context.Context, req domain.AccountGroup) (*domain.AccountGroup, error) {
	if err := r.db.WithContext(ctx).Create(&req).Error; err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *AccountGroupRepository) Read(ctx context.Context, tenantID string) ([]domain.AccountGroup, error) {
	var accountGroups []domain.AccountGroup
	if err := r.db.WithContext(ctx).Scopes(database.TenantScope(tenantID)).Find(&accountGroups).Error; err != nil {
		return nil, err
	}
	return accountGroups, nil
}

func (r *AccountGroupRepository) ReadById(ctx context.Context, tenantID, id string) (*domain.AccountGroup, error) {
	var accountGroup domain.AccountGroup
	if err := r.db.WithContext(ctx).Scopes(database.TenantScope(tenantID)).First(&accountGroup, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &accountGroup, nil
}

func (r *AccountGroupRepository) ReadByName(ctx context.Context, tenantID, name string) (*domain.AccountGroup, error) {
	var accountGroup domain.AccountGroup
	if err := r.db.WithContext(ctx).Scopes(database.TenantScope(tenantID)).Where("name = ?", name).First(&accountGroup).Error; err != nil {
		return nil, err
	}
	return &accountGroup, nil
}

func (r *AccountGroupRepository) Update(ctx context.Context, tenantID string, accountGroup domain.AccountGroup) (*domain.AccountGroup, error) {
	if err := r.db.WithContext(ctx).Scopes(database.TenantScope(tenantID)).Model(&accountGroup).Updates(accountGroup).Error; err != nil {
		return nil, err
	}
	return &accountGroup, nil
}

func (r *AccountGroupRepository) Delete(ctx context.Context, tenantID, id string) (bool, error) {
	if err := r.db.WithContext(ctx).Scopes(database.TenantScope(tenantID)).Delete(&domain.AccountGroup{}, "id = ?", id).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r *AccountGroupRepository) GetAccountsByGroupId(ctx context.Context, tenantID, id string) ([]domain.Account, error) {
	var accountGroup domain.AccountGroup
	if err := r.db.WithContext(ctx).Scopes(database.TenantScope(tenantID)).Where("id = ?", id).Preload("Accounts").First(&accountGroup).Error; err != nil {
		return nil, err
	}
	return accountGroup.Accounts, nil
}
