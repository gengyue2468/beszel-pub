GO      ?= go
PNPM    ?= pnpm
BIN     ?= bin
GO_PKGS := ./cmd/... ./internal/...

.PHONY: help install dev dev-go build build-frontend build-go test test-go test-frontend \
        check check-frontend check-go lint format ci clean

help:
	@printf '%s\n' \
		'install   install frontend dependencies' \
		'dev       run frontend dev server' \
		'dev-go    run Go API server' \
		'build     build frontend and Go binary into $(BIN)/' \
		'test      run Go and frontend tests' \
		'check     format + type checks and go vet' \
		'lint      frontend ESLint' \
		'format    auto-format frontend and Go' \
		'ci        check + test + build' \
		'clean     remove build output'

install:
	cd frontend && $(PNPM) install --frozen-lockfile

dev:
	cd frontend && $(PNPM) dev

dev-go:
	$(GO) run ./cmd/beszel-api

build: build-frontend build-go

build-frontend:
	cd frontend && $(PNPM) build

build-go:
	mkdir -p $(BIN)
	CGO_ENABLED=0 $(GO) build -trimpath -o $(BIN)/beszel-api ./cmd/beszel-api

test: test-go test-frontend

test-go:
	$(GO) test -race $(GO_PKGS)

test-frontend:
	cd frontend && $(PNPM) test

check: check-frontend check-go

check-frontend:
	cd frontend && $(PNPM) exec prettier --check .
	cd frontend && $(PNPM) check

check-go:
	@files="$$(gofmt -l ./cmd ./internal)"; \
	if [ -n "$$files" ]; then echo "gofmt required:"; echo "$$files"; exit 1; fi
	$(GO) vet $(GO_PKGS)

lint:
	cd frontend && $(PNPM) exec eslint .

format:
	cd frontend && $(PNPM) format
	gofmt -w ./cmd ./internal

ci: check test build

clean:
	rm -rf $(BIN) frontend/build
