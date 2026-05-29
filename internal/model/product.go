package model

import (
	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Title       string  `json:"title"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
	ImageLink   string  `json:"imageLink"`
}

type UpdateProductRequest struct {
	Title       *string  `json:"title"`
	Price       *float64 `json:"price"`
	Description *string  `json:"description"`
	ImageLink   *string  `json:"imageLink"`
}
