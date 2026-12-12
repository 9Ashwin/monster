SHELL := /usr/bin/env bash
GO ?= go
BIN_DIR := bin
SERVICES := monster-usercenter monster-sms monster-pump monster-nightwatch
BUILD_FLAGS := -trimpath -ldflags "-s -w"

.PHONY: all build test vet fmt fmt-check lint proto proto-check tidy check check-full clean

all: check build

## build: compile every service into ./bin
build: $(addprefix build-,$(SERVICES))

build-%:
	CGO_ENABLED=0 $(GO) build $(BUILD_FLAGS) -o $(BIN_DIR)/$* ./cmd/$*

## test: run all tests with the race detector
test:
	$(GO) test -race -count=1 ./...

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
check: fmt-check vet test

check-full: check lint proto-check

clean:
	rm -rf $(BIN_DIR)
