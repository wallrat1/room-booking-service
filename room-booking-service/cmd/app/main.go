// @title Room Booking Service
// @version 1.0
// @description Сервис бронирования переговорок
// @BasePath /
// @schemes http
// @host localhost:8080

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer <token>
package main

import (
	"context"
	"log"
	"room-booking-service/config"
	_ "room-booking-service/docs"
	"room-booking-service/internal/app"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	application, err := app.New(context.Background(), cfg)
	if err != nil {
		log.Fatalf("create app: %v", err)
	}

	if err := application.Run(); err != nil {
		log.Fatalf("run app: %v", err)
	}
}
