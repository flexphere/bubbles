MODULE := github.com/flexphere/bubbles

.DEFAULT_GOAL := all

.PHONY: all ci fmt fmt-check vet lint test test-race cover tidy tidy-check build run gif help

## all: format-check + vet + lint + test — local quality gate
all: fmt-check vet lint test

## ci: stricter gate (tidy-check + race)
ci: fmt-check tidy-check vet lint test-race

## fmt: format every Go source (gofmt, plus goimports when available)
fmt:
	gofmt -w .
	@command -v goimports >/dev/null && goimports -w -local $(MODULE) . || true

## fmt-check: fail if any file is not gofmt-clean
fmt-check:
	@bad="$$(gofmt -l .)"; \
	if [ -n "$$bad" ]; then echo "gofmt needed on:"; echo "$$bad"; echo "run 'make fmt'"; exit 1; fi

## vet: go vet
vet:
	go vet ./...

## lint: golangci-lint (v2). Skips gracefully when a v2 binary is absent; CI enforces it.
lint:
	@if command -v golangci-lint >/dev/null && golangci-lint version 2>&1 | grep -qE 'version v?2\.'; then \
		golangci-lint run; \
	else \
		echo ">> lint: golangci-lint v2 not found, skipping locally (CI enforces v2)"; \
	fi

## test: unit tests
test:
	go test ./...

## test-race: unit tests with the race detector
test-race:
	go test -race ./...

## cover: print total coverage
cover:
	@go test -coverprofile=coverage.out ./... >/dev/null && go tool cover -func=coverage.out | tail -1

## tidy: go mod tidy
tidy:
	go mod tidy

## tidy-check: fail if go.mod/go.sum is not tidy
tidy-check:
	@cp go.mod go.mod.bak; [ -f go.sum ] && cp go.sum go.sum.bak || true; \
	go mod tidy; \
	if ! diff -q go.mod go.mod.bak >/dev/null 2>&1; then \
		echo "go.mod not tidy; run 'make tidy'"; mv go.mod.bak go.mod; [ -f go.sum.bak ] && mv go.sum.bak go.sum || true; exit 1; \
	fi; \
	rm -f go.mod.bak go.sum.bak

## build: build the library and the demo
build:
	go build ./...

## run: run the demo
run:
	go run ./examples/demo

## gif: regenerate the per-component showcase GIFs (needs charmbracelet/vhs)
gif:
	@command -v vhs >/dev/null || { echo "vhs not found: brew install vhs"; exit 1; }
	vhs docs/textarea.tape
	vhs docs/textinput.tape
	vhs docs/keycaps.tape

## help: list targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'
