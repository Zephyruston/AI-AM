.PHONY: dev demo web-dev web-build test test-web test-e2e build fmt lint audit clean

demo:
	./scripts/demo.sh

dev:
	go run ./cmd/aiam

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build

test:
	go test ./...
	cd web && npm test

test-web:
	cd web && npm test

test-e2e:
	cd web && npm run test:e2e

build: web-build
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/aiam ./cmd/aiam

fmt:
	gofmt -w $(shell find . -name '*.go' -not -path './web/*')

lint:
	go vet ./...
	cd web && npm run lint

audit:
	cd web && npm audit

clean:
	rm -f bin/aiam aiam
	rm -r internal/web/dist/assets 2>/dev/null || true
