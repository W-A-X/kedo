# Makefile for kedo
#
# Common development tasks are handled here. The final cross-compilation and
# packaging step is intentionally delegated to build.sh, which remains the
# single source of truth for release builds.

APP ?= kedo
GO ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w
BUILD_DIR ?= build
DIST_DIR ?= dist
BINARY ?= $(APP)
PREFIX ?= /usr/local
PLATFORMS ?=

.PHONY: all build run test test-cover vet fmt tidy clean install release package help

all: build ## Build the local binary

build: ## Build the local binary
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

run: build ## Build and run with ARGS (e.g. make run ARGS="-h")
	./$(BINARY) $(ARGS)

test: ## Run all tests
	$(GO) test ./...

test-cover: ## Run tests with coverage report
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format Go source
	$(GO) fmt ./...

tidy: ## Tidy module dependencies
	$(GO) mod tidy

clean: ## Remove local build artifacts
	rm -f $(BINARY) coverage.out coverage.html
	rm -rf $(BUILD_DIR) $(DIST_DIR)

install: build ## Install the binary to PREFIX/bin
	install -d $(PREFIX)/bin
	install -m 0755 $(BINARY) $(PREFIX)/bin/$(BINARY)

release package: ## Cross-compile and package via build.sh (pass PLATFORMS="linux/amd64 ...")
	./build.sh $(PLATFORMS)

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "Usage: make <target>\n\nTargets:\n"} /^[a-zA-Z_-]+:.*##/ { printf "  %-12s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help