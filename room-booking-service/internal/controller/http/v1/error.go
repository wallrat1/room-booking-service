package v1

import (
	"encoding/json"
	"errors"
	"net/http"

	"room-booking-service/internal/service"
)

type apiErrorEnvelope struct {
	Error apiErrorBody `json:"error"`
}

type apiErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func writeAPIError(w http.ResponseWriter, status int, code string, message string) {
	writeJSON(w, status, apiErrorEnvelope{
		Error: apiErrorBody{
			Code:    code,
			Message: message,
		},
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidRequest):
		writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
	case errors.Is(err, service.ErrUnauthorized):
		writeAPIError(w, http.StatusUnauthorized, "UNAUTHORIZED", "unauthorized")
	case errors.Is(err, service.ErrForbidden):
		writeAPIError(w, http.StatusForbidden, "FORBIDDEN", "forbidden")
	case errors.Is(err, service.ErrRoomNotFound):
		writeAPIError(w, http.StatusNotFound, "ROOM_NOT_FOUND", "room not found")
	case errors.Is(err, service.ErrSlotNotFound):
		writeAPIError(w, http.StatusNotFound, "SLOT_NOT_FOUND", "slot not found")
	case errors.Is(err, service.ErrBookingNotFound):
		writeAPIError(w, http.StatusNotFound, "BOOKING_NOT_FOUND", "booking not found")
	case errors.Is(err, service.ErrSlotAlreadyTaken):
		writeAPIError(w, http.StatusConflict, "SLOT_ALREADY_BOOKED", "slot is already booked")
	case errors.Is(err, service.ErrScheduleExists):
		writeAPIError(w, http.StatusConflict, "SCHEDULE_EXISTS", "schedule for this room already exists and cannot be changed")
	case errors.Is(err, service.ErrEmailExists):
		writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "email already exists")
	case errors.Is(err, service.ErrInvalidCredentials):
		writeAPIError(w, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
	default:
		writeAPIError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
	}
}
