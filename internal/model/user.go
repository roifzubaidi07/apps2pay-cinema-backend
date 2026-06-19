package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `json:"id"`
	FullName     string    `json:"full_name"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"`
	Role         string    `json:"role"`
	IsActive     bool      `json:"is_active"`
}

type ShowSchedule struct {
	ID        uuid.UUID `json:"id"`
	MovieID   uuid.UUID `json:"movie_id"`
	BranchID  uuid.UUID `json:"branch_id"`
	ScreenID  uuid.UUID `json:"screen_id"`
	StartTime time.Time `json:"start_time"`
	EndTime   time.Time `json:"end_time"`
	Price     float64   `json:"price"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateScheduleInput struct {
	MovieID   uuid.UUID `json:"movie_id" binding:"required"`
	BranchID  uuid.UUID `json:"branch_id" binding:"required"`
	ScreenID  uuid.UUID `json:"screen_id" binding:"required"`
	StartTime time.Time `json:"start_time" binding:"required"`
	Price     float64   `json:"price" binding:"required,gte=0"`
	Status    string    `json:"status"`
}

type UpdateScheduleInput struct {
	MovieID   uuid.UUID `json:"movie_id" binding:"required"`
	BranchID  uuid.UUID `json:"branch_id" binding:"required"`
	ScreenID  uuid.UUID `json:"screen_id" binding:"required"`
	StartTime time.Time `json:"start_time" binding:"required"`
	Price     float64   `json:"price" binding:"required,gte=0"`
	Status    string    `json:"status" binding:"required"`
}
