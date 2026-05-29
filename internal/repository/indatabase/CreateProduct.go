package indatabase

import (
	"cafe/internal/model"
	postgres "cafe/internal/repository"
)

func CreateProduct(input model.Product) error {
	db := postgres.GetDB()

	err := db.Create(&input).Error
	if err != nil {
		return InternalErr
	}
	return nil

}
