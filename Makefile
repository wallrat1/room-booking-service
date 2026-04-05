.PHONY: up down build run fmt

up:
	docker compose up --build

down:
	docker compose down -v

build:
	go build ./...

run:
	go run ./cmd/app

mocks:
	mkdir -p room-booking-service/internal/mocks
	mockgen -source=room-booking-service/internal/repo/repo.go -destination=room-booking-service/internal/mocks/mock_repo.go -package=mocks
lint:
	cd room-booking-service && golangci-lint run ./...

lint-fix:
	cd room-booking-service && golangci-lint run ./... --fix

fmt:
	golangci-lint fmt