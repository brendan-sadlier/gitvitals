BINARY  := gitvitals
PKG     := github.com/brendan-sadlier/gitvitals
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE    ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -s -w -X $(PKG)/internal/cli.version=$(VERSION) -X $(PKG)/internal/cli.commit=$(COMMIT) -X $(PKG)/internal/cli.date=$(DATE)

.PHONY: all pre-commit build test vet lint fmt tidy clean snapshot release-check

all: fmt vet lint test build

pre-commit: test vet lint fmt

build:
	go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) ./cmd/gitvitals

test:
	go test -race -count=1 ./...

vet:
	go vet ./...

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .
	golangci-lint fmt ./... || true

tidy:
	go mod tidy

clean:
	rm -rf bin/

snapshot:
	goreleaser release --snapshot --clean

release-check:
	goreleaser check