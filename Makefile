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

.PHONY: build
build/linux:
	GOOS=linux CGO_ENABLED=0 GOARCH=amd64 go build -trimpath -a -v ./cmd/api/main.go

.PHONY: lint
lint: init/lint
	@echo 'Formatting code...'
	golangci-lint run -c .golangci.yml --timeout=5m -v

.PHONY: tidy
tidy:
	@echo 'Tidying and verifying module dependencies...'
	go mod tidy -compat=1.25.4
	go mod verify

.PHONY: init/lint  init/vulnCheck
init/lint:
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

.PHONY: init/vulnCheck
init/vulnCheck:
	go install golang.org/x/vuln/cmd/govulncheck@latest