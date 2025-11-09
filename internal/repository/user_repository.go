package repository

import "clean-go/internal/entity"

type UserRepository interface {
	All() ([]*entity.User, error)
	GetByEmail(string) (*entity.User, error)
	GetByID(string) (*entity.User, error)
	Create(user *entity.User) error
}
