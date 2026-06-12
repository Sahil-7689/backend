package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/username/backend-ass/db/sqlc"
)

type UserRepository interface {
	CreateUser(ctx context.Context, name string, dob time.Time) (sqlc.User, error)
	GetUser(ctx context.Context, id int32) (sqlc.User, error)
	ListUsers(ctx context.Context) ([]sqlc.User, error)
	UpdateUser(ctx context.Context, id int32, name string, dob time.Time) (sqlc.User, error)
	DeleteUser(ctx context.Context, id int32) error
}

type sqlcUserRepository struct {
	queries *sqlc.Queries
	db      *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &sqlcUserRepository{
		queries: sqlc.New(db),
		db:      db,
	}
}

func (r *sqlcUserRepository) CreateUser(ctx context.Context, name string, dob time.Time) (sqlc.User, error) {
	return r.queries.CreateUser(ctx, sqlc.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
}

func (r *sqlcUserRepository) GetUser(ctx context.Context, id int32) (sqlc.User, error) {
	return r.queries.GetUser(ctx, id)
}

func (r *sqlcUserRepository) ListUsers(ctx context.Context) ([]sqlc.User, error) {
	return r.queries.ListUsers(ctx)
}

func (r *sqlcUserRepository) UpdateUser(ctx context.Context, id int32, name string, dob time.Time) (sqlc.User, error) {
	return r.queries.UpdateUser(ctx, sqlc.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  dob,
	})
}

func (r *sqlcUserRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}
