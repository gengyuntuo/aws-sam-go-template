.PHONY: run test build swagger build-GinFunction build-SmsDownlinkHandlerFunction build-SmsUplinkHandlerFunction build-DlqHandlerFunction

run:
	go run ./cmd/server

test:
	go test ./...

build:
	go build -o bin/server ./cmd/server

swagger:
	go run github.com/swaggo/swag/cmd/swag@v1.16.6 init --generalInfo cmd/server/main.go --parseInternal --output docs

build-GinFunction:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o "$(ARTIFACTS_DIR)/bootstrap" ./cmd/server

build-SmsDownlinkHandlerFunction:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o "$(ARTIFACTS_DIR)/bootstrap" ./cmd/sms-downlink-handler

build-SmsUplinkHandlerFunction:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o "$(ARTIFACTS_DIR)/bootstrap" ./cmd/sms-uplink-handler

build-DlqHandlerFunction:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o "$(ARTIFACTS_DIR)/bootstrap" ./cmd/dlq-handler

install-hooks:
	lefthook install --force

hooks:
	lefthook run pre-commit
	lefthook run pre-push
