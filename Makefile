# Dost build commands.
BIN := dost

.PHONY: build build-web run dev-api dev-web test clean

build: build-web
	go build -trimpath -ldflags="-s -w" -o $(BIN) ./cmd/dost

build-web:
	cd web && npm ci --no-audit --no-fund && npm run build

run: build
	./$(BIN)

# Local development: run both in two terminals, open http://localhost:5173
dev-api:
	DOST_DEV=1 DOST_DB=./data/dev.db go run ./cmd/dost

dev-web:
	cd web && npm run dev

test:
	go test ./internal/...

clean:
	rm -rf $(BIN) web/dist
