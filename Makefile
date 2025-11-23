migrate-up:
	docker run -v $(PWD)/migrations:/migrations --network host migrate/migrate \
		-path=/migrations/ -database "postgresql://message_app_user:message_app_pass@localhost:5432/message?sslmode=disable" up

migrate-down:
	docker run -v $(PWD)/migrations:/migrations --network host migrate/migrate \
		-path=/migrations/ -database "postgresql://message_app_user:message_app_pass@localhost:5432/message?sslmode=disable" down

install-sqlc:
	@which sqlc > /dev/null || (echo "sqlc not found. Installing..." && go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest)

sqlc: install-sqlc
	sqlc generate

install-swag:
	@which swag > /dev/null || (echo "swag not found. Installing..." && go install github.com/swaggo/swag/cmd/swag@latest)

swagger: install-swag
	swag init -g cmd/api/main.go --output docs