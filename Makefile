.PHONY: help up down logs setup-passwords musician-password-rotate admin-password-rotate

.DEFAULT_GOAL := help

PRODUCTION := $(shell sed -n 's/^PRODUCTION=//p' .env)
export PRODUCTION

help:
	@echo "Available commands:"
	@echo "  make up                                  - Start the entire application"
	@echo "  make down                                - Stop and remove application containers"
	@echo "  make logs                                - Follow container logs"
	@echo "  make musician-password-rotate            - Rotate the musician password"
	@echo "  make admin-password-rotate               - Rotate the admin password"
ifeq ($(PRODUCTION),true)
	@echo "  make setup-passwords APP_VERSION=X.X.X   - Set up initial passwords"
	@echo "  make deploy APP_VERSION=X.X.X            - Deploy an application release"
else
	@echo "  make setup-passwords                     - Set up initial passwords"
	@echo ""
	@echo "Development only:"
	@echo "  make rebuild                             - Rebuild application images and start the application"
	@echo "  make up-db                               - Start PostgreSQL and run database migrations"
	@echo "  make run                                 - Run the Go backend locally"
	@echo "  make release APP_VERSION=X.X.X           - Publish an application release"
endif

up:
	bash scripts/compose.sh up -d

down:
	bash scripts/compose.sh down

logs:
	bash scripts/compose.sh logs -f

musician-password-rotate:
	bash scripts/rotate-password.sh musician

admin-password-rotate:
	bash scripts/rotate-password.sh admin

ifeq ($(PRODUCTION),true)

.PHONY: deploy

setup-passwords:
	bash scripts/install-hashpassword.sh
	bash scripts/setup-passwords.sh
	chmod 640 secrets/musician_password_hash secrets/admin_password_hash
	sudo chgrp 10001 secrets/musician_password_hash secrets/admin_password_hash

deploy:
	flock -n .git/deploy.lock bash scripts/deploy.sh

else

.PHONY: rebuild up-db run build-hashpassword release

rebuild:
	bash scripts/compose.sh up -d --build

up-db:
	bash scripts/compose.sh up -d postgres migrate

run:
	go run ./backend/cmd/api

build-hashpassword:
	mkdir -p bin
	go build -o bin/hashpassword ./backend/cmd/hashpassword

setup-passwords musician-password-rotate admin-password-rotate: build-hashpassword

setup-passwords:
	bash scripts/setup-passwords.sh

release:
	bash scripts/release.sh

endif