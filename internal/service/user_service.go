// Package service contains business logic: validation orchestration,
// age calculation, and translation between DB rows and API responses.
package service

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/jackc/pgx/v5"
	sqlcdb "github.com/Bhanudheeravath15/user-api-go-fiber/internal/db/sqlc"
	"github.com/Bhanudheeravath15/user-api-go-fiber/internal/model"
	"github.com/Bhanudheeravath15/user-api-go-fiber/internal/repository"
	"github.com/Bhanudheeravath15/user-api-go-fiber/pkg/age"
	"go.uber.org/zap"
)

// ErrNotFound is the sentinel error for "user not found".
var ErrNotFound = errors.New("user not found")

// UserService coordinates business logic for users.
type UserService struct {
	repo     *repository.UserRepository
	logger   *zap.Logger
	pageSize int
}

// NewUserService constructs a UserService.
func NewUserService(repo *repository.UserRepository, logger *zap.Logger, pageSize int) *UserService {
	return &UserService{repo: repo, logger: logger, pageSize: pageSize}
}

// Create inserts a new user.
func (s *UserService) Create(ctx context.Context, req model.CreateUserRequest) (model.UserResponse, error) {
	s.logger.Info("creating user",
		zap.String("name", req.Name),
		zap.String("dob", req.DOB),
	)

	user, err := s.repo.Create(ctx, req.Name, req.DOB)
	if err != nil {
		s.logger.Error("failed to create user", zap.Error(err))
		return model.UserResponse{}, fmt.Errorf("failed to create user: %w", err)
	}

	s.logger.Info("user created", zap.Int32("id", user.ID))
	return toUserResponse(user), nil
}

// GetByID fetches a user or returns ErrNotFound.
func (s *UserService) GetByID(ctx context.Context, id int32) (model.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.UserResponse{}, ErrNotFound
		}
		return model.UserResponse{}, fmt.Errorf("failed to fetch user: %w", err)
	}
	return toUserResponse(user), nil
}

// Update modifies a user or returns ErrNotFound.
func (s *UserService) Update(ctx context.Context, id int32, req model.UpdateUserRequest) (model.UserResponse, error) {
	s.logger.Info("updating user",
		zap.Int32("id", id),
		zap.String("name", req.Name),
		zap.String("dob", req.DOB),
	)

	user, err := s.repo.Update(ctx, id, req.Name, req.DOB)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.UserResponse{}, ErrNotFound
		}
		return model.UserResponse{}, fmt.Errorf("failed to update user: %w", err)
	}

	s.logger.Info("user updated", zap.Int32("id", user.ID))
	return toUserResponse(user), nil
}

// Delete removes a user or returns ErrNotFound.
func (s *UserService) Delete(ctx context.Context, id int32) error {
	s.logger.Info("deleting user", zap.Int32("id", id))

	if err := s.repo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete user: %w", err)
	}
	return nil
}

// List returns a paginated list of users.
func (s *UserService) List(ctx context.Context, page int) (model.ListUsersResponse, error) {
	if page < 1 {
		page = 1
	}
	offset := int32((page - 1) * s.pageSize)
	limit := int32(s.pageSize)

	total, err := s.repo.Count(ctx)
	if err != nil {
		return model.ListUsersResponse{}, fmt.Errorf("failed to count users: %w", err)
	}

	users, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return model.ListUsersResponse{}, fmt.Errorf("failed to list users: %w", err)
	}

	data := make([]model.UserResponse, 0, len(users))
	for _, u := range users {
		data = append(data, toUserResponse(u))
	}

	totalPages := int(math.Ceil(float64(total) / float64(s.pageSize)))

	return model.ListUsersResponse{
		Data:       data,
		Total:      total,
		Page:       page,
		PageSize:   s.pageSize,
		TotalPages: totalPages,
	}, nil
}

// toUserResponse maps a SQLC User row into the API response shape,
// calculating age dynamically.
func toUserResponse(u sqlcdb.User) model.UserResponse {
	dobTime := u.Dob.Time
	return model.UserResponse{
		ID:   u.ID,
		Name: u.Name,
		DOB:  dobTime.Format("2006-01-02"),
		Age:  age.Calculate(dobTime),
	}
}
