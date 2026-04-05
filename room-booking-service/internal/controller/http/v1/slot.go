package v1

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/service"
)

type SlotHandler struct {
	slotService service.SlotService
}

type slotResponse struct {
	ID     string `json:"id"`
	RoomID string `json:"roomId"`
	Start  string `json:"start"`
	End    string `json:"end"`
}

type slotsEnvelope struct {
	Slots []slotResponse `json:"slots"`
}

func NewSlotHandler(slotService service.SlotService) *SlotHandler {
	return &SlotHandler{
		slotService: slotService,
	}
}

// ListAvailableSlots godoc
// @Summary Список свободных слотов по переговорке и дате
// @Description Возвращает доступные для бронирования слоты на указанную дату
// @Tags Slots
// @Produce json
// @Security BearerAuth
// @Param roomId path string true "ID переговорки"
// @Param date query string true "Дата в формате YYYY-MM-DD"
// @Success 200 {object} slotsEnvelope
// @Failure 400 {object} apiErrorEnvelope
// @Failure 401 {object} apiErrorEnvelope
// @Failure 404 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /rooms/{roomId}/slots/list [get]
func (h *SlotHandler) ListAvailableSlots(w http.ResponseWriter, r *http.Request) {
	_, ok := getAuthClaims(r.Context())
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

	rawDate := r.URL.Query().Get("date")
	if rawDate == "" {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	date, err := time.Parse("2006-01-02", rawDate)
	if err != nil {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	slots, err := h.slotService.ListAvailableSlots(r.Context(), roomID, date.UTC())
	if err != nil {
		writeServiceError(w, err)
		return
	}

	resp := make([]slotResponse, 0, len(slots))
	for _, slot := range slots {
		resp = append(resp, mapSlot(slot))
	}

	writeJSON(w, http.StatusOK, slotsEnvelope{
		Slots: resp,
	})
}

func mapSlot(slot entity.Slot) slotResponse {
	return slotResponse{
		ID:     slot.ID,
		RoomID: slot.RoomID,
		Start:  slot.StartAt.UTC().Format(time.RFC3339),
		End:    slot.EndAt.UTC().Format(time.RFC3339),
	}
}
