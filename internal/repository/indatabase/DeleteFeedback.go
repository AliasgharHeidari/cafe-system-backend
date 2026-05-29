package indatabase

import (
	"cafe/internal/model"
	postgres "cafe/internal/repository"
)


func DeleteFeedback(input int) error {
	db := postgres.GetDB()

	res := db.Where("id = ?", input).Delete(&model.Feedback{})
	if res.Error != nil {
		return InternalErr
	} 
	if res.RowsAffected == 0 {
		return NotFoundErr
	}
	return nil
}