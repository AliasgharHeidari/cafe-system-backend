package indatabase

import (
	"cafe/internal/model"
	postgres "cafe/internal/repository"
)

func GetAllFeedback() ([]model.Feedback, error) {
	db := postgres.GetDB()

	var feedback []model.Feedback
	err := db.Find(&feedback).Error
	if err != nil {
		return []model.Feedback{}, InternalErr
	}

	return feedback, nil
}
