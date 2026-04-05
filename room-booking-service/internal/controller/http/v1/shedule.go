package v1

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/service"
)

type ScheduleHandler struct {
	scheduleService service.ScheduleService
}

type createScheduleRequest struct {
	RoomID     *string `json:"roomId,omitempty"`
	DaysOfWeek []int   `json:"daysOfWeek"`
	StartTime  string  `json:"startTime"`
	EndTime    string  `json:"endTime"`
}

type scheduleResponse struct {
	ID         string  `json:"id,omitempty"`
	RoomID     string  `json:"roomId"`
	DaysOfWeek []int   `json:"daysOfWeek"`
	StartTime  string  `json:"startTime"`
	EndTime    string  `json:"endTime"`
	CreatedAt  *string `json:"createdAt,omitempty"`
}

type scheduleEnvelope struct {
	Schedule scheduleResponse `json:"schedule"`
}

func NewScheduleHandler(scheduleService service.ScheduleService) *ScheduleHandler {
	return &ScheduleHandler{
		scheduleService: scheduleService,
	}
}

// CreateSchedule godoc
// @Summary Создать расписание переговорки
// @Description Создаёт расписание переговорки и стартовое окно слотов
// @Tags Schedules
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "ID переговорки"
// @Param request body createScheduleRequest true "Данные расписания"
// @Success 201 {object} scheduleEnvelope
// @Failure 400 {object} apiErrorEnvelope
// @Failure 401 {object} apiErrorEnvelope
// @Failure 403 {object} apiErrorEnvelope
// @Failure 404 {object} apiErrorEnvelope
// @Failure 409 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /rooms/{roomId}/schedule/create [post]
func (h *ScheduleHandler) CreateSchedule(w http.ResponseWriter, r *http.Request) {
	claims, ok := getAuthClaims(r.Context())
	if !ok {
		writeServiceError(w, service.ErrUnauthorized)
		return
	}

	roomID := chi.URLParam(r, "roomId")
	if roomID == "" {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	if _, err := uuid.Parse(roomID); err != nil {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	var req createScheduleRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	if req.RoomID != nil {
		if _, err := uuid.Parse(*req.RoomID); err != nil {
			writeServiceError(w, service.ErrInvalidRequest)
			return
		}
		if *req.RoomID != roomID {
			writeServiceError(w, service.ErrInvalidRequest)
			return
		}
	}

	schedule, err := h.scheduleService.CreateSchedule(r.Context(), service.CreateScheduleInput{
		RoomID:     roomID,
		DaysOfWeek: req.DaysOfWeek,
		StartTime:  req.StartTime,
		EndTime:    req.EndTime,
		ActorRole:  entity.UserRole(claims.Role),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, scheduleEnvelope{
		Schedule: mapSchedule(schedule),
	})
}

func mapSchedule(schedule entity.Schedule) scheduleResponse {
	var createdAt *string
	if schedule.CreatedAt != nil {
		value := schedule.CreatedAt.UTC().Format(time.RFC3339)
		createdAt = &value
	}

	return scheduleResponse{
		ID:         schedule.ID,
		RoomID:     schedule.RoomID,
		DaysOfWeek: schedule.DaysOfWeek,
		StartTime:  schedule.StartTime,
		EndTime:    schedule.EndTime,
		CreatedAt:  createdAt,
	}
}
