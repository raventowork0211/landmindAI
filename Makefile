sqlc-generate:
	sqlc generate -f db/sqlc.yaml
swagger:
	swag init -g cmd/app/main.go --parseDependency --parseInternal
migrate-up:
	migrate -database postgres://admin:admin123@localhost:5432/mydatabase?sslmode=disable -path db/migration up
migrate-down:
	migrate -database postgres://admin:admin123@localhost:5432/mydatabase?sslmode=disable -path db/migration down
up:
	docker-compose -f deploy/docker-compose.yml up -d
down:
	docker-compose -f deploy/docker-compose.yml down
.PHONY: sqlc-generate swagger migrate-up migrate-down up down
