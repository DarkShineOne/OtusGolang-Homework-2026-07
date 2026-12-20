BIN := "./bin/calendar"
BIN_SCHEDULER := "./bin/calendar_scheduler"
BIN_SENDER := "./bin/calendar_sender"

GIT_HASH := $(shell git log --format="%h" -n 1)
LDFLAGS := -X main.release="develop" -X main.buildDate=$(shell date -u +%Y-%m-%dT%H:%M:%S) -X main.gitHash=$(GIT_HASH)

POSTGRES_USER ?= local
POSTGRES_PASSWORD ?= local
POSTGRES_DB ?= calendar
POSTGRES_PORT ?= 5432
POSTGRES_CONTAINER := postgres-calendar
POSTGRES_DSN ?= postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@127.0.0.1:$(POSTGRES_PORT)/$(POSTGRES_DB)?sslmode=disable
GOOSE_VERSION ?= v3.24.1
PROTOC_GEN_GO_VERSION ?= v1.36.6
PROTOC_GEN_GO_GRPC_VERSION ?= v1.5.1

#Rabbit
RABBIT_USER ?= rabbit
RABBIT_PASSWORD ?= password
RABBIT_PORT ?= 5672
RABBIT_PORT_UI ?= 15672
RABBIT_CONTAINER := rabbitmq

#Docker Compose
COMPOSE := docker compose -p calendar -f deployments/docker-compose.yaml
COMPOSE_INTEGRATION := docker compose -p calendar \
	-f deployments/docker-compose.yaml \
	-f deployments/docker-compose.integration.yaml


run-postgres:
	docker run -d --name $(POSTGRES_CONTAINER) \
		-e POSTGRES_USER=$(POSTGRES_USER) \
		-e POSTGRES_PASSWORD=$(POSTGRES_PASSWORD) \
		-e POSTGRES_DB=$(POSTGRES_DB) \
		-p $(POSTGRES_PORT):5432 \
		-v postgres-data:/var/lib/postgresql/data \
		postgres:latest

run-rabbit:
	docker run -d --name $(RABBIT_CONTAINER) \
		-p $(RABBIT_PORT):5672 \
		-p $(RABBIT_PORT_UI):15672 \
		-e RABBITMQ_DEFAULT_USER=$(RABBIT_USER) \
		-e RABBITMQ_DEFAULT_PASS=$(RABBIT_PASSWORD) \
		rabbitmq:management

migrate:
	go run github.com/pressly/goose/v3/cmd/goose@$(GOOSE_VERSION) -dir migrations postgres "$(POSTGRES_DSN)" up

generate: install-proto-deps
	go generate ./...

build: build-api build-scheduler build-sender

build-api:
	go build -v -o $(BIN) -ldflags "$(LDFLAGS)" ./cmd/calendar

build-scheduler:
	go build -v -o $(BIN_SCHEDULER) ./cmd/scheduler

build-sender:
	go build -v -o $(BIN_SENDER) ./cmd/sender

run: build
	$(BIN) --config ./configs/config.yaml

build-img:
	docker build \
		--build-arg=LDFLAGS="$(LDFLAGS)" \
		-t calendar:develop \
		-f build/calendar.Dockerfile .

build-images:
	docker build \
		--build-arg=LDFLAGS="$(LDFLAGS)" \
		-t calendar:develop \
		-f build/calendar.Dockerfile .
	docker build -t calendar_scheduler:develop -f build/scheduler.Dockerfile .
	docker build -t calendar_sender:develop -f build/sender.Dockerfile .

up:
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down --remove-orphans

# (GNU make при этом сам завершается с кодом 2).
integration-tests:
	$(COMPOSE_INTEGRATION) up -d --build || { $(COMPOSE_INTEGRATION) down -v --remove-orphans; exit 1; }; \
	$(COMPOSE_INTEGRATION) --profile integration run --rm --build integration-tests; status=$$?; \
	$(COMPOSE_INTEGRATION) down -v --remove-orphans; \
	exit $$status

version: build
	$(BIN) version

test:
	go test -race ./...

install-proto-deps:
	protoc-gen-go --version 2>/dev/null | grep -q ' $(PROTOC_GEN_GO_VERSION)$$' || go install google.golang.org/protobuf/cmd/protoc-gen-go@$(PROTOC_GEN_GO_VERSION)
	protoc-gen-go-grpc --version 2>/dev/null | grep -q ' $(subst v,,$(PROTOC_GEN_GO_GRPC_VERSION))$$' || go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@$(PROTOC_GEN_GO_GRPC_VERSION)

install-lint-deps:
	(which golangci-lint > /dev/null) || curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(shell go env GOPATH)/bin v1.63.4

lint: install-lint-deps
	golangci-lint run ./...

.PHONY: build build-api build-scheduler build-sender run build-img build-images up down integration-tests version test lint install-lint-deps install-proto-deps generate run-postgres run-rabbit migrate
