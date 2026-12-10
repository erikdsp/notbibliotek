up:
	docker compose up -d
down:
	docker compose down
run:
	go run ./backend/cmd/api
password:
	go run ./backend/cmd/hashpassword