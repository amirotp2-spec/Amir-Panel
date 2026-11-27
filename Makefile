.PHONY: backend frontend build test vet clean docker

backend:
	cd backend && go build -o amir-panel ./cmd/amir-panel

frontend:
	cd frontend && npm install --no-audit --no-fund && npm run build

build: backend frontend

test:
	cd backend && go test ./...
	cd frontend && npx vitest run

vet:
	cd backend && go vet ./...

fmt:
	cd backend && gofmt -w .

clean:
	rm -f backend/amir-panel
	rm -rf frontend/dist

docker:
	docker compose build

run: backend
	cd backend && AP_DATA_DIR=./data AP_WEB_DIR=../frontend/dist AP_XRAY_MANAGE=child ./amir-panel
