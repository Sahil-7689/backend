package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/username/backend-ass/internal/models"
	"github.com/username/backend-ass/internal/repository"
)

var (
	ErrUserNotFound    = errors.New("user not found")
	ErrValidationError = errors.New("validation failed")
)

type UserService interface {
	CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error)
	GetUser(ctx context.Context, id int32) (models.UserResponse, error)
	ListUsers(ctx context.Context) ([]models.UserResponse, error)
	UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error)
	DeleteUser(ctx context.Context, id int32) error
}

type userService struct {
	repo     repository.UserRepository
	validate *validator.Validate
}

func NewUserService(repo repository.UserRepository) UserService {
	v := validator.New()

	_ = v.RegisterValidation("valid_dob", func(fl validator.FieldLevel) bool {
		dobStr := fl.Field().String()
		t, err := time.Parse("2006-01-02", dobStr)
		if err != nil {
			return false
		}
		if t.After(time.Now()) {
			return false
		}
		return true
	})

	return &userService{
		repo:     repo,
		validate: v,
	}
}

func (s *userService) CreateUser(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	if err := s.validate.Struct(req); err != nil {
		return models.UserResponse{}, fmt.Errorf("%w: %s", ErrValidationError, formatValidationError(err))
	}

	dobTime, _ := time.Parse("2006-01-02", req.Dob)

	dbUser, err := s.repo.CreateUser(ctx, req.Name, dobTime)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   dbUser.ID,
		Name: dbUser.Name,
		Dob:  dbUser.Dob.Format("2006-01-02"),
	}, nil
}

func (s *userService) GetUser(ctx context.Context, id int32) (models.UserResponse, error) {
	dbUser, err := s.repo.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.UserResponse{}, ErrUserNotFound
		}
		return models.UserResponse{}, err
	}

	age := calculateAge(dbUser.Dob)

	return models.UserResponse{
		ID:   dbUser.ID,
		Name: dbUser.Name,
		Dob:  dbUser.Dob.Format("2006-01-02"),
		Age:  &age,
	}, nil
}

func (s *userService) ListUsers(ctx context.Context) ([]models.UserResponse, error) {
	dbUsers, err := s.repo.ListUsers(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]models.UserResponse, 0, len(dbUsers))
	for _, dbUser := range dbUsers {
		age := calculateAge(dbUser.Dob)
		responses = append(responses, models.UserResponse{
			ID:   dbUser.ID,
			Name: dbUser.Name,
			Dob:  dbUser.Dob.Format("2006-01-02"),
			Age:  &age,
		})
	}

	return responses, nil
}

func (s *userService) UpdateUser(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	if err := s.validate.Struct(req); err != nil {
		return models.UserResponse{}, fmt.Errorf("%w: %s", ErrValidationError, formatValidationError(err))
	}

	_, err := s.repo.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.UserResponse{}, ErrUserNotFound
		}
		return models.UserResponse{}, err
	}

	dobTime, _ := time.Parse("2006-01-02", req.Dob)

	dbUser, err := s.repo.UpdateUser(ctx, id, req.Name, dobTime)
	if err != nil {
		return models.UserResponse{}, err
	}

	return models.UserResponse{
		ID:   dbUser.ID,
		Name: dbUser.Name,
		Dob:  dbUser.Dob.Format("2006-01-02"),
	}, nil
}

func (s *userService) DeleteUser(ctx context.Context, id int32) error {
	_, err := s.repo.GetUser(ctx, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrUserNotFound
		}
		return err
	}

	return s.repo.DeleteUser(ctx, id)
}

func calculateAge(dob time.Time) int {
	now := time.Now()
	age := now.Year() - dob.Year()

	if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
		age--
	}
	return age
}

func formatValidationError(err error) string {
	var valErrors validator.ValidationErrors
	if errors.As(err, &valErrors) {
		for _, fieldErr := range valErrors {
			switch fieldErr.Tag() {
			case "required":
				return fmt.Sprintf("field '%s' is required", fieldErr.Field())
			case "valid_dob":
				return fmt.Sprintf("field '%s' must be a valid date in YYYY-MM-DD format and cannot be in the future", fieldErr.Field())
			case "min":
				return fmt.Sprintf("field '%s' must be at least %s characters", fieldErr.Field(), fieldErr.Param())
			default:
				return fmt.Sprintf("field '%s' failed validation for tag '%s'", fieldErr.Field(), fieldErr.Tag())
			}
		}
	}
	return err.Error()
}
