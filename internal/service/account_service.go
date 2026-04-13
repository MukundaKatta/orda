package service

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"time"

	"github.com/scharph/orda/internal/config"
	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"github.com/scharph/orda/internal/util"
)

type AccountService struct {
	repo                  ports.IAccountRepository
	groupRepo             ports.IAccountGroupRepository
	accountHistoryService ports.IAccountHistoryService
}

var _ ports.IAccountService = (*AccountService)(nil)

func NewAccountService(repo ports.IAccountRepository, groupRepo ports.IAccountGroupRepository, accountHistoryRepo ports.IAccountHistoryRepository) *AccountService {
	return &AccountService{repo, groupRepo, NewAccountHistoryService(accountHistoryRepo)}
}

// Groups
func (s *AccountService) CreateGroup(ctx context.Context, tenantID string, req ports.AccountGroupRequest) (*ports.AccountGroupResponse, error) {
	group, err := s.groupRepo.Create(ctx, domain.AccountGroup{Name: req.Name})
	if err != nil {
		return nil, err
	}
	return &ports.AccountGroupResponse{Id: group.ID, Name: group.Name}, nil
}

func (s *AccountService) GetAllGroups(ctx context.Context, tenantID string) ([]ports.AccountGroupResponse, error) {
	groups, err := s.groupRepo.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var res []ports.AccountGroupResponse
	for _, group := range groups {
		res = append(res, ports.AccountGroupResponse{Id: group.ID, Name: group.Name})
	}
	return res, nil
}

func (s *AccountService) GetGroupAccounts(ctx context.Context, tenantID, id string) ([]ports.AccountResponse, error) {
	group, err := s.groupRepo.ReadById(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	accounts, err := s.groupRepo.GetAccountsByGroupId(ctx, tenantID, group.ID)
	if err != nil {
		return nil, err
	}
	var res []ports.AccountResponse
	for _, a := range accounts {
		res = append(res, ports.AccountResponse{
			Id:            a.ID,
			Firstname:     a.Firstname,
			Lastname:      a.Lastname,
			MainBalance:   a.MainBalance,
			CreditBalance: a.CreditBalance,
			Group:         group.Name,
			GroupId:       a.AccountGroupID,
		})
	}
	return res, nil
}

func (s *AccountService) DepositAmountGroup(ctx context.Context, tenantID, userid, groupId string, req ports.AccDepositGroupRequest) (*ports.AccountGroupResponse, error) {

	group, err := s.groupRepo.ReadById(ctx, tenantID, groupId)
	if err != nil {
		return nil, err
	}

	accounts, err := s.groupRepo.GetAccountsByGroupId(ctx, tenantID, group.ID)

	for i := range accounts {
		accounts[i].LastBalance = accounts[i].MainBalance + accounts[i].CreditBalance
		accounts[i].CreditBalance += req.Amount
		accounts[i].LastDeposit = req.Amount
		accounts[i].LastDepositTime = sql.NullTime{Time: time.Now(), Valid: true}
	}

	accs, err := s.repo.UpdateMany(ctx, tenantID, accounts)
	if err != nil {
		return nil, err
	}

	// Log deposit action
	if err := s.accountHistoryService.Log(ctx, tenantID, userid, ports.LogRequest{
		Amount:         req.Amount,
		AccountGroupId: &groupId,
		DepositType:    domain.DepositTypeFree,
		HistoryAction:  domain.HistoryDepositAction,
		Reason:         req.Reason,
	}); err != nil {
		return nil, err
	}

	var res []ports.AccountResponse
	for _, account := range accs {
		res = append(res, *util.ToAccountResponse(&account))
	}
	return &ports.AccountGroupResponse{Id: group.ID, Name: group.Name, Accounts: res}, nil
}

func (s *AccountService) DeleteGroup(ctx context.Context, tenantID, id string) (bool, error) {
	return s.groupRepo.Delete(ctx, tenantID, id)
}

func (s *AccountService) GetAccountGroupHistory(ctx context.Context, tenantID, groupid string) ([]*ports.AccountHistoryResponse, error) {
	return s.accountHistoryService.GetByAccountGroupId(ctx, tenantID, ports.HistoryTypeGroup, groupid)
}

// Accounts
func (s *AccountService) Create(ctx context.Context, tenantID, creator_id string, req ...ports.AccountRequest) ([]*ports.AccountGroupResponse, error) {
	c := config.GetConfig().Account
	groups, err := s.groupRepo.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	var groupIds []string
	for _, group := range groups {
		groupIds = append(groupIds, group.ID)
	}

	accounts := make([]domain.Account, 0)

	for _, r := range req {
		if slices.Contains(groupIds, r.GroupId) {
			accounts = append(accounts, domain.Account{
				Firstname:      r.Firstname,
				Lastname:       r.Lastname,
				AccountGroupID: r.GroupId,
				CreditBalance:  c.InitialBalance,
				MainBalance:    0,
				LastBalance:    0,
			})
		}
	}

	accs, err := s.repo.Create(ctx, accounts...)
	if err != nil {
		return nil, err
	}

	logs := make([]ports.LogRequest, 0)
	for _, acc := range accs {
		logs = append(logs, ports.LogRequest{
			Amount:        acc.CreditBalance,
			DepositType:   domain.DepositTypeFree,
			HistoryAction: domain.HistoryDepositAction,
			AccountId:     &acc.ID,
		})
	}
	if err := s.accountHistoryService.Log(ctx, tenantID, creator_id, logs...); err != nil {
		return nil, err
	}
	return nil, nil
}

func (s *AccountService) GetAll(ctx context.Context, tenantID string) ([]ports.AccountResponse, error) {
	groups, _ := s.groupRepo.Read(ctx, tenantID)
	accounts, err := s.repo.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}

	groupNames := make(map[string]string, len(groups))
	for _, g := range groups {
		groupNames[g.ID] = g.Name
	}

	var res []ports.AccountResponse
	for _, a := range accounts {
		res = append(res, ports.AccountResponse{
			Id:              a.ID,
			Firstname:       a.Firstname,
			Lastname:        a.Lastname,
			MainBalance:     a.MainBalance,
			CreditBalance:   a.CreditBalance,
			Group:           groupNames[a.AccountGroupID],
			GroupId:         a.AccountGroupID,
			LastDeposit:     a.LastDeposit,
			LastDepostType:  a.LastDepositType,
			LastDepositTime: a.LastDepositTime.Time,
			LastBalance:     a.LastBalance,
		})
	}
	return res, nil
}

