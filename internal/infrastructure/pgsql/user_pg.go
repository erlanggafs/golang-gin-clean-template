package pgsql

import (
	"clean-go/internal/entity"

	"github.com/jmoiron/sqlx"
)

type userRepo struct {
	db *sqlx.DB
}

func NewUserRepoPG(db *sqlx.DB) *userRepo {
	return &userRepo{db: db}
}

// Get All Users
func (r *userRepo) All() ([]*entity.User, error) {
	var users []*entity.User
	err := r.db.Select(&users, "SELECT * FROM users")

	if err != nil {
		return nil, err
	}

	return users, nil
}

// Get By Id
func (r *userRepo) GetById(id string) (*entity.User, error) {
	var user *entity.User
	err := r.db.Get(&user, "SELECT * FROM users WHERE id=$1", id)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// Get By Email
func (r *userRepo) GetByEmail(email string) (*entity.User, error) {
	var user *entity.User
	err := r.db.Get(&user, "SELECT * FROM users WHERE email=$1", email)

	if err != nil {
		return nil, err
	}

	return user, nil
}

// POST Create User
func (r *userRepo) Create(user *entity.User) error {
	q := "INSERT INTO users (username, email , password, create_at, update_at) VALUES ($1, $2, $3 , NOW(), NOW())"
	_, err := r.db.Exec(q, user.Username, user.Email, user.Password)

	if err != nil {
		return err
	}

	return nil
}
