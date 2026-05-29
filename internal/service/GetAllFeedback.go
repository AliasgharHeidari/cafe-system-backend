package service

import (
	"cafe/internal/model"
	"cafe/internal/repository/indatabase"
	"errors"
)

func GetAllFeedback() ([]model.Feedback, error) {

	feedback, err := indatabase.GetAllFeedback()
	if errors.Is(err, indatabase.InternalErr) {
		return []model.Feedback{}, InternalErr
	}
	return feedback, nil
}
