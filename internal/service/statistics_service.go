package service

import (
	"context"
	"fmt"
	"time"

	"github.com/scharph/orda/internal/ports"
)

type StatisticsService struct {
	repo ports.IStatisticsRepository
}

var _ ports.IStatisticsService = (*StatisticsService)(nil)

func NewStatisticsService(repo ports.IStatisticsRepository) *StatisticsService {
	return &StatisticsService{repo: repo}
}

func (s *StatisticsService) GetTransactionCntDates(ctx context.Context, tenantID string, year int) (ports.TransactionCntDates, error) {
	return s.repo.GetTransactionCntDates(ctx, tenantID, year)
}

func (s *StatisticsService) GetTransactionDates(ctx context.Context, tenantID string, startDate, endDate *time.Time) ([]*time.Time, error) {
	return s.repo.GetTransactionDates(ctx, tenantID, startDate, endDate)
}

func (s *StatisticsService) GetProductsForDateRange(ctx context.Context, tenantID string, startDate, endDate time.Time) (ports.ProductsForDateRange, error) {
	return s.repo.GetProductsForDateRange(ctx, tenantID, startDate, endDate)
}

func (s *StatisticsService) GetProductsQtyDatasets(ctx context.Context, tenantID string, startDate, endDate time.Time, productIds ...string) (*ports.ProductQuantitiesDatasets, error) {

	fmt.Println(productIds)
	exists, err := s.repo.ProductsExists(ctx, tenantID, productIds)
	if err != nil || !exists {
		if err != nil {
			return nil, fmt.Errorf("failed to check product existence: %w", err)
		}
		return nil, fmt.Errorf("not all products found")
	}

	dates, err := s.repo.GetTransactionDates(ctx, tenantID, &startDate, &endDate)
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction dates: %w", err)
	}

	var datasets []*ports.ProductQuantitiesDataset
	for _, p := range productIds {
		dataset, err := s.repo.GetProductQtyForDateRange(ctx, tenantID, startDate, endDate, p)
		if err != nil {
			return nil, fmt.Errorf("failed to get dataset for product %s: %w", p, err)
		}
		datasets = append(datasets, &ports.ProductQuantitiesDataset{
			ProductId: p,
			Dataset:   dataset,
		})
	}

	return &ports.ProductQuantitiesDatasets{
		Dates:    dates,
		Datasets: datasets,
	}, nil
}

func (s *StatisticsService) GetPaymentOptionsForDateRange(ctx context.Context, tenantID string, startDate, endDate time.Time) (map[int]*ports.PaymentOptionForDateRange, error) {
	x, err := s.repo.GetPaymentOptionsForDateRange(ctx, tenantID, startDate, endDate)
	if err != nil {
		return nil, err
	}

	result := make(map[int]*ports.PaymentOptionForDateRange)
	for _, s := range x {
		result[int(s.PaymentOption)] = s
	}

	return result, nil
}
