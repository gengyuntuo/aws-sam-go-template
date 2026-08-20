.PHONY: run test build swagger build-GinFunction

run:
	go run ./cmd/server

test:
	go test ./...

build:
	go build -o bin/server ./cmd/server

swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --generalInfo cmd/server/main.go --parseInternal --output docs

build-GinFunction:
	GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -o "$(ARTIFACTS_DIR)/bootstrap" ./cmd/server

install-hooks:
	lefthook install --force

hooks:
	lefthook run pre-commit
	lefthook run pre-push
