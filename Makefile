.PHONY: setup build run clean

setup:
	go mod tidy
	docker-compose build
	docker-compose up -d

up:
	docker-compose up -d

down:
	docker-compose down -v

build:
	go build -o build/server ./cmd/server

run:
	AUTH_URL="http://localhost:8080" \
	AUTH_PUBLIC_URL="http://localhost:8080" \
	AUTH_ADMIN_USER="admin" \
	AUTH_ADMIN_PASSWORD="admin" \
	AUTH_HUB_REALM="auth-hub" \
	PORT=3000 go run ./cmd/server/main.go

clean:
	rm -rf build/
	go clean
