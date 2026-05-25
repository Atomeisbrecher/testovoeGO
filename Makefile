# ==============================================================================
# Go migrate postgresql
version:
	goose -dir ./migrations postgres "user=user password=password host=localhost port=5432 dbname=app sslmode=disable" version

migrate_up:
	goose -dir ./migrations postgres "user=user password=password host=localhost port=5432 dbname=app sslmode=disable" up

migrate_down:
	goose -dir ./migrations postgres "user=user password=password host=localhost port=5432 dbname=app sslmode=disable" down

# ==============================================================================
# Docker compose commands

local:
	echo "Starting local environment"
	docker-compose -f docker-compose.yml up --build


# ==============================================================================
# Main

run:
	go run ./cmd/api/main.go

build:
	go build ./cmd/api/main.go

test-cover:
	go test -cover ./...

test:
	go test ./...

# ==============================================================================
