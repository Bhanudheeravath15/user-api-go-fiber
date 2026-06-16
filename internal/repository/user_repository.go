// Package repository wraps the generated SQLC Queries with thin
// adapters that convert API-friendly types (e.g. string DOB) into
// the pgx-native types SQLC expects.
package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgtype"
	sqlcdb "github.com/Bhanudheeravath15/user-api-go-fiber/internal/db/sqlc"
)

// UserRepository is a thin wrapper around SQLC queries.
type UserRepository struct {
	q *sqlcdb.Queries
}

// NewUserRepository returns a new repository bound to the given SQLC Queries.
func NewUserRepository(q *sqlcdb.Queries) *UserRepository {
	return &UserRepository{q: q}
}

// Create inserts a new user and returns the persisted row.
func (r *UserRepository) Create(ctx context.Context, name, dob string) (sqlcdb.User, error) {
	pgDate, err := parseDate(dob)
	if err != nil {
		return sqlcdb.User{}, err
	}
	return r.q.CreateUser(ctx, sqlcdb.CreateUserParams{
		Name: name,
		Dob:  pgDate,
	})
}

// GetByID fetches a user by primary key.
func (r *UserRepository) GetByID(ctx context.Context, id int32) (sqlcdb.User, error) {
	return r.q.GetUserByID(ctx, id)
}

// Update modifies a user and returns the updated row.
func (r *UserRepository) Update(ctx context.Context, id int32, name, dob string) (sqlcdb.User, error) {
	pgDate, err := parseDate(dob)
	if err != nil {
		return sqlcdb.User{}, err
	}
	return r.q.UpdateUser(ctx, sqlcdb.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  pgDate,
	})
}

// Delete removes a user by id.
func (r *UserRepository) Delete(ctx context.Context, id int32) error {
	return r.q.DeleteUser(ctx, id)
}

// List returns a page of users ordered by id.
func (r *UserRepository) List(ctx context.Context, limit, offset int32) ([]sqlcdb.User, error) {
	return r.q.ListUsers(ctx, sqlcdb.ListUsersParams{Limit: limit, Offset: offset})
}

// Count returns the total number of users.
func (r *UserRepository) Count(ctx context.Context) (int64, error) {
	return r.q.CountUsers(ctx)
}

// parseDate converts a "YYYY-MM-DD" string into a pgtype.Date.
func parseDate(s string) (pgtype.Date, error) {
	var d pgtype.Date
	if err := d.Scan(s); err != nil {
		return d, err
	}
	return d, nil
}
