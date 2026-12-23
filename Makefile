.PHONY: setup build run demo dev-web check check-go check-web

setup: ## once, after cloning
	go mod tidy
	cd web && npm ci

build: ## web app, then the binary that embeds it
	cd web && npm run build
	go build -o bin/placard .

run: build ## with the settings of .env
	set -a; . ./.env; set +a; ./bin/placard serve --http 127.0.0.1:8090

demo: build ## invented data, no sign-in provider nor mailbox
	rm -rf demo_data
	./bin/placard demo --dir demo_data
	DEMO=1 ALLOWED_EMAILS=demo@example.com ./bin/placard serve --dir demo_data --http 127.0.0.1:8090

dev-web: ## hot reload on http://localhost:5173, next to `make run` or `make demo`
	cd web && npm run dev

check: check-go check-web

check-go:
	@test -z "$$(gofmt -l main.go internal migrations web/embed.go)" || { gofmt -l main.go internal migrations web/embed.go; exit 1; }
	go vet ./...
	go test ./...

check-web:
	cd web && npm run check
