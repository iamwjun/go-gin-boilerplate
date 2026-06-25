package service

import (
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
	GetUserInfoByToken(token string) (*model.UserInfo, error)
	GetPermissionsByToken(token string) ([]model.UserPermission, error)
}

type userService struct {
	repo             repository.UserRepository
	allowMockSMSCode bool
}

// NewUserService 注入依赖
func NewUserService(repo repository.UserRepository, allowMockSMSCode bool) UserService {
	return &userService{repo: repo, allowMockSMSCode: allowMockSMSCode}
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

	token, expiresAt, err := auth.GenerateToken(user.ID, user.TokenVersion, accessTokenTTL)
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

func (s *userService) GetUserInfoByToken(token string) (*model.UserInfo, error) {
	user, claims, err := s.authenticateToken(token)
	if err != nil {
		return nil, err
	}

	info := toUserInfo(user, claims.Exp)
	return &info, nil
}

func (s *userService) GetPermissionsByToken(token string) ([]model.UserPermission, error) {
	_, claims, err := s.authenticateToken(token)
	if err != nil {
		return nil, err
	}

	return s.repo.GetPermissionsByUserID(claims.UserID)
}

func (s *userService) authenticateToken(token string) (*model.User, *auth.Claims, error) {
	claims, err := auth.ParseToken(token)
	if err != nil {
		return nil, nil, ErrUnauthorized
	}

	user, err := s.repo.GetByID(claims.UserID)
	if err != nil {
		return nil, nil, err
	}
	if !isActiveTokenUser(user, claims) {
		return nil, nil, ErrUnauthorized
	}

	return user, claims, nil
}

func isActiveTokenUser(user *model.User, claims *auth.Claims) bool {
	return user.Status == 1 && user.TokenVersion == claims.TokenVersion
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
