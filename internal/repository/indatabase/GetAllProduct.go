package indatabase

import (
	"cafe/internal/model"
	postgres "cafe/internal/repository"
	"errors"
)

var (
	InternalErr           = errors.New("internal server error")
	NotFoundErr           = errors.New("not found error")
	UserNameTakenErr      = errors.New("username already taken error")
	InvalidCredentialsErr = errors.New("invalid credentials error")
)

func GetAllProduct() ([]model.Product, error) {
	var product []model.Product

	db := postgres.GetDB()
	err := db.Find(&product).Error
	if err != nil {
		return []model.Product{}, InternalErr
	}

	return product, nil
}
