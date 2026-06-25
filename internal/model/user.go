package model

import "time"

type User struct {
	ID           uint64     `json:"id" gorm:"primaryKey"`
	Username     string     `json:"username" gorm:"column:username;unique"`
	Phone        string     `json:"phone" gorm:"column:phone"`
	Email        string     `json:"email" gorm:"column:email"`
	Nickname     string     `json:"nickname" gorm:"column:nickname"`
	Avatar       string     `json:"avatar" gorm:"column:avatar"`
	Status       int        `json:"status" gorm:"column:status"`
	TokenVersion int        `json:"-" gorm:"column:token_version"`
	LastLoginAt  *time.Time `json:"last_login_at" gorm:"column:last_login_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

func (User) TableName() string {
	return "sys_user"
}

type LoginResponse struct {
	Token     string    `json:"token"`
	TokenType string    `json:"token_type"`
	ExpiresAt time.Time `json:"expires_at"`
	User      UserInfo  `json:"user"`
}

type UserInfo struct {
	ID          uint64     `json:"id"`
	Username    string     `json:"username"`
	Phone       string     `json:"phone"`
	Email       string     `json:"email"`
	Nickname    string     `json:"nickname"`
	Avatar      string     `json:"avatar"`
	Status      int        `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
	TokenExp    int64      `json:"token_exp"`
	TokenExpAt  string     `json:"token_exp_at"`
}

type UserPermission struct {
	ID         uint64 `json:"id"`
	Name       string `json:"name"`
	Code       string `json:"code"`
	Type       int    `json:"type"`
	Path       string `json:"path"`
	Component  string `json:"component"`
	HTTPMethod string `json:"http_method"`
	Icon       string `json:"icon"`
	Sort       int    `json:"sort"`
}
