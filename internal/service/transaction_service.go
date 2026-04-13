package service

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/scharph/orda/internal/database"
	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"github.com/scharph/orda/internal/util"
)

type TransactionService struct {
	repo           ports.ITransactionRepository
	itemRepo       ports.ITransactionItemRepository
	productRepo    ports.IProductRepository
	accountService ports.IAccountService
}

func NewTransactionService(tr ports.ITransactionRepository, tir ports.ITransactionItemRepository, p ports.IProductRepository, as ports.IAccountService) *TransactionService {
	return &TransactionService{
		repo:           tr,
		itemRepo:       tir,
		productRepo:    p,
		accountService: as,
	}
}

var _ ports.ITransactionService = (*TransactionService)(nil)

func (s *TransactionService) Create(ctx context.Context, tenantID, userid string, t ports.TransactionRequest) (*ports.TransactionResponse, error) {
	productIds := util.MapSlice(t.Items, func(i ports.ItemRequest) string {
		return i.Id
	})
	products, err := s.productRepo.ReadByIds(ctx, tenantID, productIds...)
	if err != nil {
		return nil, err
	}

	var total int32 = 0
	var items []domain.TransactionItem
	for index, p := range products {
		total += p.Price * int32(t.Items[index].Quantity)
		items = append(items, domain.TransactionItem{
			ProductID: p.ID,
			Qty:       t.Items[index].Quantity,
			Price:     p.Price,
		})
	}

	transaction := &domain.Transaction{
		TenantID:      tenantID,
		PaymentOption: t.PaymentOption,
		UserID:        userid,
		AccountID:     sql.NullString{Valid: false},
		Total:         total,
		Items:         items,
		TotalCredit:   0,
		ViewID:        t.ViewId,
	}

	transaction, err = s.repo.Create(ctx, transaction)
	if err != nil {
		return nil, err
	}

	return &ports.TransactionResponse{
		TransactionID: transaction.ID,
		Total:         transaction.Total,
		ItemsLength:   len(transaction.Items),
	}, nil

}

func (s *TransactionService) CreateWithAccount(ctx context.Context, tenantID, userid string, req ports.TransactionRequest) (*ports.TransactionResponse, error) {
	// Products
	productIds := util.MapSlice(req.Items, func(i ports.ItemRequest) string {
		return i.Id
	})
	products, err := s.productRepo.ReadByIds(ctx, tenantID, productIds...)
	if err != nil {
		return nil, err
	}

	if len(req.Items) == 0 {
		return nil, fmt.Errorf("no items found")
	}

	if len(req.Items) != len(products) {
		return nil, fmt.Errorf("invalid product ids")
	}

	// Total Products
	var total int32 = 0
	var items []domain.TransactionItem
	for index, p := range products {
		total += p.Price * int32(req.Items[index].Quantity)
		items = append(items, domain.TransactionItem{
			ProductID: p.ID,
			Qty:       req.Items[index].Quantity,
			Price:     p.Price,
		})
	}

	acc, err := s.accountService.GetById(ctx, tenantID, req.AccountID)
	if err != nil {
		return nil, err
	}

	if acc.CreditBalance == 0 {
		return nil, fmt.Errorf("insufficient balance")
	}

	transaction, err := s.repo.Create(ctx, &domain.Transaction{
		TenantID:      tenantID,
		PaymentOption: req.PaymentOption,
		UserID:        userid,
		AccountID:     sql.NullString{String: req.AccountID, Valid: true},
		Total:         total,
		Items:         items,
		ViewID:        req.ViewId,
	})
	if err != nil {
		return nil, err
	}

	debitAmount, err := s.accountService.DebitAmount(ctx, tenantID, userid, acc.Id, ports.AccDebitRequest{
		Amount:        total,
		TransactionId: transaction.ID,
	})
	if err != nil {

		return nil, err
	}

	transaction.TotalCredit = total - debitAmount.RemainingCash

	updatedTransaction, err := s.repo.Update(ctx, tenantID, *transaction)
	if err != nil {
		return nil, err
	}

	if debitAmount.RemainingCash > 0 {
		_, err := s.repo.Create(ctx, &domain.Transaction{
			TenantID:      tenantID,
			PaymentOption: domain.PaymentOptionCash,
			UserID:        userid,
			AccountID:     sql.NullString{String: req.AccountID, Valid: true},
			Total:         debitAmount.RemainingCash,
			TotalCredit:   0,
			ViewID:        req.ViewId,
		})
		if err != nil {
			return nil, err
		}

	}
	return &ports.TransactionResponse{
		TransactionID: updatedTransaction.ID,
		Total:         updatedTransaction.Total,
		ItemsLength:   len(updatedTransaction.Items),
		CreatedAt:     updatedTransaction.CreatedAt.Local().String(),
		PaymentOption: updatedTransaction.PaymentOption,
	}, nil
}

