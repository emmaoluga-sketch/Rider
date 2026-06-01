export

run :
	go build -o main cmd/main.go
	./main

include .env

migrate-up:
	goose -dir db/migrations postgres "$(DB_URL)" up

migrate-down:
	goose -dir db/migrations postgres "$(DB_URL)" down

migration:
	goose -dir db/migrations create $(name) sql