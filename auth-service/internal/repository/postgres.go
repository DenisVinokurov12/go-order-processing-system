package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/errs"
	"github.com/DenisVinokurov12/go-order-processing-system/auth-service/internal/model"
)

type PostgresUserRepo struct {
	db *sql.DB
}

func NewPostgresUserRepo(db *sql.DB) *PostgresUserRepo {
	return &PostgresUserRepo{db: db}
}

func (pr *PostgresUserRepo) Register(ctx context.Context, user *model.User) error {
	_, err := pr.db.ExecContext(ctx,
		"INSERT INTO users (id, email, password) VALUES ($1, $2, $3)",
		user.GetID(), user.GetEmail(), user.GetPassword())
	return err
}

func (pr *PostgresUserRepo) GetUserByEmail(ctx context.Context, email string) (*model.User, error) {
	user := &model.User{}

	err := pr.db.
		QueryRowContext(ctx, "SELECT id, email, password FROM users WHERE email = $1", email).
		Scan(&user.Id, &user.Email, &user.Password)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, errs.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}

func (pr *PostgresUserRepo) GetUserById(ctx context.Context, userId string) (*model.User, error) {
	user := &model.User{}

	err := pr.db.QueryRowContext(
		ctx,
		"SELECT id, email, password FROM users WHERE id = $1",
		userId,
	).Scan(
		&user.Id,
		&user.Email,
		&user.Password,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, errs.ErrUserNotFound
	}

	if err != nil {
		return nil, err
	}

	return user, nil
}
