package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"room-booking-service/config"
	v1 "room-booking-service/internal/controller/http/v1"
	"room-booking-service/internal/repo/pgdb"
	"room-booking-service/internal/service"
	"room-booking-service/pkg/hasher"
	jwtpkg "room-booking-service/pkg/jwt"
	"room-booking-service/pkg/mirotalk"
	"room-booking-service/pkg/postgres"
)

type testEnv struct {
	server   *httptest.Server
	postgres *postgres.Postgres
}

func setupTestEnv(t *testing.T) *testEnv {
	t.Helper()

	setDefaultEnv("POSTGRES_HOST", "localhost")
	setDefaultEnv("POSTGRES_PORT", "5432")
	setDefaultEnv("POSTGRES_DB", "room_booking")
	setDefaultEnv("POSTGRES_USER", "postgres")
	setDefaultEnv("POSTGRES_PASSWORD", "postgres")
	setDefaultEnv("POSTGRES_SSLMODE", "disable")
	setDefaultEnv("JWT_SECRET", "super-secret-for-local-dev")
	setDefaultEnv("JWT_TTL", "24h")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	pg, err := postgres.New(context.Background(), cfg.Postgres.DSN())
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}

	cleanupDB(t, pg)

	tokenManager := jwtpkg.NewManager(cfg.JWT.Secret, cfg.JWT.TTL)

	roomRepo := pgdb.NewRoomRepo(pg.Pool)
	scheduleRepo := pgdb.NewScheduleRepo(pg.Pool)
	slotRepo := pgdb.NewSlotRepo(pg.Pool)
	bookingRepo := pgdb.NewBookingRepo(pg.Pool)
	userRepo := pgdb.NewUserRepo(pg.Pool)

	authService := service.NewAuthService(tokenManager, userRepo, hasher.NewSHA1Hasher("123"))
	roomService := service.NewRoomService(roomRepo)
	scheduleService := service.NewScheduleService(roomRepo, scheduleRepo, slotRepo)
	slotService := service.NewSlotService(roomRepo, scheduleRepo, slotRepo)
	bookingService := service.NewBookingService(bookingRepo, slotRepo, mirotalk.NewClient())

	router := v1.NewRouter(
		v1.Handlers{
			Info:     v1.NewInfoHandler(),
			Auth:     v1.NewAuthHandler(authService),
			Room:     v1.NewRoomHandler(roomService),
			Schedule: v1.NewScheduleHandler(scheduleService),
			Slot:     v1.NewSlotHandler(slotService),
			Booking:  v1.NewBookingHandler(bookingService),
		},
		v1.Middlewares{
			Auth: v1.NewAuthMiddleware(tokenManager),
		},
	)

	server := httptest.NewServer(router)

	t.Cleanup(func() {
		server.Close()
		pg.Close()
	})

	return &testEnv{
		server:   server,
		postgres: pg,
	}
}

func cleanupDB(t *testing.T, pg *postgres.Postgres) {
	t.Helper()

	const query = `
		truncate table bookings, slots, schedules, rooms restart identity cascade;
		insert into users (id, email, role)
		values
			('11111111-1111-1111-1111-111111111111', 'admin@dummy.local', 'admin'),
			('22222222-2222-2222-2222-222222222222', 'user@dummy.local', 'user')
		on conflict (id) do nothing;
	`

	if _, err := pg.Pool.Exec(context.Background(), query); err != nil {
		t.Fatalf("cleanup db: %v", err)
	}
}

func setDefaultEnv(key, value string) {
	if os.Getenv(key) == "" {
		_ = os.Setenv(key, value)
	}
}

func postJSON(t *testing.T, client *http.Client, url string, token string, body any) (*http.Response, []byte) {
	t.Helper()

	var payload []byte
	var err error

	if body != nil {
		payload, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
	}

	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}

	respBody, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return resp, respBody
}

func getJSON(t *testing.T, client *http.Client, url string, token string) (*http.Response, []byte) {
	t.Helper()

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("do request: %v", err)
	}

	respBody, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read body: %v", err)
	}

	return resp, respBody
}

func nextDayString() string {
	return time.Now().UTC().AddDate(0, 0, 1).Format("2006-01-02")
}