func (s *AccountService) GetById(ctx context.Context, tenantID, id string) (*ports.AccountResponse, error) {
	acc, err := s.repo.ReadById(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}
	group, err := s.groupRepo.ReadById(ctx, tenantID, acc.AccountGroupID)
	if err != nil {
		return nil, err
	}
	return &ports.AccountResponse{
		Id:            acc.ID,
		Firstname:     acc.Firstname,
		Lastname:      acc.Lastname,
		MainBalance:   acc.MainBalance,
		CreditBalance: acc.CreditBalance,
		Group:         group.Name,
		GroupId:       acc.AccountGroupID,
	}, nil
}

func (s *AccountService) Update(ctx context.Context, tenantID string, req ports.AccountRequest) (*ports.AccountResponse, error) {
	acc, err := s.repo.ReadById(ctx, tenantID, req.Id)
	if err != nil {
		return nil, err
	}
	acc.Firstname = req.Firstname
	acc.Lastname = req.Lastname
	acc.AccountGroupID = req.GroupId

	updatedAcc, err := s.repo.Update(ctx, tenantID, *acc)
	if err != nil {
		return nil, err
	}
	return util.ToAccountResponse(updatedAcc), err
}

func (s *AccountService) DepositAmount(ctx context.Context, tenantID, userid string, req ports.AccDepositRequest, accountId string) (*ports.AccountResponse, error) {
	account, err := s.repo.ReadById(ctx, tenantID, accountId)
	if err != nil {
		return nil, err
	}

	account.LastBalance = account.MainBalance + account.CreditBalance
	if req.DepositType == domain.DepositTypeCash {
		account.MainBalance += req.Amount
	} else if req.DepositType == domain.DepositTypeFree {
		account.CreditBalance += req.Amount
	} else {
		return nil, fmt.Errorf("invalid deposit type")
	}

	account.LastDeposit = req.Amount
	account.LastDepositType = req.DepositType
	account.LastDepositTime = sql.NullTime{Time: time.Now(), Valid: true}

	updatedAcc, err := s.repo.Update(ctx, tenantID, *account)
	if err != nil {
		return nil, err
	}

	// Log deposit action
	if err := s.accountHistoryService.Log(ctx, tenantID, userid, ports.LogRequest{
		Amount:        req.Amount,
		AccountId:     &updatedAcc.ID,
		DepositType:   req.DepositType,
		HistoryAction: req.HistoryAction,
		Reason:        req.Reason,
	}); err != nil {
		return nil, err
	}
	return util.ToAccountResponse(updatedAcc), err
}

