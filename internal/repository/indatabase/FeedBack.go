package indatabase

import (
	"cafe/internal/model"
	postgres "cafe/internal/repository"
	"log"
)

func FeedBack(feedback model.Feedback) error {
	
	db := postgres.GetDB()
	err := db.Create(&feedback).Error
	if err != nil {
		log.Println("error:", err)
		return InternalErr
	}
	return nil
}
