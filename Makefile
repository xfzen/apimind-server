.PHONY: generate test build container-smoke verify

generate:
	./scripts/gencontracts.sh

test:
	go test ./...

build:
	mkdir -p dist
	CGO_ENABLED=0 GOOS=linux GOARCH=$$(go env GOARCH) go build -trimpath -o dist/apimind-server ./api

container-smoke: build
	./scripts/container-smoke.sh

verify:
	./scripts/verify.sh
