package model

import "time"

type User struct {
	ID        uint64    `json:"id" gorm:"primaryKey"`
	Username  string    `json:"username" gorm:"column:username;unique"`
	Email     string    `json:"email" gorm:"column:email"`
	CreatedAt time.Time `json:"created_at"`
}
