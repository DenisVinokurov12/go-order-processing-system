package repository

import (
	"database/sql"
	"errors"

	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/model"
)

type PostgresUserRepo struct {
	db *sql.DB
}

func NewPostgresUserRepo(db *sql.DB) *PostgresUserRepo {
	return &PostgresUserRepo{db: db}
}

func (pr *PostgresUserRepo) Register(user *model.User) error {
	_, err := pr.db.Exec(
		"INSERT INTO users (email, password) VALUES ($1, $2)",
		user.GetEmail(), user.GetPassword())
	return err
}

func (pr *PostgresUserRepo) Login(email, password string) (string, error) {
	//TODO implement me
	panic("implement me")
}

func (pr *PostgresUserRepo) Validate(token string) (string, error) {
	//TODO implement me
	panic("implement me")
}

func (pr *PostgresUserRepo) GetUserByEmail(email string) (*model.User, error) {
	user := &model.User{}

	err := pr.db.
		QueryRow("SELECT id, email, password FROM users WHERE email = $1", email).
		Scan(&user.Id, &user.Email, &user.Password)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}
