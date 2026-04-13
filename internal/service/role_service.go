package service

import (
	"context"
	"errors"

	"github.com/scharph/orda/internal/domain"
	"github.com/scharph/orda/internal/ports"
)

type RoleService struct {
	repo ports.IRoleRepository
}

var _ ports.IRoleService = (*RoleService)(nil)

func NewRoleService(roleRepo ports.IRoleRepository) *RoleService {
	return &RoleService{roleRepo}
}

func (s *RoleService) Create(ctx context.Context, tenantID string, role ports.RoleRequest) (*ports.RoleResponse, error) {
	if role.Name == "" {
		return nil, errors.New("role name cannot be empty")
	} else if len(role.Name) < 3 {
		return nil, errors.New("role name must be at least 3 characters")
	} else if role.Name == "admin" {
		return nil, errors.New("role name cannot be admin")
	}

	res, err := s.repo.Create(ctx, &domain.Role{TenantID: tenantID, Name: role.Name})
	if err != nil {
		return nil, err
	}
	return &ports.RoleResponse{Id: res.ID, Name: res.Name}, nil
}

func (s *RoleService) Update(ctx context.Context, tenantID, id string, role ports.RoleRequest) (*ports.RoleResponse, error) {
	res, err := s.repo.Update(ctx, tenantID, id, &domain.Role{Name: role.Name})
	if err != nil {
		return nil, err
	}
	return &ports.RoleResponse{Id: res.ID, Name: res.Name}, nil
}

func (s *RoleService) Delete(ctx context.Context, tenantID, id string) (bool, error) {
	res, err := s.repo.ReadById(ctx, tenantID, id)
	if err != nil {
		return false, err
	}
	if res.Name == "admin" {
		return false, errors.New("role admin cannot be deleted")
	}
	return s.repo.Delete(ctx, tenantID, id)
}

func (s *RoleService) GetById(ctx context.Context, tenantID, id string) (*ports.RoleResponse, error) {
	res, err := s.repo.ReadById(ctx, tenantID, id)
	if err != nil {
		return nil, err
	}

	var users []ports.UserResponse
	for _, u := range res.Users {
		users = append(users, ports.UserResponse{Id: u.ID, Username: u.Username})
	}

	return &ports.RoleResponse{Id: res.ID, Name: res.Name, Users: users}, nil
}

func (s *RoleService) GetByName(ctx context.Context, tenantID, name string) (*ports.RoleResponse, error) {
	res, err := s.repo.ReadByName(ctx, tenantID, name)
	if err != nil {
		return nil, err
	}
	return &ports.RoleResponse{Id: res.ID, Name: res.Name}, nil
}

func (s *RoleService) GetAll(ctx context.Context, tenantID string) ([]ports.RoleResponse, error) {
	res, err := s.repo.Read(ctx, tenantID)
	if err != nil {
		return nil, err
	}
	var roles []ports.RoleResponse
	if len(res) == 0 {
		return []ports.RoleResponse{}, nil
	}
	for _, r := range res {
		roles = append(roles, ports.RoleResponse{Id: r.ID, Name: r.Name})
	}
	return roles, nil
}
