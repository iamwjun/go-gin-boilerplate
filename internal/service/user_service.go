package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/internal/repository"
	"go-gin-boilerplate/pkg/auth"
)

var (
	ErrInvalidLoginCode         = errors.New("invalid login code")
	ErrSMSVerifierNotConfigured = errors.New("sms verifier not configured")
	ErrUnauthorized             = errors.New("unauthorized")
)

const accessTokenTTL = 2 * time.Hour

type UserService interface {
	GetUserByID(id uint64) (*model.User, error)
	LoginByPhone(phone, code string) (*model.LoginResponse, error)
	GetUserInfo(userID uint64, tokenExp int64) (*model.UserInfo, error)
	GetPermissions(userID uint64) ([]model.UserPermission, error)
}

type userService struct {
	repo             repository.UserRepository
	systemInfoRepo   repository.SystemInfoRepository
	allowMockSMSCode bool
}

// NewUserService 注入依赖
func NewUserService(repo repository.UserRepository, systemInfoRepo repository.SystemInfoRepository, allowMockSMSCode bool) UserService {
	return &userService{
		repo:             repo,
		systemInfoRepo:   systemInfoRepo,
		allowMockSMSCode: allowMockSMSCode,
	}
}

func (s *userService) GetUserByID(id uint64) (*model.User, error) {
	// 这里可以写复杂的业务逻辑（如缓存策略、权限校验等）
	return s.repo.GetByID(id)
}

func (s *userService) LoginByPhone(phone, code string) (*model.LoginResponse, error) {
	phone = strings.TrimSpace(phone)
	code = strings.TrimSpace(code)
	if phone == "" {
		return nil, ErrInvalidLoginCode
	}
	if err := s.verifyLoginCode(code); err != nil {
		return nil, err
	}

	user, err := s.repo.GetByPhone(phone)
	if err != nil {
		return nil, err
	}

	systemInfo, err := s.systemInfoRepo.Get(context.Background())
	if err != nil {
		return nil, err
	}

	token, expiresAt, err := auth.GenerateToken(user.ID, systemInfo.TokenVersion, accessTokenTTL)
	if err != nil {
		return nil, err
	}

	return &model.LoginResponse{
		Token:     token,
		TokenType: "Bearer",
		ExpiresAt: expiresAt,
		User:      toUserInfo(user, expiresAt.Unix()),
	}, nil
}

func (s *userService) GetUserInfo(userID uint64, tokenExp int64) (*model.UserInfo, error) {
	user, err := s.repo.GetByID(userID)
	if err != nil {
		return nil, err
	}

	info := toUserInfo(user, tokenExp)
	return &info, nil
}

func (s *userService) GetPermissions(userID uint64) ([]model.UserPermission, error) {
	return s.repo.GetPermissionsByUserID(userID)
}

func (s *userService) verifyLoginCode(code string) error {
	// TODO: replace this mock branch with a real SMS provider verification.
	if s.allowMockSMSCode && code == "336699" {
		return nil
	}
	if !s.allowMockSMSCode && code == "336699" {
		return ErrSMSVerifierNotConfigured
	}
	return ErrInvalidLoginCode
}

func toUserInfo(user *model.User, tokenExp int64) model.UserInfo {
	return model.UserInfo{
		ID:          user.ID,
		Username:    user.Username,
		Phone:       user.Phone,
		Email:       user.Email,
		Nickname:    user.Nickname,
		Avatar:      user.Avatar,
		Status:      user.Status,
		LastLoginAt: user.LastLoginAt,
		CreatedAt:   user.CreatedAt,
		TokenExp:    tokenExp,
		TokenExpAt:  auth.FormatExpiresAt(tokenExp),
	}
}
