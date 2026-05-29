package service

import (
	"cafe/internal/model"
	"cafe/internal/repository/indatabase"
	"errors"
)

var (
	InternalErr           = errors.New("internal server error")
	NotfoundErr           = errors.New("not found error")
	ShortPasswordErr      = errors.New("short password error")
	ShortUsernameErr      = errors.New("short username error")
	UserNameTakenErr      = errors.New("username already taken error")
	InvalidCredentialsErr = errors.New("invalid credentials error")
)

func GetAllProduct() ([]model.Product, error) {

	product, err := indatabase.GetAllProduct()
	if errors.Is(err, indatabase.InternalErr) {
		return []model.Product{}, InternalErr
	}

	return product, nil
}
