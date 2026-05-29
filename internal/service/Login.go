package service

import (
	"cafe/config"
	"cafe/internal/model"
	"cafe/internal/repository/indatabase"
	"errors"
	"log"
	"time"

	"github.com/golang-jwt/jwt"
	"golang.org/x/crypto/bcrypt"
)

func Login(loginInput model.LoginRequest) (string, error) {

	if len(loginInput.Username) < 5 {
		return "" ,ShortUsernameErr
	}
	if len(loginInput.Password) < 8 {
		return "", ShortPasswordErr
	}

	admin, err := indatabase.Login(loginInput)
	if errors.Is(err, indatabase.InvalidCredentialsErr) {
		return "", InvalidCredentialsErr
	}

	err = bcrypt.CompareHashAndPassword([]byte(admin.Password), []byte(loginInput.Password))
	if err != nil {
		return "", InvalidCredentialsErr
	}
	// load config
	cfg, err := config.Load("./config/config.yaml")
	if err != nil {
		panic(err)
	}

	// generate JWT token

	claims := jwt.MapClaims{
		"admin_id": admin.ID,
		"exp":      time.Now().Add(time.Hour * 24).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	t, err := token.SignedString([]byte(cfg.Secret.SecretCode))
	log.Println(cfg.Secret.SecretCode)

	if err != nil {
		return "", InternalErr
	}

	return t, nil

}
