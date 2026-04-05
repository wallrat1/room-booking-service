package v1

import (
	"net/http"
)

type InfoHandler struct{}

type infoResponse struct {
	Status string `json:"status"`
}

func NewInfoHandler() *InfoHandler {
	return &InfoHandler{}
}

// GetInfo godoc
// @Summary Healthcheck
// @Description Проверка доступности сервиса
// @Tags Info
// @Produce json
// @Success 200 {object} map[string]string
// @Router /_info [get]
func (h *InfoHandler) GetInfo(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, infoResponse{
		Status: "ok",
	})
}
