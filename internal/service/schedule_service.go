package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/mroif/apps2pay-cinema-backend/internal/model"
	"github.com/mroif/apps2pay-cinema-backend/internal/repository"
)

var (
	ErrInvalidScheduleStatus = errors.New("invalid schedule status")
)

var validScheduleStatuses = map[string]struct{}{
	"scheduled":  {},
	"cancelled":  {},
	"completed":  {},
}

type ScheduleService struct {
	repo *repository.ScheduleRepository
}

func NewScheduleService(repo *repository.ScheduleRepository) *ScheduleService {
	return &ScheduleService{repo: repo}
}

type ListSchedulesResult struct {
	Items []model.ShowSchedule `json:"items"`
	Total int                  `json:"total"`
	Page  int                  `json:"page"`
	Limit int                  `json:"limit"`
}

func (s *ScheduleService) List(ctx context.Context, page, limit int) (*ListSchedulesResult, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}
	offset := (page - 1) * limit

	items, total, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, err
	}
	if items == nil {
		items = []model.ShowSchedule{}
	}

	return &ListSchedulesResult{
		Items: items,
		Total: total,
		Page:  page,
		Limit: limit,
	}, nil
}

func (s *ScheduleService) GetByID(ctx context.Context, id uuid.UUID) (*model.ShowSchedule, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *ScheduleService) Create(ctx context.Context, input model.CreateScheduleInput) (*model.ShowSchedule, error) {
	if err := validateScheduleStatus(input.Status, true); err != nil {
		return nil, err
	}
	if err := s.repo.ValidateScreenBranch(ctx, input.ScreenID, input.BranchID); err != nil {
		return nil, err
	}

	duration, err := s.repo.GetMovieDuration(ctx, input.MovieID)
	if err != nil {
		return nil, err
	}

	endTime := input.StartTime.Add(time.Duration(duration) * time.Minute)
	return s.repo.Create(ctx, input, endTime)
}

func (s *ScheduleService) Update(ctx context.Context, id uuid.UUID, input model.UpdateScheduleInput) (*model.ShowSchedule, error) {
	if err := validateScheduleStatus(input.Status, false); err != nil {
		return nil, err
	}
	if err := s.repo.ValidateScreenBranch(ctx, input.ScreenID, input.BranchID); err != nil {
		return nil, err
	}

	duration, err := s.repo.GetMovieDuration(ctx, input.MovieID)
	if err != nil {
		return nil, err
	}

	endTime := input.StartTime.Add(time.Duration(duration) * time.Minute)
	return s.repo.Update(ctx, id, input, endTime)
}

func (s *ScheduleService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func validateScheduleStatus(status string, allowEmpty bool) error {
	if status == "" {
		if allowEmpty {
			return nil
		}
		return ErrInvalidScheduleStatus
	}
	if _, ok := validScheduleStatuses[status]; !ok {
		return fmt.Errorf("%w: %s", ErrInvalidScheduleStatus, status)
	}
	return nil
}
