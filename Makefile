.PHONY: test tidy up down run

test:
	go test ./...

tidy:
	go mod tidy

up:          ## start Postgres + API in Docker
	docker compose up --build

down:
	docker compose down -v

run:         ## run the API locally against a Postgres on localhost:5432
	go run .
