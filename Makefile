.PHONY: up down seed test

up:
	docker compose up --build

down:
	docker compose down

seed:
	bash scripts/seed.sh

test:
	cd api && go test ./...
	cd frontend && npm test -- --watch=false
