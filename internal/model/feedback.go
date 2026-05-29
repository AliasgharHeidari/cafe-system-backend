package model

import "gorm.io/gorm"

type Feedback struct {
	gorm.Model
	Subject string `json:"subject"`
	Message string `json:"message"`
}
