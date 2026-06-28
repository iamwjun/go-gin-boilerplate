package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/pkg/auth"
)

type fakeUserRepository struct {
	userByID    *model.User
	userByPhone *model.User
	permissions []model.UserPermission
	errByID     error
	errByPhone  error
	errPerms    error
	gotPhone    string
	gotUserID   uint64
}

type fakeServiceSystemInfoRepository struct {
	info *model.SystemInfo
	err  error
}

func (r *fakeServiceSystemInfoRepository) Get(context.Context) (*model.SystemInfo, error) {
	if r.err != nil {
		return nil, r.err
	}
	return r.info, nil
}

func (r *fakeServiceSystemInfoRepository) Update(
	context.Context,
	model.SystemInfoUpdate,
) (*model.SystemInfo, error) {
	return nil, errors.New("not implemented")
}

func (r *fakeUserRepository) GetByID(id uint64) (*model.User, error) {
	r.gotUserID = id
	if r.errByID != nil {
		return nil, r.errByID
	}
	return r.userByID, nil
}

func (r *fakeUserRepository) GetByPhone(phone string) (*model.User, error) {
	r.gotPhone = phone
	if r.errByPhone != nil {
		return nil, r.errByPhone
	}
	return r.userByPhone, nil
}

func (r *fakeUserRepository) GetPermissionsByUserID(userID uint64) ([]model.UserPermission, error) {
	r.gotUserID = userID
	if r.errPerms != nil {
		return nil, r.errPerms
	}
	return r.permissions, nil
}

func (r *fakeUserRepository) HasAPIPermission(context.Context, uint64, string, string) (bool, error) {
	return false, errors.New("not implemented")
}

func (r *fakeUserRepository) ListUserAPIPermissions(context.Context) ([]model.UserAPIPermission, error) {
	return nil, errors.New("not implemented")
}

func TestUserServiceLoginByPhoneGeneratesToken(t *testing.T) {
	auth.SetSecret("0123456789abcdef0123456789abcdef")
	t.Cleanup(func() { auth.SetSecret("") })

	repo := &fakeUserRepository{
		userByPhone: &model.User{
			ID:        12,
			Username:  "alice",
			Phone:     "13800138000",
			Status:    1,
			CreatedAt: time.Unix(100, 0),
		},
	}
	systemInfoRepo := &fakeServiceSystemInfoRepository{
		info: &model.SystemInfo{ID: 1, TokenVersion: 3},
	}
	svc := NewUserService(repo, systemInfoRepo, true)

	result, err := svc.LoginByPhone(" 13800138000 ", " 336699 ")
	if err != nil {
		t.Fatalf("LoginByPhone() error = %v", err)
	}
	if repo.gotPhone != "13800138000" {
		t.Fatalf("repo phone = %q, want trimmed phone", repo.gotPhone)
	}
	if result.Token == "" || result.TokenType != "Bearer" {
		t.Fatalf("token result = %+v, want bearer token", result)
	}
	if result.User.ID != 12 || result.User.Username != "alice" || result.User.TokenExp == 0 {
		t.Fatalf("user info = %+v, want mapped user with token exp", result.User)
	}

	claims, err := auth.ParseToken(result.Token)
	if err != nil {
		t.Fatalf("ParseToken() error = %v", err)
	}
	if claims.UserID != 12 || claims.TokenVersion != 3 {
		t.Fatalf("claims = %+v, want user 12 version 3", claims)
	}
}

func TestUserServiceLoginByPhoneValidatesCode(t *testing.T) {
	tests := []struct {
		name          string
		allowMockCode bool
		phone         string
		code          string
		wantErr       error
	}{
		{name: "empty phone", allowMockCode: true, phone: " ", code: "336699", wantErr: ErrInvalidLoginCode},
		{name: "wrong code", allowMockCode: true, phone: "13800138000", code: "000000", wantErr: ErrInvalidLoginCode},
		{name: "mock code disabled", allowMockCode: false, phone: "13800138000", code: "336699", wantErr: ErrSMSVerifierNotConfigured},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeUserRepository{}
			svc := NewUserService(repo, &fakeServiceSystemInfoRepository{}, tt.allowMockCode)

			_, err := svc.LoginByPhone(tt.phone, tt.code)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("LoginByPhone() error = %v, want %v", err, tt.wantErr)
			}
			if repo.gotPhone != "" {
				t.Fatalf("repo should not be called before validation, got phone %q", repo.gotPhone)
			}
		})
	}
}

func TestUserServiceGetUserInfoMapsTokenExpiration(t *testing.T) {
	repo := &fakeUserRepository{
		userByID: &model.User{
			ID:        7,
			Username:  "bob",
			Phone:     "13900139000",
			Email:     "bob@example.com",
			Nickname:  "Bobby",
			Avatar:    "avatar.png",
			Status:    1,
			CreatedAt: time.Unix(100, 0),
		},
	}
	svc := NewUserService(repo, &fakeServiceSystemInfoRepository{}, true)

	info, err := svc.GetUserInfo(7, 200)
	if err != nil {
		t.Fatalf("GetUserInfo() error = %v", err)
	}
	if repo.gotUserID != 7 {
		t.Fatalf("repo user id = %d, want 7", repo.gotUserID)
	}
	if info.ID != 7 || info.Username != "bob" || info.TokenExp != 200 || info.TokenExpAt == "" {
		t.Fatalf("info = %+v, want mapped user and token expiration", info)
	}
}

func TestUserServiceGetPermissionsDelegatesToRepository(t *testing.T) {
	repo := &fakeUserRepository{
		permissions: []model.UserPermission{{ID: 1, Code: "user:view"}},
	}
	svc := NewUserService(repo, &fakeServiceSystemInfoRepository{}, true)

	permissions, err := svc.GetPermissions(9)
	if err != nil {
		t.Fatalf("GetPermissions() error = %v", err)
	}
	if repo.gotUserID != 9 {
		t.Fatalf("repo user id = %d, want 9", repo.gotUserID)
	}
	if len(permissions) != 1 || permissions[0].Code != "user:view" {
		t.Fatalf("permissions = %+v, want repository permissions", permissions)
	}
}
