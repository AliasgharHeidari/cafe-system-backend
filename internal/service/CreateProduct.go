package service

import (
	"cafe/internal/model"
	"cafe/internal/repository/indatabase"
	"errors"
)

func CreateProduct(input model.Product) error {

	err := indatabase.CreateProduct(input)
	if errors.Is(err, indatabase.InternalErr) {
		return InternalErr
	}
	return nil

}
