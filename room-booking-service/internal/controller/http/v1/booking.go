package v1

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/service"
)

type BookingHandler struct {
	bookingService service.BookingService
}

type createBookingRequest struct {
	SlotID               string `json:"slotId"`
	CreateConferenceLink bool   `json:"createConferenceLink"`
}

type bookingResponse struct {
	ID             string  `json:"id"`
	SlotID         string  `json:"slotId"`
	UserID         string  `json:"userId"`
	Status         string  `json:"status"`
	ConferenceLink *string `json:"conferenceLink,omitempty"`
	CreatedAt      *string `json:"createdAt,omitempty"`
}

type bookingEnvelope struct {
	Booking bookingResponse `json:"booking"`
}

type bookingsEnvelope struct {
	Bookings []bookingResponse `json:"bookings"`
}

type bookingsListEnvelope struct {
	Bookings   []bookingResponse `json:"bookings"`
	Pagination paginationResp    `json:"pagination"`
}

type paginationResp struct {
	Page     int `json:"page"`
	PageSize int `json:"pageSize"`
	Total    int `json:"total"`
}

func NewBookingHandler(bookingService service.BookingService) *BookingHandler {
	return &BookingHandler{
		bookingService: bookingService,
	}
}

// CreateBooking godoc
// @Summary Создать бронь на слот
// @Description Создаёт бронь на указанный слот. Доступно только пользователю user
// @Tags Bookings
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body createBookingRequest true "Данные бронирования"
// @Success 201 {object} bookingEnvelope
// @Failure 400 {object} apiErrorEnvelope
// @Failure 401 {object} apiErrorEnvelope
// @Failure 403 {object} apiErrorEnvelope
// @Failure 404 {object} apiErrorEnvelope
// @Failure 409 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /bookings/create [post]
func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	claims, ok := getAuthClaims(r.Context())
	if !ok {
		writeServiceError(w, service.ErrUnauthorized)
		return
	}

	var req createBookingRequest

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	if _, err := uuid.Parse(req.SlotID); err != nil {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	booking, err := h.bookingService.CreateBooking(r.Context(), service.CreateBookingInput{
		SlotID:               req.SlotID,
		ActorUserID:          claims.UserID,
		ActorRole:            entity.UserRole(claims.Role),
		CreateConferenceLink: req.CreateConferenceLink,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, bookingEnvelope{
		Booking: mapBooking(booking),
	})
}

// ListMyBookings godoc
// @Summary Список будущих броней текущего пользователя
// @Description Возвращает будущие брони текущего пользователя
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} bookingsEnvelope
// @Failure 401 {object} apiErrorEnvelope
// @Failure 403 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /bookings/my [get]
func (h *BookingHandler) ListMyBookings(w http.ResponseWriter, r *http.Request) {
	claims, ok := getAuthClaims(r.Context())
	if !ok {
		writeServiceError(w, service.ErrUnauthorized)
		return
	}

	bookings, err := h.bookingService.ListMyBookings(
		r.Context(),
		claims.UserID,
		entity.UserRole(claims.Role),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	resp := make([]bookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		resp = append(resp, mapBooking(booking))
	}

	writeJSON(w, http.StatusOK, bookingsEnvelope{
		Bookings: resp,
	})
}

// ListMyBookings godoc
// @Summary Список будущих броней текущего пользователя
// @Description Возвращает будущие брони текущего пользователя
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Success 200 {object} bookingsEnvelope
// @Failure 401 {object} apiErrorEnvelope
// @Failure 403 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /bookings/my [get]
func (h *BookingHandler) CancelBooking(w http.ResponseWriter, r *http.Request) {
	claims, ok := getAuthClaims(r.Context())
	if !ok {
		writeServiceError(w, service.ErrUnauthorized)
		return
	}

	bookingID := chi.URLParam(r, "bookingId")
	if bookingID == "" {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	if _, err := uuid.Parse(bookingID); err != nil {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	booking, err := h.bookingService.CancelBooking(
		r.Context(),
		bookingID,
		claims.UserID,
		entity.UserRole(claims.Role),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, bookingEnvelope{
		Booking: mapBooking(booking),
	})
}

// ListBookings godoc
// @Summary Список всех броней
// @Description Возвращает все брони с пагинацией. Доступно только admin
// @Tags Bookings
// @Produce json
// @Security BearerAuth
// @Param page query int false "Номер страницы"
// @Param pageSize query int false "Размер страницы"
// @Success 200 {object} bookingsListEnvelope
// @Failure 400 {object} apiErrorEnvelope
// @Failure 401 {object} apiErrorEnvelope
// @Failure 403 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /bookings/list [get]
func (h *BookingHandler) ListBookings(w http.ResponseWriter, r *http.Request) {
	claims, ok := getAuthClaims(r.Context())
	if !ok {
		writeServiceError(w, service.ErrUnauthorized)
		return
	}

	page := 1
	pageSize := 20

	if raw := r.URL.Query().Get("page"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			writeServiceError(w, service.ErrInvalidRequest)
			return
		}
		page = value
	}

	if raw := r.URL.Query().Get("pageSize"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			writeServiceError(w, service.ErrInvalidRequest)
			return
		}
		pageSize = value
	}

	bookings, total, err := h.bookingService.ListBookings(
		r.Context(),
		page,
		pageSize,
		entity.UserRole(claims.Role),
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	resp := make([]bookingResponse, 0, len(bookings))
	for _, booking := range bookings {
		resp = append(resp, mapBooking(booking))
	}

	writeJSON(w, http.StatusOK, bookingsListEnvelope{
		Bookings: resp,
		Pagination: paginationResp{
			Page:     page,
			PageSize: pageSize,
			Total:    total,
		},
	})
}

func mapBooking(booking entity.Booking) bookingResponse {
	var createdAt *string
	if booking.CreatedAt != nil {
		value := booking.CreatedAt.UTC().Format(time.RFC3339)
		createdAt = &value
	}

	return bookingResponse{
		ID:             booking.ID,
		SlotID:         booking.SlotID,
		UserID:         booking.UserID,
		Status:         string(booking.Status),
		ConferenceLink: booking.ConferenceLink,
		CreatedAt:      createdAt,
	}
}
