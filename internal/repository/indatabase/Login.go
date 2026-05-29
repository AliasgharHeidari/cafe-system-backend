package indatabase

import (
	"cafe/internal/model"
	postgres "cafe/internal/repository"
)


func Login(loginInput model.LoginRequest) (model.Admins, error) {
	db := postgres.GetDB()
	var admin model.Admins
	res := db.Where("username = ?", loginInput.Username).First(&admin)
	if res.Error != nil {
		return model.Admins{},InvalidCredentialsErr
	}	
	return admin, nil
} 