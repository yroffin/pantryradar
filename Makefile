.PHONY: setup build run demo dev dev-server dev-front dev-web check check-go check-web

AIR = go run github.com/air-verse/air@v1.68.0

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

dev: ## demo data on http://localhost:5173, reloaded on each change (web and Go)
	go build -o bin/placard .
	rm -rf demo_data
	./bin/placard demo --dir demo_data
	$(MAKE) --no-print-directory -j2 dev-server dev-front

dev-server: # part of `make dev`
	DEMO=1 ALLOWED_EMAILS=demo@example.com OIDC_CLIENT_ID= $(AIR) -c .air.toml

dev-front: # part of `make dev`; keeps the demo password on screen
	cd web && npm run dev -- --clearScreen false

dev-web: ## hot reload on http://localhost:5173, next to `make run` or `make demo`
	cd web && npm run dev

check: check-go check-web

check-go:
	@test -z "$$(gofmt -l main.go internal migrations web/embed.go)" || { gofmt -l main.go internal migrations web/embed.go; exit 1; }
	go vet ./...
	go test ./...

check-web:
	cd web && npm run check
