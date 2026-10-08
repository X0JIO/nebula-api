APP=nebula-api

.PHONY: run build admin-install admin-build tidy fmt test smoke up down logs prod-up prod-down prod-logs

run:
	go run ./cmd/api

build:
	go build -o bin/$(APP) ./cmd/api

admin-install:
	powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/admin-build.ps1 -InstallOnly

admin-build:
	powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/admin-build.ps1

tidy:
	go mod tidy

fmt:
	go fmt ./...

test:
	go test ./...

smoke:
	powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/smoke.ps1

smoke-vpn:
	powershell.exe -NoProfile -ExecutionPolicy Bypass -File scripts/smoke-vpn.ps1

up:
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f

prod-up:
	docker compose --env-file .env.production -f docker-compose.prod.yml up -d --build

prod-down:
	docker compose --env-file .env.production -f docker-compose.prod.yml down

prod-logs:
	docker compose --env-file .env.production -f docker-compose.prod.yml logs -f

DB_URL=postgres://nebula:nebula@localhost:5432/nebula?sslmode=disable


migrate-up:
	goose -dir migrations postgres "$(DB_URL)" up


migrate-down:
	goose -dir migrations postgres "$(DB_URL)" down


migrate-status:
	goose -dir migrations postgres "$(DB_URL)" status

sqlc:
	sqlc generate
