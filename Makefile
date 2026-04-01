.PHONY: up down build run fmt

up:
	docker compose up --build

down:
	docker compose down -v

build:
	go build ./...

run:
	go run ./cmd/app

fmt:
	go fmt ./...