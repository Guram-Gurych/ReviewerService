BINARY_NAME=reviewer-service
DOCKER_COMPOSE_FILE=docker-compose.yaml

.PHONY: all build run test clean lint docker-up docker-down

all: build test

build:
	go build -o bin/$(BINARY_NAME) ./cmd/main.go

test:
	go test -v ./...

lint:
	golangci-lint run

clean:
	go clean
	rm -f bin/$(BINARY_NAME)

up:
	docker-compose -f $(DOCKER_COMPOSE_FILE) up --build

down:
	docker-compose -f $(DOCKER_COMPOSE_FILE) down

logs:
	docker-compose -f $(DOCKER_COMPOSE_FILE) logs -f