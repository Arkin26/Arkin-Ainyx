package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"ainyx/db/sqlc"
	"ainyx/internal/models"
	"ainyx/internal/repository"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5/pgtype"
)

var ErrValidation = errors.New("validation error")

type UserService struct {
	repo      *repository.UserRepository
	validator *validator.Validate
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{
		repo:      repo,
		validator: validator.New(),
	}
}

func (s *UserService) Create(ctx context.Context, req models.CreateUserRequest) (models.UserResponse, error) {
	if err := s.validate(req); err != nil {
		return models.UserResponse{}, err
	}

	dob, err := parseDOB(req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Create(ctx, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *UserService) GetByID(ctx context.Context, id int32) (models.UserWithAgeResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return models.UserWithAgeResponse{}, err
	}
	return toUserWithAge(user), nil
}

func (s *UserService) Update(ctx context.Context, id int32, req models.UpdateUserRequest) (models.UserResponse, error) {
	if err := s.validate(req); err != nil {
		return models.UserResponse{}, err
	}

	dob, err := parseDOB(req.DOB)
	if err != nil {
		return models.UserResponse{}, err
	}

	user, err := s.repo.Update(ctx, id, req.Name, dob)
	if err != nil {
		return models.UserResponse{}, err
	}

	return toUserResponse(user), nil
}

func (s *UserService) Delete(ctx context.Context, id int32) error {
	return s.repo.Delete(ctx, id)
}

func (s *UserService) List(ctx context.Context, page, pageSize int) ([]models.UserWithAgeResponse, *models.ListUsersResponse, error) {
	if page > 0 && pageSize > 0 {
		return s.listPaginated(ctx, page, pageSize)
	}

	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, nil, err
	}

	users, err := s.repo.List(ctx, int32(total), 0)
	if err != nil {
		return nil, nil, err
	}

	return mapUsersWithAge(users), nil, nil
}

func (s *UserService) listPaginated(ctx context.Context, page, pageSize int) ([]models.UserWithAgeResponse, *models.ListUsersResponse, error) {
	total, err := s.repo.Count(ctx)
	if err != nil {
		return nil, nil, err
	}

	offset := int32((page - 1) * pageSize)
	users, err := s.repo.List(ctx, int32(pageSize), offset)
	if err != nil {
		return nil, nil, err
	}

	mapped := mapUsersWithAge(users)
	meta := &models.ListUsersResponse{
		Data:       mapped,
		Page:       page,
		PageSize:   pageSize,
		TotalCount: total,
	}
	return mapped, meta, nil
}

func (s *UserService) validate(req any) error {
	if err := s.validator.Struct(req); err != nil {
		return fmt.Errorf("%w: %s", ErrValidation, formatValidationError(err))
	}
	return nil
}

func parseDOB(value string) (pgtype.Date, error) {
	t, err := time.Parse("2006-01-02", value)
	if err != nil {
		return pgtype.Date{}, fmt.Errorf("%w: dob must be in YYYY-MM-DD format", ErrValidation)
	}
	if t.After(time.Now()) {
		return pgtype.Date{}, fmt.Errorf("%w: dob cannot be in the future", ErrValidation)
	}
	return pgtype.Date{Time: t, Valid: true}, nil
}

func toUserResponse(user sqlc.User) models.UserResponse {
	return models.UserResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  models.FormatDOB(user.Dob.Time),
	}
}

func toUserWithAge(user sqlc.User) models.UserWithAgeResponse {
	dob := user.Dob.Time
	return models.UserWithAgeResponse{
		ID:   user.ID,
		Name: user.Name,
		DOB:  models.FormatDOB(dob),
		Age:  CalculateAge(dob),
	}
}

func mapUsersWithAge(users []sqlc.User) []models.UserWithAgeResponse {
	result := make([]models.UserWithAgeResponse, len(users))
	for i, user := range users {
		result[i] = toUserWithAge(user)
	}
	return result
}

func formatValidationError(err error) string {
	var validationErrs validator.ValidationErrors
	if errors.As(err, &validationErrs) {
		msgs := make([]string, 0, len(validationErrs))
		for _, e := range validationErrs {
			msgs = append(msgs, fmt.Sprintf("%s is %s", e.Field(), e.Tag()))
		}
		return strings.Join(msgs, ", ")
	}
	return err.Error()
}

// CalculateAge returns age in full years based on the current date.
func CalculateAge(dob time.Time) int {
	return calculateAgeAt(dob, timeNow())
}

var timeNow = time.Now

func calculateAgeAt(dob, now time.Time) int {
	age := now.Year() - dob.Year()
	birthdayThisYear := time.Date(now.Year(), dob.Month(), dob.Day(), 0, 0, 0, 0, now.Location())
	if now.Before(birthdayThisYear) {
		age--
	}
	return age
}
