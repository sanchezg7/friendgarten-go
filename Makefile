.PHONY: migrate-up migrate-down

migrate-up:
	go run migrations/migrate.go -action up

migrate-down:
	go run migrations/migrate.go -action down