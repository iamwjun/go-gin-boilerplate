package service

import (
	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/internal/repository"
)

type UserService interface {
	GetUserByID(id uint64) (*model.User, error)
}

type userService struct {
	repo repository.UserRepository
}

// NewUserService 注入依赖
func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo: repo}
}

func (s *userService) GetUserByID(id uint64) (*model.User, error) {
	// 这里可以写复杂的业务逻辑（如缓存策略、权限校验等）
	return s.repo.GetByID(id)
}
