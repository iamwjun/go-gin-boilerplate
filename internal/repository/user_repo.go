package repository

import (
	"context"
	"errors"
	"strings"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/pkg/database"

	"gorm.io/gorm"
)

var ErrDatabaseNotInitialized = errors.New("database not initialized")

type userRepo struct {
	db *gorm.DB
}

type UserRepository interface {
	GetByID(id uint64) (*model.User, error)
	GetByPhone(phone string) (*model.User, error)
	GetPermissionsByUserID(userID uint64) ([]model.UserPermission, error)
	HasAPIPermission(ctx context.Context, userID uint64, method, path string) (bool, error)
	ListUserAPIPermissions(ctx context.Context) ([]model.UserAPIPermission, error)
}

func NewUserRepository() UserRepository {
	return &userRepo{db: database.DB}
}

func (r *userRepo) GetByID(id uint64) (*model.User, error) {
	if r.db == nil {
		return nil, ErrDatabaseNotInitialized
	}

	var user model.User
	err := r.db.First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) GetByPhone(phone string) (*model.User, error) {
	if r.db == nil {
		return nil, ErrDatabaseNotInitialized
	}

	var user model.User
	err := r.db.Model(&model.User{}).
		Joins("JOIN sys_user_auth auth ON auth.user_id = sys_user.id AND auth.identity_type = ? AND auth.identifier = ? AND auth.status = ?", "phone", phone, 1).
		Where("sys_user.phone = ? AND sys_user.status = ?", phone, 1).
		First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *userRepo) GetPermissionsByUserID(userID uint64) ([]model.UserPermission, error) {
	if r.db == nil {
		return nil, ErrDatabaseNotInitialized
	}

	var permissions []model.UserPermission
	err := r.db.Table("sys_permission AS p").
		Select("DISTINCT p.id, p.name, p.code, p.type, p.path, p.component, p.http_method, p.icon, p.sort").
		Joins("JOIN sys_role_permission rp ON rp.permission_id = p.id").
		Joins("JOIN sys_role r ON r.id = rp.role_id AND r.status = ?", 1).
		Joins("JOIN sys_user_role ur ON ur.role_id = r.id").
		Where("ur.user_id = ? AND p.status = ?", userID, 1).
		Order("p.sort ASC, p.id ASC").
		Scan(&permissions).Error
	if err != nil {
		return nil, err
	}
	return permissions, nil
}

func (r *userRepo) HasAPIPermission(ctx context.Context, userID uint64, method, path string) (bool, error) {
	if r.db == nil {
		return false, ErrDatabaseNotInitialized
	}

	var permission struct {
		ID uint64
	}
	result := r.db.WithContext(ctx).
		Table("sys_permission AS p").
		Select("p.id").
		Joins("JOIN sys_role_permission rp ON rp.permission_id = p.id").
		Joins("JOIN sys_role r ON r.id = rp.role_id AND r.status = ?", 1).
		Joins("JOIN sys_user_role ur ON ur.role_id = r.id").
		Where(
			"ur.user_id = ? AND p.type = ? AND p.status = ? AND p.http_method = ? AND p.path = ?",
			userID,
			4,
			1,
			strings.ToUpper(strings.TrimSpace(method)),
			strings.TrimSpace(path),
		).
		Limit(1).
		Scan(&permission)
	if result.Error != nil {
		return false, result.Error
	}
	return result.RowsAffected > 0, nil
}

func (r *userRepo) ListUserAPIPermissions(ctx context.Context) ([]model.UserAPIPermission, error) {
	if r.db == nil {
		return nil, ErrDatabaseNotInitialized
	}

	var permissions []model.UserAPIPermission
	err := r.db.WithContext(ctx).
		Table("sys_permission AS p").
		Select("DISTINCT ur.user_id, r.id AS role_id, p.id AS permission_id, p.http_method, p.path").
		Joins("JOIN sys_role_permission rp ON rp.permission_id = p.id").
		Joins("JOIN sys_role r ON r.id = rp.role_id AND r.status = ?", 1).
		Joins("JOIN sys_user_role ur ON ur.role_id = r.id").
		Where("p.type = ? AND p.status = ?", 4, 1).
		Order("ur.user_id ASC, p.id ASC").
		Scan(&permissions).Error
	if err != nil {
		return nil, err
	}
	return permissions, nil
}