func (s *TransactionService) Read(ctx context.Context, tenantID string) ([]*ports.TransactionResponse, error) {
	t, err := s.repo.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var res []*ports.TransactionResponse
	for _, v := range t {
		res = append(res, &ports.TransactionResponse{
			TransactionID: v.ID,
			Total:         v.Total,
			ItemsLength:   len(v.Items),
			ViewId:        v.ViewID,
		})
	}
	return res, nil

}

func (s *TransactionService) ReadByDate(ctx context.Context, tenantID, date string) ([]*ports.TransactionResponse, error) {
	t, err := s.repo.ReadByDate(ctx, tenantID, date)
	if err != nil {
		return nil, err
	}
	var res []*ports.TransactionResponse
	for _, v := range t {
		acc := &ports.TransactionResponse{
			CreatedAt:     v.CreatedAt.Format("2006-01-02 15:04:05"),
			TransactionID: v.ID,
			Total:         v.Total,
			ItemsLength:   len(v.Items),
			PaymentOption: v.PaymentOption,
			AccountId:     v.AccountID.String,
			ViewId:        v.ViewID,
		}
		if v.AccountID.Valid {
			acc.AccountName = fmt.Sprintf("%s %s", v.Account.Firstname, v.Account.Lastname)
		}
		res = append(res, acc)
	}
	return res, nil
}

func (s *TransactionService) ReadByDateRange(ctx context.Context, tenantID string, from, to time.Time) ([]*ports.TransactionResponse, error) {
	t, err := s.repo.ReadByDateRange(ctx, tenantID, from, to)
	if err != nil {
		return nil, err
	}
	var res []*ports.TransactionResponse
	for _, v := range t {
		acc := &ports.TransactionResponse{
			CreatedAt:     v.CreatedAt.Format("2006-01-02 15:04:05"),
			TransactionID: v.ID,
			Total:         v.Total,
			ItemsLength:   len(v.Items),
			PaymentOption: v.PaymentOption,
			AccountId:     v.AccountID.String,
			ViewId:        v.ViewID,
		}
		if v.AccountID.Valid {
			acc.AccountName = fmt.Sprintf("%s %s", v.Account.Firstname, v.Account.Lastname)
		}
		res = append(res, acc)
	}
	return res, nil
}

func (s *TransactionService) ReadPaymentSummary(ctx context.Context, tenantID string, from, to time.Time) (ports.TransactionPaymentSummaryResponse, error) {
	res := []struct {
		PaymentOption uint8
		Sum           int32
	}{}
	err := s.repo.RunQuery(ctx, database.Q_transaction_history_date, tenantID, from, to).Scan(&res).Error
	if err != nil {
		return nil, err
	}
	summary := make(ports.TransactionPaymentSummaryResponse)
	for _, v := range res {
		summary[v.PaymentOption] = v.Sum
	}
	return summary, err
}

func (s *TransactionService) ReadProductSummary(ctx context.Context, tenantID string, from, to time.Time) (ports.TransactionProductSummaryResponse, error) {
	res := ports.TransactionProductSummaryResponse{}
	err := s.repo.RunQuery(ctx, database.Q_transaction_products_between_datetime, tenantID, from, to).Scan(&res).Error
	return res, err
}

func (s *TransactionService) ReadViewSummary(ctx context.Context, tenantID string, from, to time.Time) (ports.TransactionViewSummaryResponse, error) {
	res := ports.TransactionViewSummaryResponse{}
	err := s.repo.RunQuery(ctx, database.Q_transaction_views_between_datetime, tenantID, from, to).Scan(&res).Error
	return res, err
}

func (s *TransactionService) ReadByID(ctx context.Context, tenantID, id string) (*ports.TransactionResponse, error) {

	t, err := s.repo.ReadByID(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	return &ports.TransactionResponse{
		TransactionID: t.ID,
		Total:         t.Total,
		ItemsLength:   len(t.Items),
	}, nil
}

func (s *TransactionService) ReadItemsByTransactionID(ctx context.Context, tenantID, transactionID string) ([]*ports.TransactionResponse, error) {
	return nil, fmt.Errorf("Not implemented")
}

func (s *TransactionService) Update(ctx context.Context, tenantID string, t ports.TransactionRequest) (*ports.TransactionResponse, error) {
	return nil, fmt.Errorf("Not implemented")
}

func (s *TransactionService) Delete(ctx context.Context, tenantID, id string) error {
	return s.repo.Delete(ctx, tenantID, domain.Transaction{Base: domain.Base{ID: id}})
}
