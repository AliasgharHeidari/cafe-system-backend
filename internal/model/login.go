package model

import "gorm.io/gorm"

type LoginRequest struct {
	Password string `json:"password"`
	Username string `json:"username"`
}

type Admins struct {
	gorm.Model
	Username string `json:"username"`
	Password string `json:"password"`
	Email    string `json:"email"`
}
