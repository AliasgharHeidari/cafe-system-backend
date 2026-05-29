package service

import (
	"cafe/internal/model"
	"cafe/internal/repository/indatabase"
	"errors"
)

func FeedBack(feedback model.Feedback) error {

	err := indatabase.FeedBack(feedback)
	if errors.Is(err, indatabase.InternalErr) {
		return InternalErr
	}

	return nil
}
