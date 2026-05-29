package service

import (
	"cafe/internal/repository/indatabase"
	"errors"
)

func DeleteProduct(input string) error {
	err := indatabase.DeleteProduct(input)
	if errors.Is(err, indatabase.InternalErr) {
		return InternalErr
	}
	if errors.Is(err, indatabase.NotFoundErr) {
		return NotfoundErr
	}
	return nil
}
