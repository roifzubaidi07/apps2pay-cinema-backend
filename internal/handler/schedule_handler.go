package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/mroif/apps2pay-cinema-backend/internal/model"
	"github.com/mroif/apps2pay-cinema-backend/internal/repository"
	"github.com/mroif/apps2pay-cinema-backend/internal/service"
)

type ScheduleHandler struct {
	scheduleService *service.ScheduleService
}

func NewScheduleHandler(scheduleService *service.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{scheduleService: scheduleService}
}

func (h *ScheduleHandler) List(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	result, err := h.scheduleService.List(c.Request.Context(), page, limit)
	if err != nil {
		InternalError(c, "failed to list show schedules")
		return
	}

	Success(c, http.StatusOK, result)
}

func (h *ScheduleHandler) GetByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		BadRequest(c, "invalid schedule id")
		return
	}

	schedule, err := h.scheduleService.GetByID(c.Request.Context(), id)
	if err != nil {
		if errors.Is(err, repository.ErrScheduleNotFound) {
			NotFound(c, "show schedule not found")
			return
		}
		InternalError(c, "failed to get show schedule")
		return
	}

	Success(c, http.StatusOK, schedule)
}

func (h *ScheduleHandler) Create(c *gin.Context) {
	var input model.CreateScheduleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		BadRequest(c, err.Error())
		return
	}

	schedule, err := h.scheduleService.Create(c.Request.Context(), input)
	if err != nil {
		h.handleScheduleError(c, err)
		return
	}

	Success(c, http.StatusCreated, schedule)
}

func (h *ScheduleHandler) Update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		BadRequest(c, "invalid schedule id")
		return
	}

	var input model.UpdateScheduleInput
	if err := c.ShouldBindJSON(&input); err != nil {
		BadRequest(c, err.Error())
		return
	}

	schedule, err := h.scheduleService.Update(c.Request.Context(), id, input)
	if err != nil {
		h.handleScheduleError(c, err)
		return
	}

	Success(c, http.StatusOK, schedule)
}

func (h *ScheduleHandler) Delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		BadRequest(c, "invalid schedule id")
		return
	}

	if err := h.scheduleService.Delete(c.Request.Context(), id); err != nil {
		if errors.Is(err, repository.ErrScheduleNotFound) {
			NotFound(c, "show schedule not found")
			return
		}
		InternalError(c, "failed to delete show schedule")
		return
	}

	Success(c, http.StatusOK, gin.H{"message": "show schedule deleted"})
}

func (h *ScheduleHandler) handleScheduleError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, repository.ErrMovieNotFound):
		BadRequest(c, "movie not found")
	case errors.Is(err, repository.ErrScreenNotFound):
		BadRequest(c, "screen not found")
	case errors.Is(err, repository.ErrInvalidRelation):
		BadRequest(c, "screen does not belong to branch")
	case errors.Is(err, service.ErrInvalidScheduleStatus):
		BadRequest(c, err.Error())
	case errors.Is(err, repository.ErrScheduleNotFound):
		NotFound(c, "show schedule not found")
	default:
		InternalError(c, "failed to process show schedule")
	}
}
