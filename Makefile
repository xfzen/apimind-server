VERSION ?= 0.1.0-dev
COMMIT ?= $(shell git rev-parse HEAD)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS = -X apimind/internal/buildinfo.Version=$(VERSION) -X apimind/internal/buildinfo.Commit=$(COMMIT) -X apimind/internal/buildinfo.BuildTime=$(BUILD_TIME)

.PHONY: generate test build container-smoke verify

generate:
	./scripts/gencontracts.sh

test:
	go test ./...

build:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=$$(go env GOARCH) go build -trimpath -ldflags "$(LDFLAGS)" -o dist/apimind-server ./api

container-smoke: build
	./scripts/container-smoke.sh

verify:
	./scripts/verify.sh
