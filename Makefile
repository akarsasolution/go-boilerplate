ifneq (,$(wildcard ./.env))
    include .env
    export
endif

.PHONY: 
	dev build run db-up db-down sqlc migrate-up migrate-down make-migration

dev:
	air

db-up:
	docker-compose up -d

db-down:
	docker-compose down

sqlc:
	sqlc generate

build:
	go build -o bin/api cmd/api/main.go

run: build
	./bin/api

migrate-up:
	migrate -path db/migration -database "$(DB_SOURCE)" -verbose up

migrate-down:
	migrate -path db/migration -database "$(DB_SOURCE)" -verbose down

make-migration:
	migrate create -ext sql -dir db/migration $(name)