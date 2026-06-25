package repository

import (
	"errors"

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
