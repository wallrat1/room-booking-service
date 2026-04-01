package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type Handlers struct {
	Info *InfoHandler
}

func NewRouter(handlers Handlers) http.Handler {
	r := chi.NewRouter()

	r.Get("/_info", handlers.Info.GetInfo)

	return r
}
