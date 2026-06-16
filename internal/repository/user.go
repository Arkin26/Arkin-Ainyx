package repository

import (
	"context"
	"errors"

	"ainyx/db/sqlc"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrNotFound = errors.New("user not found")

type UserRepository struct {
	queries *sqlc.Queries
}

func NewUserRepository(queries *sqlc.Queries) *UserRepository {
	return &UserRepository{queries: queries}
}

func (r *UserRepository) Create(ctx context.Context, name string, dob pgtype.Date) (sqlc.User, error) {
	return r.queries.CreateUser(ctx, sqlc.CreateUserParams{Name: name, Dob: dob})
}

func (r *UserRepository) GetByID(ctx context.Context, id int32) (sqlc.User, error) {
	user, err := r.queries.GetUser(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.User{}, ErrNotFound
	}
	return user, err
}

func (r *UserRepository) Update(ctx context.Context, id int32, name string, dob pgtype.Date) (sqlc.User, error) {
	user, err := r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{ID: id, Name: name, Dob: dob})
	if errors.Is(err, pgx.ErrNoRows) {
		return sqlc.User{}, ErrNotFound
	}
	return user, err
}

func (r *UserRepository) Delete(ctx context.Context, id int32) error {
	rows, err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) List(ctx context.Context, limit, offset int32) ([]sqlc.User, error) {
	return r.queries.ListUsers(ctx, sqlc.ListUsersParams{Limit: limit, Offset: offset})
}

func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}
