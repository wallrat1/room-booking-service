package v1

import (
	"encoding/json"
	"net/http"
	"time"

	"room-booking-service/internal/entity"
	"room-booking-service/internal/service"
)

type RoomHandler struct {
	roomService service.RoomService
}

type createRoomRequest struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	Capacity    *int    `json:"capacity"`
}

type roomResponse struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description,omitempty"`
	Capacity    *int    `json:"capacity,omitempty"`
	CreatedAt   *string `json:"createdAt,omitempty"`
}

type roomEnvelope struct {
	Room roomResponse `json:"room"`
}

type roomsEnvelope struct {
	Rooms []roomResponse `json:"rooms"`
}

func NewRoomHandler(roomService service.RoomService) *RoomHandler {
	return &RoomHandler{
		roomService: roomService,
	}
}

// ListRooms godoc
// @Summary Список переговорок
// @Description Возвращает список всех переговорок
// @Tags Rooms
// @Produce json
// @Security BearerAuth
// @Success 200 {object} roomsEnvelope
// @Failure 401 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /rooms/list [get]
func (h *RoomHandler) ListRooms(w http.ResponseWriter, r *http.Request) {

	rooms, err := h.roomService.ListRooms(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}

	resp := make([]roomResponse, 0, len(rooms))
	for _, room := range rooms {
		resp = append(resp, mapRoom(room))
	}

	writeJSON(w, http.StatusOK, roomsEnvelope{
		Rooms: resp,
	})
}

// CreateRoom godoc
// @Summary Создать переговорку
// @Description Создание переговорки доступно только роли admin
// @Tags Rooms
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param request body createRoomRequest true "Данные переговорки"
// @Success 201 {object} roomEnvelope
// @Failure 400 {object} apiErrorEnvelope
// @Failure 401 {object} apiErrorEnvelope
// @Failure 403 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /rooms/create [post]
func (h *RoomHandler) CreateRoom(w http.ResponseWriter, r *http.Request) {
	claims, ok := getAuthClaims(r.Context())
	if !ok {
		writeServiceError(w, service.ErrUnauthorized)
		return
	}

	var req createRoomRequest

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		writeServiceError(w, service.ErrInvalidRequest)
		return
	}

	room, err := h.roomService.CreateRoom(r.Context(), service.CreateRoomInput{
		Name:        req.Name,
		Description: req.Description,
		Capacity:    req.Capacity,
		ActorRole:   entity.UserRole(claims.Role),
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, roomEnvelope{
		Room: mapRoom(room),
	})
}

func mapRoom(room entity.Room) roomResponse {
	var createdAt *string
	if room.CreatedAt != nil {
		value := room.CreatedAt.UTC().Format(time.RFC3339)
		createdAt = &value
	}

	return roomResponse{
		ID:          room.ID,
		Name:        room.Name,
		Description: room.Description,
		Capacity:    room.Capacity,
		CreatedAt:   createdAt,
	}
}
