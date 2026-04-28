.PHONY: up down proto migrate lint

up:
	docker compose up --build -d

down:
	docker compose down -v

proto:
	protoc \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		proto/link/link.proto \
		proto/user/user.proto \
		proto/stats/stats.proto

migrate-up:
	docker exec -i linkshort_postgres psql -U linkshort -d linkshort < db-service/migrations/001_init.up.sql

migrate-down:
	docker exec -i linkshort_postgres psql -U linkshort -d linkshort < db-service/migrations/001_init.down.sql

lint:
	golangci-lint run ./...

logs-api:
	docker compose logs -f api-service

logs-db:
	docker compose logs -f db-service

logs-consumer:
	docker compose logs -f click-consumer