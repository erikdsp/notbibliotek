.PHONY: help up up-db up-backend rebuild down run password logs

.DEFAULT_GOAL := help

help:
	@echo "Available commands:"
	@echo "  make up          - Start the entire application"
	@echo "  make up-db       - Start PostgreSQL and run database migrations"
	@echo "  make up-backend  - Start the API, PostgreSQL and database migrations"
	@echo "  make rebuild     - Rebuild application images and start the entire application"
	@echo "  make logs        - Follow container logs"
	@echo "  make down        - Stop and remove application containers"
	@echo "  make run         - Run the Go backend locally"
	@echo "  make password    - Generate a password hash"

up:
	docker compose up -d
up-db:
	docker compose up -d postgres migrate
up-backend:
	docker compose up -d api
rebuild:
	docker compose up -d --build
logs:
	docker compose logs -f
down:
	docker compose down
run:
	go run ./backend/cmd/api
password:
	go run ./backend/cmd/hashpassword