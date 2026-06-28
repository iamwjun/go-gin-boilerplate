package model

import "time"

type SystemInfo struct {
	ID                      uint8     `json:"id" gorm:"primaryKey;column:id"`
	SystemName              string    `json:"system_name" gorm:"column:system_name"`
	SystemVersion           uint64    `json:"system_version" gorm:"column:system_version"`
	TokenVersion            uint64    `json:"token_version" gorm:"column:token_version"`
	GlobalDictionaryVersion uint64    `json:"global_dictionary_version" gorm:"column:global_dictionary_version"`
	RolePermissionVersion   uint64    `json:"role_permission_version" gorm:"column:role_permission_version"`
	CreatedAt               time.Time `json:"created_at" gorm:"column:created_at"`
	UpdatedAt               time.Time `json:"updated_at" gorm:"column:updated_at"`
}

type SystemInfoUpdate struct {
	SystemName              *string `json:"system_name"`
	SystemVersion           *uint64 `json:"system_version"`
	TokenVersion            *uint64 `json:"token_version"`
	GlobalDictionaryVersion *uint64 `json:"global_dictionary_version"`
	RolePermissionVersion   *uint64 `json:"role_permission_version"`
}

func (SystemInfo) TableName() string {
	return "sys_info"
}
