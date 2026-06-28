package service

import (
	"context"
	"errors"
	"testing"

	"go-gin-boilerplate/internal/model"
	"go-gin-boilerplate/internal/repository"
)

type fakeUpdateSystemInfoRepository struct {
	update    model.SystemInfoUpdate
	info      *model.SystemInfo
	updateErr error
}

func (r *fakeUpdateSystemInfoRepository) Get(context.Context) (*model.SystemInfo, error) {
	return nil, errors.New("not implemented")
}

func (r *fakeUpdateSystemInfoRepository) Update(
	_ context.Context,
	update model.SystemInfoUpdate,
) (*model.SystemInfo, error) {
	r.update = update
	if r.updateErr != nil {
		return nil, r.updateErr
	}
	return r.info, nil
}

func TestSystemInfoServiceUpdate(t *testing.T) {
	name := "  updated-system  "
	version := uint64(1710000000100)
	repo := &fakeUpdateSystemInfoRepository{
		info: &model.SystemInfo{ID: 1, SystemName: "updated-system", SystemVersion: version},
	}
	svc := NewSystemInfoService(repo)

	got, err := svc.Update(context.Background(), model.SystemInfoUpdate{
		SystemName:    &name,
		SystemVersion: &version,
	})
	if err != nil {
		t.Fatalf("Update() error = %v", err)
	}
	if got.SystemName != "updated-system" {
		t.Fatalf("Update() system name = %q, want updated-system", got.SystemName)
	}
	if repo.update.SystemName == nil || *repo.update.SystemName != "updated-system" {
		t.Fatalf("repository system name = %v, want trimmed value", repo.update.SystemName)
	}
}

func TestSystemInfoServiceUpdateValidation(t *testing.T) {
	emptyName := " "
	zero := uint64(0)

	tests := []struct {
		name    string
		update  model.SystemInfoUpdate
		wantErr error
	}{
		{
			name:    "no fields",
			update:  model.SystemInfoUpdate{},
			wantErr: ErrNoSystemInfoFields,
		},
		{
			name:    "empty system name",
			update:  model.SystemInfoUpdate{SystemName: &emptyName},
			wantErr: ErrInvalidSystemName,
		},
		{
			name:    "zero version",
			update:  model.SystemInfoUpdate{TokenVersion: &zero},
			wantErr: ErrInvalidSystemInfoVersion,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewSystemInfoService(&fakeUpdateSystemInfoRepository{})
			_, err := svc.Update(context.Background(), tt.update)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Update() error = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestSystemInfoServiceMapsVersionConflict(t *testing.T) {
	version := uint64(1710000000100)
	svc := NewSystemInfoService(&fakeUpdateSystemInfoRepository{
		updateErr: repository.ErrSystemInfoVersionNotIncreased,
	})

	_, err := svc.Update(context.Background(), model.SystemInfoUpdate{TokenVersion: &version})
	if !errors.Is(err, ErrSystemInfoVersionNotIncreased) {
		t.Fatalf("Update() error = %v, want %v", err, ErrSystemInfoVersionNotIncreased)
	}
}