func (s *AccountService) DepositMany(ctx context.Context, tenantID, userid string, req ports.AccDepositManyRequest) error {
	for _, accountId := range req.AccountIds {
		_, err := s.DepositAmount(ctx, tenantID, userid, ports.AccDepositRequest{
			Amount:        req.Amount,
			DepositType:   req.DepositType,
			HistoryAction: req.HistoryAction,
			Reason:        req.Reason,
		}, accountId)
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *AccountService) DebitAmount(ctx context.Context, tenantID, userid, accountId string, req ports.AccDebitRequest) (*ports.AccDebitResponse, error) {
	account, err := s.repo.ReadById(ctx, tenantID, accountId)
	if err != nil {
		return nil, err
	}

	account.LastBalance = account.CreditBalance

	diff := account.CreditBalance - req.Amount
	if diff < 0 {
		// Log debit action
		if err := s.accountHistoryService.Log(ctx, tenantID, userid, ports.LogRequest{
			Amount:        account.CreditBalance,
			AccountId:     &accountId,
			DepositType:   domain.DepositTypeFree,
			HistoryAction: domain.HistoryDebitAction,
			TransactionId: &req.TransactionId,
		}); err != nil {
			return nil, err
		}

		account.CreditBalance = 0
		account, err := s.repo.Update(ctx, tenantID, *account)
		if err != nil {
			return nil, err
		}

		return &ports.AccDebitResponse{
			RemainingCash: diff * -1,
			NewBalance:    account.CreditBalance,
		}, err
	} else {
		if err := s.accountHistoryService.Log(ctx, tenantID, userid, ports.LogRequest{
			Amount:        req.Amount,
			AccountId:     &accountId,
			DepositType:   domain.DepositTypeFree,
			HistoryAction: domain.HistoryDebitAction,
			TransactionId: &req.TransactionId,
		}); err != nil {
			return nil, err
		}

		account.CreditBalance -= req.Amount

		updatedAcc, err := s.repo.Update(ctx, tenantID, *account)
		if err != nil {
			return nil, err
		}

		return &ports.AccDebitResponse{
			RemainingCash: 0,
			NewBalance:    updatedAcc.CreditBalance,
		}, err
	}

}

func (s *AccountService) CorrectionAmount(ctx context.Context, tenantID, userid, accountId string, req ports.AccCorrectionRequest) (*ports.AccountResponse, error) {
	account, err := s.repo.ReadById(ctx, tenantID, accountId)
	if err != nil {
		return nil, err
	}

	account.CreditBalance = req.NewBalance
	account, err = s.repo.Update(ctx, tenantID, *account)
	if err != nil {
		return nil, err
	}

	if err := s.accountHistoryService.Log(ctx, tenantID, userid, ports.LogRequest{
		AccountId:     &accountId,
		Amount:        req.NewBalance,
		HistoryAction: domain.HistoryCorrectionAction,
		Reason:        req.Reason,
	}); err != nil {
		return nil, err
	}

	return util.ToAccountResponse(account), err
}

func (s *AccountService) GetAccountHistory(ctx context.Context, tenantID, accountid string) ([]*ports.AccountHistoryResponse, error) {
	return s.accountHistoryService.GetByAccountId(ctx, tenantID, ports.HistoryTypeAccount, accountid)
}

func (s *AccountService) Delete(ctx context.Context, tenantID, id string) (bool, error) {
	return s.repo.Delete(ctx, tenantID, id)
}
