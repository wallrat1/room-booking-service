package v1

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

type Handlers struct {
	Info     *InfoHandler
	Auth     *AuthHandler
	Room     *RoomHandler
	Schedule *ScheduleHandler
	Slot     *SlotHandler
	Booking  *BookingHandler
}

type Middlewares struct {
	Auth *AuthMiddleware
}

func NewRouter(handlers Handlers, middlewares Middlewares) http.Handler {
	r := chi.NewRouter()
	r.Get("/swagger/*", httpSwagger.Handler(httpSwagger.URL("http://localhost:8080/swagger/doc.json")))
	r.Get("/_info", handlers.Info.GetInfo)
	r.Post("/dummyLogin", handlers.Auth.DummyLogin)
	r.Post("/login", handlers.Auth.Login)
	r.Post("/register", handlers.Auth.Register)

	r.Group(func(r chi.Router) {
		r.Use(middlewares.Auth.RequireAuth)

		r.Get("/rooms/list", handlers.Room.ListRooms)
		r.Post("/rooms/create", handlers.Room.CreateRoom)
		r.Post("/rooms/{roomId}/schedule/create", handlers.Schedule.CreateSchedule)
		r.Get("/rooms/{roomId}/slots/list", handlers.Slot.ListAvailableSlots)

		r.Post("/bookings/create", handlers.Booking.CreateBooking)
		r.Get("/bookings/my", handlers.Booking.ListMyBookings)
		r.Post("/bookings/{bookingId}/cancel", handlers.Booking.CancelBooking)
		r.Get("/bookings/list", handlers.Booking.ListBookings)
	})

	return r
}
