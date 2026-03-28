package service

import (
	"errors"

	"github.com/google/uuid"
	"split-expense-system/auth-service/internal/db"
	"split-expense-system/auth-service/internal/jwt"
	"split-expense-system/auth-service/internal/model"

	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Signup(id, email, password string) error
	SignupWithEmail(email, password string) (string, error)
	Login(email, password string) (string, error)
}

type service struct{}

func NewService() AuthService {
	return &service{}
}

func (s *service) Signup(id, email, password string) error {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	u := model.User{
		ID:       id,
		Email:    email,
		Password: string(hash),
	}

	return db.DB.Create(&u).Error
}

func (s *service) SignupWithEmail(email, password string) (string, error) {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	u := model.User{
		ID:       uuid.New().String(),
		Email:    email,
		Password: string(hash),
	}

	if err := db.DB.Create(&u).Error; err != nil {
		return "", err
	}

	return u.ID, nil
}

func (s *service) Login(email, password string) (string, error) {
	var u model.User
	err := db.DB.First(&u, "email = ?", email).Error
	if err != nil {
		return "", errors.New("user not found")
	}

	if bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) != nil {
		return "", errors.New("wrong password")
	}

	return jwt.GenerateToken(u.ID)
}
