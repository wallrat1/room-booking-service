package v1

import (
	"encoding/json"

	"net/http"

	"room-booking-service/internal/service"
)

type AuthHandler struct {
	authService service.AuthService
}

type dummyLoginRequest struct {
	Role string `json:"role"`
}
type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}
type RegisterResponse struct {
	Id        string `json:"id"`
	Email     string `json:"email"`
	Role      string `json:"role"`
	CreatedAt string `json:"createdAt"`
}
type RegisterRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Role     string `json:"role"`
}

type tokenResponse struct {
	Token string `json:"token"`
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
	}
}

// DummyLogin godoc
// @Summary Получить тестовый JWT по роли
// @Description Выдаёт тестовый JWT для роли admin или user
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body dummyLoginRequest true "Роль пользователя"
// @Success 200 {object} tokenResponse
// @Failure 400 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /dummyLogin [post]
func (h *AuthHandler) DummyLogin(w http.ResponseWriter, r *http.Request) {
	var req dummyLoginRequest

	decoder := json.NewDecoder(r.Body)

	if err := decoder.Decode(&req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
		return
	}

	token, err := h.authService.DummyLogin(r.Context(), req.Role)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, tokenResponse{
		Token: token,
	})
}

// Login godoc
// @Summary Авторизация по email и паролю
// @Description Возвращает JWT при успешной аутентификации
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body LoginRequest true "Данные авторизации"
// @Success 200 {object} tokenResponse
// @Failure 400 {object} apiErrorEnvelope
// @Failure 401 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /login [post]
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
		return
	}
	token, err := h.authService.Login(r.Context(), service.LoginInput{
		Email:   req.Email,
		Passwod: req.Password,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, tokenResponse{
		Token: token,
	})

}

// Register godoc
// @Summary Регистрация пользователя
// @Description Создаёт нового пользователя по email, паролю и роли
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body RegisterRequest true "Данные регистрации"
// @Success 201 {object} RegisterResponse
// @Failure 400 {object} apiErrorEnvelope
// @Failure 500 {object} apiErrorEnvelope
// @Router /register [post]
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req RegisterRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		writeAPIError(w, http.StatusBadRequest, "INVALID_REQUEST", "invalid request")
		return
	}
	user, err := h.authService.Register(r.Context(), service.RegisterInput{
		Email:   req.Email,
		Passwod: req.Password,
		Role:    req.Role,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, RegisterResponse{
		Id:        user.ID,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05.000Z"),
	})

}
