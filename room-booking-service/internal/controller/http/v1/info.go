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

func (h *InfoHandler) GetInfo(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, infoResponse{
		Status: "ok",
	})
}
