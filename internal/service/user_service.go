package service

import (
	"context"
	"errors"
	"fmt"

	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
	"github.com/scharph/orda/internal/repository"
	"github.com/scharph/orda/internal/util"
)

type UserService struct {
	repo     ports.IUserRepository
	roleRepo ports.IRoleRepository
}

var _ ports.IUserService = (*UserService)(nil)

func NewUserService(repo ports.IUserRepository, roles ports.IRoleRepository) *UserService {
	return &UserService{repo, roles}
}

func (s *UserService) GetAllUsers(ctx context.Context, tenantID string) ([]ports.UserResponse, error) {
	res, err := s.repo.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var users []ports.UserResponse
	for _, user := range res {
		users = append(users, ports.UserResponse{
			Username: user.Username,
			Role:     user.Role.Name,
			RoleId:   user.Role.ID,
			Id:       user.ID,
		})
	}
	return users, nil
}

func (s *UserService) Create(ctx context.Context, tenantID string, req ports.UserRequest) (*ports.UserResponse, error) {
	if req.Username == "admin" {
		return nil, fmt.Errorf("user admin can not be created")
	} else if req.Username == "" || req.Password == "" || req.RoleId == "" {
		return nil, fmt.Errorf("invalid input")
	}

	role, err := s.roleRepo.ReadById(ctx, tenantID, req.RoleId)
	if err != nil {
		return nil, err
	}

	pw, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.Create(ctx, &domain.User{TenantID: tenantID, Username: req.Username, Password: pw, RoleId: role.ID})
	if err != nil {
		return nil, err
	}
	return &ports.UserResponse{
		Username: user.Username,
		Role:     role.Name,
		RoleId:   role.ID,
		Id:       user.ID,
	}, nil
}

func (s *UserService) GetUserById(ctx context.Context, tenantID, id string) (*ports.UserResponse, error) {
	user, err := s.repo.ReadById(ctx, tenantID, id)
	if err != nil {
		return nil, errors.Join(repository.ErrUserNotFound, err)
	}
	return &ports.UserResponse{
		Username: user.Username,
		Role:     user.Role.Name,
		RoleId:   user.Role.ID,
		Id:       user.ID,
	}, nil
}

func (s *UserService) GetUserByUsername(ctx context.Context, tenantID, username string) (*ports.UserResponse, error) {
	user, err := s.repo.ReadByUsername(ctx, tenantID, username)
	if err != nil {
		return nil, err
	}
	return &ports.UserResponse{
		Id:       user.ID,
		Username: user.Username,
		Password: user.Password,
		Role:     user.Role.Name,
		RoleId:   user.Role.ID,
	}, nil
}

func (s *UserService) GetTenantUsers(ctx context.Context, tenantID string) ([]ports.UserResponse, error) {
	res, err := s.repo.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var users []ports.UserResponse
	for _, user := range res {
		users = append(users, ports.UserResponse{
			Username: user.Username,
			Role:     user.Role.Name,
			RoleId:   user.Role.ID,
			Id:       user.ID,
		})
	}
	return users, nil
}

func (s *UserService) Update(ctx context.Context, tenantID string, req ports.UserRequest) (*ports.UserResponse, error) {
	current, _ := s.GetUserById(ctx, tenantID, req.Id)
	// Prevent username "admin" to be updated
	if current.Username == "admin" && req.Username != "admin" {
		return nil, fmt.Errorf("admin can not be updated")
	}

	role, err := s.roleRepo.ReadById(ctx, tenantID, req.RoleId)
	if err != nil {
		return nil, err
	}

	pw, err := util.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	user, err := s.repo.Update(ctx, tenantID, req.Id, &domain.User{Username: req.Username, Password: pw, RoleId: role.ID})
	if err != nil {
		return nil, err
	}
	return &ports.UserResponse{
		Username: user.Username,
		Role:     user.Role.Name,
		RoleId:   user.Role.ID,
		Id:       user.ID,
	}, nil

}

func (s *UserService) Delete(ctx context.Context, tenantID, id string) error {
	u, _ := s.GetUserById(ctx, tenantID, id)
	if u.Username == "admin" {
		return fmt.Errorf("admin can not be deleted")
	}
	_, err := s.repo.Delete(ctx, tenantID, id)
	return err
}

func (s *UserService) ValidatePIN(ctx context.Context, tenantID, userID, pin string) (*ports.UserResponse, error) {
	user, err := s.repo.ReadById(ctx, tenantID, userID)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if user.PIN == "" {
		return nil, fmt.Errorf("PIN not set for this user")
	}

	if !util.VerifyPassword(pin, user.PIN) {
		return nil, fmt.Errorf("invalid credentials")
	}

	return &ports.UserResponse{
		Id:       user.ID,
		Username: user.Username,
		Role:     user.Role.Name,
		RoleId:   user.Role.ID,
	}, nil
}

func (s *UserService) ValidatePassword(ctx context.Context, tenantID, username, password string) (*ports.UserResponse, error) {
	user, err := s.repo.ReadByUsername(ctx, tenantID, username)
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !util.VerifyPassword(password, user.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}

	return &ports.UserResponse{
		Id:       user.ID,
		Username: user.Username,
		Role:     user.Role.Name,
		RoleId:   user.Role.ID,
	}, nil
}
