package usecase

import (
	"clean-go/internal/entity"
	"clean-go/internal/repository"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type AuthUsecase interface {
	Login(email, password string) (string, error)
	Register(username, email, password string) error
}

type authUsecase struct {
	repo      repository.UserRepository
	jwtSecret string
}

func NewAuthUsecase(repo repository.UserRepository, jwtSecret string) AuthUsecase {
	return &authUsecase{
		repo:      repo,
		jwtSecret: jwtSecret,
	}
}

func (uc *authUsecase) Login(email, password string) (string, error) {
	user, err := uc.repo.GetByEmail(email)

	if err != nil {
		return "", errors.New("email not found")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return "", errors.New("invalid password")
	}

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(uc.jwtSecret))
	if err != nil {
		return "", err
	}

	return signed, nil
}

func (uc *authUsecase) Register(username, email, password string) error {
	findUser, _ := uc.repo.GetByEmail(email)
	if findUser != nil {
		return errors.New("email already exist")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash a password")
	}

	user := &entity.User{
		Username: username,
		Email:    email,
		Password: string(hashedPassword),
	}

	err = uc.repo.Create(user)
	if err != nil {
		return errors.New(err.Error())
	}

	return nil
}
