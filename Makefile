.PHONY: web-build embed sqlc build migrate test test-integration tidy

web-build:
	cd web && npm ci && npm run build

embed:
	@if [ -d web/dist ]; then \
		rm -rf internal/api/dist && \
		mkdir -p internal/api/dist && \
		cp -r web/dist/* internal/api/dist/; \
	else \
		echo "web/dist not found — skipping embed (run make web-build first)"; \
	fi

sqlc:
	sqlc generate

build:
	go build -o bin/chorely ./cmd/chorely

migrate:
	go run ./cmd/chorely migrate

test:
	go test ./...

test-integration:
	go test -tags=integration ./...

tidy:
	go mod tidy
