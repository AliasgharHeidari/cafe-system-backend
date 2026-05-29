package service

import (
	"cafe/internal/model"
	"cafe/internal/repository/indatabase"
	"errors"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func Register(input model.RegisterInput) error {
	if len(input.Password) < 8 {
		return ShortPasswordErr
	}
	if len(input.Username) <= 4 {
		return ShortUsernameErr
	}

	err := indatabase.CheckAvailability(input)
	if errors.Is(err, indatabase.UserNameTakenErr) {
		return UserNameTakenErr
	}

	admin, err := HashPassword(input)

	err = indatabase.Register(admin)
	if errors.Is(err, indatabase.InternalErr) {
		return InternalErr
	}

	return nil
}

func HashPassword(input model.RegisterInput) (model.Admins, error) {

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), 10)
	if err != nil {
		log.Println("error while password hashing, ", err)
	}

	admin := model.Admins{
		Username: input.Username,
		Email:    input.Email,
		Password: string(hashedPassword),
	}
	return admin, nil
}
