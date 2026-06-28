package service

import (
	"context"
	"errors"
	"strings"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/internal/repository"
)

var (
	ErrNoSystemInfoFields            = errors.New("at least one system info field is required")
	ErrInvalidSystemName             = errors.New("system name must not be empty")
	ErrInvalidSystemInfoVersion      = errors.New("system info versions must be greater than zero")
	ErrSystemInfoVersionNotIncreased = errors.New("system info versions must be greater than current values")
)

type SystemInfoService interface {
	Update(ctx context.Context, update model.SystemInfoUpdate) (*model.SystemInfo, error)
}

type systemInfoService struct {
	repo repository.SystemInfoRepository
}

func NewSystemInfoService(repo repository.SystemInfoRepository) SystemInfoService {
	return &systemInfoService{repo: repo}
}

func (s *systemInfoService) Update(
	ctx context.Context,
	update model.SystemInfoUpdate,
) (*model.SystemInfo, error) {
	if update.SystemName == nil &&
		update.SystemVersion == nil &&
		update.TokenVersion == nil &&
		update.GlobalDictionaryVersion == nil &&
		update.RolePermissionVersion == nil {
		return nil, ErrNoSystemInfoFields
	}

	if update.SystemName != nil {
		value := strings.TrimSpace(*update.SystemName)
		if value == "" {
			return nil, ErrInvalidSystemName
		}
		update.SystemName = &value
	}
	if isZeroVersion(update.SystemVersion) ||
		isZeroVersion(update.TokenVersion) ||
		isZeroVersion(update.GlobalDictionaryVersion) ||
		isZeroVersion(update.RolePermissionVersion) {
		return nil, ErrInvalidSystemInfoVersion
	}

	info, err := s.repo.Update(ctx, update)
	if errors.Is(err, repository.ErrSystemInfoVersionNotIncreased) {
		return nil, ErrSystemInfoVersionNotIncreased
	}
	return info, err
}

func isZeroVersion(value *uint64) bool {
	return value != nil && *value == 0
}
