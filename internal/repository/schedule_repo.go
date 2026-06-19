package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/mroif/apps2pay-cinema-backend/internal/model"
)

var (
	ErrScheduleNotFound = errors.New("show schedule not found")
	ErrMovieNotFound    = errors.New("movie not found")
	ErrScreenNotFound   = errors.New("screen not found")
	ErrInvalidRelation  = errors.New("screen does not belong to branch")
)

type ScheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) *ScheduleRepository {
	return &ScheduleRepository{pool: pool}
}

func (r *ScheduleRepository) List(ctx context.Context, limit, offset int) ([]model.ShowSchedule, int, error) {
	countQuery := `SELECT COUNT(*) FROM show_schedules`
	var total int
	if err := r.pool.QueryRow(ctx, countQuery).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count schedules: %w", err)
	}

	query := `
		SELECT
			ss.id, ss.movie_id, m.title,
			ss.branch_id, b.name,
			ss.screen_id, sc.name,
			ss.start_time, ss.end_time, ss.price, ss.status::text, ss.created_at, ss.updated_at
		FROM show_schedules ss
		JOIN movies m ON m.id = ss.movie_id
		JOIN branches b ON b.id = ss.branch_id
		JOIN screens sc ON sc.id = ss.screen_id
		ORDER BY ss.start_time ASC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.pool.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list schedules: %w", err)
	}
	defer rows.Close()

	schedules, err := scanSchedules(rows)
	if err != nil {
		return nil, 0, err
	}

	return schedules, total, nil
}

func (r *ScheduleRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.ShowSchedule, error) {
	query := `
		SELECT
			ss.id, ss.movie_id, m.title,
			ss.branch_id, b.name,
			ss.screen_id, sc.name,
			ss.start_time, ss.end_time, ss.price, ss.status::text, ss.created_at, ss.updated_at
		FROM show_schedules ss
		JOIN movies m ON m.id = ss.movie_id
		JOIN branches b ON b.id = ss.branch_id
		JOIN screens sc ON sc.id = ss.screen_id
		WHERE ss.id = $1
	`

	var schedule model.ShowSchedule
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&schedule.ID,
		&schedule.MovieID,
		&schedule.MovieName,
		&schedule.BranchID,
		&schedule.BranchName,
		&schedule.ScreenID,
		&schedule.ScreenName,
		&schedule.StartTime,
		&schedule.EndTime,
		&schedule.Price,
		&schedule.Status,
		&schedule.CreatedAt,
		&schedule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrScheduleNotFound
		}
		return nil, fmt.Errorf("get schedule: %w", err)
	}

	return &schedule, nil
}

func (r *ScheduleRepository) GetMovieDuration(ctx context.Context, movieID uuid.UUID) (int, error) {
	var duration int
	err := r.pool.QueryRow(ctx, `SELECT duration_min FROM movies WHERE id = $1 AND is_active = TRUE`, movieID).Scan(&duration)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrMovieNotFound
		}
		return 0, fmt.Errorf("get movie duration: %w", err)
	}
	return duration, nil
}

func (r *ScheduleRepository) ValidateScreenBranch(ctx context.Context, screenID, branchID uuid.UUID) error {
	var screenBranchID uuid.UUID
	err := r.pool.QueryRow(ctx, `SELECT branch_id FROM screens WHERE id = $1 AND is_active = TRUE`, screenID).Scan(&screenBranchID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrScreenNotFound
		}
		return fmt.Errorf("get screen branch: %w", err)
	}
	if screenBranchID != branchID {
		return ErrInvalidRelation
	}
	return nil
}

func (r *ScheduleRepository) Create(ctx context.Context, input model.CreateScheduleInput, endTime time.Time) (*model.ShowSchedule, error) {
	status := input.Status
	if status == "" {
		status = "scheduled"
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	insertQuery := `
		INSERT INTO show_schedules (movie_id, branch_id, screen_id, start_time, end_time, price, status)
		VALUES ($1, $2, $3, $4, $5, $6, $7::show_schedule_status)
		RETURNING id, movie_id, branch_id, screen_id, start_time, end_time, price, status::text, created_at, updated_at
	`

	var schedule model.ShowSchedule
	err = tx.QueryRow(ctx, insertQuery,
		input.MovieID,
		input.BranchID,
		input.ScreenID,
		input.StartTime,
		endTime,
		input.Price,
		status,
	).Scan(
		&schedule.ID,
		&schedule.MovieID,
		&schedule.BranchID,
		&schedule.ScreenID,
		&schedule.StartTime,
		&schedule.EndTime,
		&schedule.Price,
		&schedule.Status,
		&schedule.CreatedAt,
		&schedule.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("insert schedule: %w", err)
	}

	seatQuery := `
		INSERT INTO show_seats (show_schedule_id, seat_id, status)
		SELECT $1, s.id, 'available'::seat_status
		FROM seats s
		WHERE s.screen_id = $2 AND s.is_active = TRUE
	`
	if _, err := tx.Exec(ctx, seatQuery, schedule.ID, input.ScreenID); err != nil {
		return nil, fmt.Errorf("insert show seats: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return &schedule, nil
}

func (r *ScheduleRepository) Update(ctx context.Context, id uuid.UUID, input model.UpdateScheduleInput, endTime time.Time) (*model.ShowSchedule, error) {
	query := `
		UPDATE show_schedules
		SET movie_id = $2, branch_id = $3, screen_id = $4, start_time = $5, end_time = $6,
		    price = $7, status = $8::show_schedule_status, updated_at = NOW()
		WHERE id = $1
		RETURNING id, movie_id, branch_id, screen_id, start_time, end_time, price, status::text, created_at, updated_at
	`

	var schedule model.ShowSchedule
	err := r.pool.QueryRow(ctx, query,
		id,
		input.MovieID,
		input.BranchID,
		input.ScreenID,
		input.StartTime,
		endTime,
		input.Price,
		input.Status,
	).Scan(
		&schedule.ID,
		&schedule.MovieID,
		&schedule.BranchID,
		&schedule.ScreenID,
		&schedule.StartTime,
		&schedule.EndTime,
		&schedule.Price,
		&schedule.Status,
		&schedule.CreatedAt,
		&schedule.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrScheduleNotFound
		}
		return nil, fmt.Errorf("update schedule: %w", err)
	}

	return &schedule, nil
}

func (r *ScheduleRepository) Delete(ctx context.Context, id uuid.UUID) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM show_schedules WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete schedule: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrScheduleNotFound
	}
	return nil
}

func scanSchedules(rows pgx.Rows) ([]model.ShowSchedule, error) {
	var schedules []model.ShowSchedule
	for rows.Next() {
		var schedule model.ShowSchedule
		if err := rows.Scan(
			&schedule.ID,
			&schedule.MovieID,
			&schedule.MovieName,
			&schedule.BranchID,
			&schedule.BranchName,
			&schedule.ScreenID,
			&schedule.ScreenName,
			&schedule.StartTime,
			&schedule.EndTime,
			&schedule.Price,
			&schedule.Status,
			&schedule.CreatedAt,
			&schedule.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan schedule: %w", err)
		}
		schedules = append(schedules, schedule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate schedules: %w", err)
	}
	return schedules, nil
}
