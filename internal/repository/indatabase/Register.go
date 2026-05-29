package indatabase

import (
	"cafe/internal/model"
	postgres "cafe/internal/repository"
	"errors"
	"log"

	"gorm.io/gorm"
)

func CheckAvailability(input model.RegisterInput) error {
	db := postgres.GetDB()
	var check model.Admins
	err := db.Where("username = ?", input.Username).First(&check).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		log.Println("unexpected error: ", err)
	}

	return UserNameTakenErr
}

func Register(admin model.Admins) error {

	db := postgres.GetDB()

	res := db.Create(&admin)
	if res.Error != nil {
		return InternalErr
	}

	return nil
}
