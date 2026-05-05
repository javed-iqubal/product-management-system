run-api:
	go run cmd/api/main.go

run-grpc:
	go run cmd/grpc/main.go

db:
	docker compose up -d