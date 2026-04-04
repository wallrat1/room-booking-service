package app

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"room-booking-service/config"
	v1 "room-booking-service/internal/controller/http/v1"
	"room-booking-service/internal/repo/pgdb"
	"room-booking-service/internal/service"
	"room-booking-service/pkg/hasher"
	"room-booking-service/pkg/httpserver"
	jwtpkg "room-booking-service/pkg/jwt"
	"room-booking-service/pkg/mirotalk"
	"room-booking-service/pkg/postgres"
)

type App struct {
	cfg        config.Config
	postgres   *postgres.Postgres
	httpServer *httpserver.Server
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	pg, err := postgres.New(ctx, cfg.Postgres.DSN())
	if err != nil {
		return nil, fmt.Errorf("init postgres: %w", err)
	}

	tokenManager := jwtpkg.NewManager(cfg.JWT.Secret, cfg.JWT.TTL)

	roomRepo := pgdb.NewRoomRepo(pg.Pool)
	scheduleRepo := pgdb.NewScheduleRepo(pg.Pool)
	slotRepo := pgdb.NewSlotRepo(pg.Pool)
	bookingRepo := pgdb.NewBookingRepo(pg.Pool)
	authRepo := pgdb.NewUserRepo(pg.Pool)

	authService := service.NewAuthService(tokenManager, authRepo, hasher.NewSHA1Hasher(cfg.Hasher.Salt))
	roomService := service.NewRoomService(roomRepo)
	scheduleService := service.NewScheduleService(roomRepo, scheduleRepo, slotRepo)
	slotService := service.NewSlotService(roomRepo, scheduleRepo, slotRepo)
	bookingService := service.NewBookingService(bookingRepo, slotRepo, mirotalk.NewClient())

	infoHandler := v1.NewInfoHandler()
	authHandler := v1.NewAuthHandler(authService)
	roomHandler := v1.NewRoomHandler(roomService)
	scheduleHandler := v1.NewScheduleHandler(scheduleService)
	slotHandler := v1.NewSlotHandler(slotService)
	bookingHandler := v1.NewBookingHandler(bookingService)
	authMiddleware := v1.NewAuthMiddleware(tokenManager)

	router := v1.NewRouter(
		v1.Handlers{
			Info:     infoHandler,
			Auth:     authHandler,
			Room:     roomHandler,
			Schedule: scheduleHandler,
			Slot:     slotHandler,
			Booking:  bookingHandler,
		},
		v1.Middlewares{
			Auth: authMiddleware,
		},
	)

	httpSrv := httpserver.New(router, httpserver.Config{
		Port:         cfg.HTTP.Port,
		ReadTimeout:  cfg.HTTP.ReadTimeout,
		WriteTimeout: cfg.HTTP.WriteTimeout,
	})

	return &App{
		cfg:        cfg,
		postgres:   pg,
		httpServer: httpSrv,
	}, nil
}

func (a *App) Run() error {
	errCh := make(chan error, 1)

	go func() {
		log.Printf("http server started on :%s", a.cfg.HTTP.Port)
		errCh <- a.httpServer.Run()
	}()

	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-stopCh:
		log.Printf("received shutdown signal: %s", sig.String())
	case err := <-errCh:
		if err != nil {
			a.postgres.Close()
			return err
		}
		a.postgres.Close()
		return nil
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), a.cfg.HTTP.ShutdownTimeout)
	defer cancel()

	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		a.postgres.Close()
		return fmt.Errorf("shutdown http server: %w", err)
	}

	a.postgres.Close()
	return nil
}
