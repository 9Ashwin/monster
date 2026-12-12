SHELL := /usr/bin/env bash
GO ?= go
BIN_DIR := bin
SERVICES := monster-usercenter monster-sms monster-pump monster-nightwatch
BUILD_FLAGS := -trimpath -ldflags "-s -w"

# OrbStack keeps the Docker socket outside /var/run; testcontainers needs both
# variables to reach it. Docker Desktop/colima users need no override.
ORBSTACK_SOCK := $(HOME)/.orbstack/run/docker.sock
ifeq ($(shell test -S $(ORBSTACK_SOCK) && echo yes),yes)
TESTCONTAINERS_ENV := DOCKER_HOST=unix://$(ORBSTACK_SOCK) TESTCONTAINERS_DOCKER_SOCKET_OVERRIDE=/var/run/docker.sock
endif

.PHONY: all build test test-integration bench vet fmt fmt-check lint proto proto-check tidy check check-full clean sanitize up down ps logs helm-lint k8s-template

all: check build

## build: compile every service into ./bin
build: $(addprefix build-,$(SERVICES))

build-%:
	CGO_ENABLED=0 $(GO) build $(BUILD_FLAGS) -o $(BIN_DIR)/$* ./cmd/$*

## test: run all tests with the race detector
test:
	$(GO) test -race -count=1 ./...

## test-integration: run tests that need Docker (MySQL/Redis via testcontainers)
test-integration:
	$(TESTCONTAINERS_ENV) $(GO) test -tags=integration -count=1 ./...

## bench: run the micro-benchmarks used in the README
bench:
	$(GO) test -run='^$$' -bench=. -benchmem ./internal/sms/checker ./pkg/token ./pkg/id

vet:
	$(GO) vet ./...

fmt:
	gofmt -s -w .

fmt-check:
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		echo "Unformatted files:"; echo "$$files"; exit 1; \
	fi

## lint: run golangci-lint (install: https://golangci-lint.run/usage/install/)
lint:
	golangci-lint run ./...

## proto: lint and regenerate protobuf code with buf
proto:
	buf lint
	buf generate

## proto-check: fail when generated code is out of date
proto-check:
	buf lint
	buf generate
	@if ! git diff --quiet -- pkg/api; then \
		echo "Generated protobuf code is stale; run 'make proto' and commit the result."; \
		git diff --stat -- pkg/api; exit 1; \
	fi

tidy:
	$(GO) mod tidy

## check: the local gate used by CI
check: fmt-check sanitize vet test

check-full: check lint proto-check

## sanitize: fail when internal business artifacts remain in tracked files
sanitize:
	./scripts/check-sanitization.sh

## up: build and start the whole stack (infra + every service)
up:
	docker compose up --build -d

down:
	docker compose down

ps:
	docker compose ps

logs:
	docker compose logs -f --tail=200

## helm-lint: validate the Kubernetes chart
helm-lint: helm-sync
	helm lint helm

## helm-sync: mirror SQL and dashboard files into the chart
helm-sync:
	./scripts/sync-helm-files.sh

## helm-sync-check: fail when the chart copies drift from configs/
helm-sync-check:
	@tmp=$$(mktemp -d); \
	trap 'rm -rf "$$tmp"' EXIT; \
	cp -R helm "$$tmp/helm"; \
	./scripts/sync-helm-files.sh; \
	diff -ru "$$tmp/helm/files" helm/files >/dev/null || { \
		echo "helm/files is stale; run 'make helm-sync' and commit the result."; \
		diff -ru "$$tmp/helm/files" helm/files; exit 1; \
	}

## k8s-template: render the chart for inspection
k8s-template: helm-sync
	helm template monster helm

clean:
	rm -rf $(BIN_DIR)
