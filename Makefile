.PHONY: help up up-db up-backend rebuild logs down run setup-passwords musician-password-rotate admin-password-rotate

.DEFAULT_GOAL := help

help:
	@echo "Available commands:"
	@echo "  make up                         - Start the entire application"
	@echo "  make up-db                      - Start PostgreSQL and run database migrations"
	@echo "  make up-backend                 - Start the API, PostgreSQL and database migrations"
	@echo "  make rebuild                    - Rebuild application images and start the entire application"
	@echo "  make logs                       - Follow container logs"
	@echo "  make down                       - Stop and remove application containers"
	@echo "  make run                        - Run the Go backend locally"
	@echo "  make setup-passwords            - Set up initial passwords"
	@echo "  make musician-password-rotate   - Rotate the musician password"
	@echo "  make admin-password-rotate      - Rotate the admin password"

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
setup-passwords:
	bash scripts/setup-passwords.sh
musician-password-rotate:
	bash scripts/rotate-password.sh musician
admin-password-rotate:
	bash scripts/rotate-password.sh admin