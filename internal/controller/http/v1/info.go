package v1

import (
	"encoding/json"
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
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	_ = json.NewEncoder(w).Encode(infoResponse{
		Status: "ok",
	})
}
