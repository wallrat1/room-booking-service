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
	"room-booking-service/pkg/httpserver"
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

	infoHandler := v1.NewInfoHandler()

	router := v1.NewRouter(v1.Handlers{
		Info: infoHandler,
	})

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
