package account

import (
	"context"

	"github.com/scharph/orda/internal/database"
	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"gorm.io/gorm"
)

type AccountHistoryRepository struct {
	db *gorm.DB
}

var _ ports.IAccountHistoryRepository = (*AccountHistoryRepository)(nil)

func NewAccountHistoryRepo(db *gorm.DB) *AccountHistoryRepository {
	return &AccountHistoryRepository{db}
}

func (r *AccountHistoryRepository) Create(ctx context.Context, logs ...domain.AccountHistory) ([]domain.AccountHistory, error) {
	if err := r.db.WithContext(ctx).Create(&logs).Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *AccountHistoryRepository) ReadByAccountId(ctx context.Context, tenantID, accountID string) ([]*domain.AccountHistory, error) {
	var logs []*domain.AccountHistory
	if err := r.db.WithContext(ctx).
		Scopes(database.TenantScope(tenantID)).
		Model(domain.AccountHistory{}).
		Preload("Account").
		Find(&logs, "account_id = ?", accountID).
		Error; err != nil {
		return nil, err
	}
	return logs, nil
}

func (r *AccountHistoryRepository) ReadByAccountGroupId(ctx context.Context, tenantID, accountGroupID string) ([]*domain.AccountHistory, error) {
	var logs []*domain.AccountHistory
	if err := r.db.WithContext(ctx).
		Scopes(database.TenantScope(tenantID)).
		Model(domain.AccountHistory{}).
		Preload("AccountGroup").
		Find(&logs, "account_group_id = ?", accountGroupID).
		Error; err != nil {
		return nil, err
	}
	return logs, nil
}
