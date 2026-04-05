BINARY_NAME := rates
CMD_PATH    := ./cmd/rates
BIN_DIR     := bin

export PATH := $(PATH):$(shell go env GOPATH)/bin

PROTO_SRC_DIR := api/proto
PROTO_OUT_DIR := pkg/pb

.PHONY: build test lint run docker-build proto-gen clean

build:
	go build -o $(BIN_DIR)/$(BINARY_NAME) $(CMD_PATH)

test:
	go test ./...

lint:
	golangci-lint run ./...

run:
	docker compose up --build

docker-build:
	docker build -t $(BINARY_NAME) .

proto-gen:
	protoc \
		--go_out=$(PROTO_OUT_DIR) \
		--go_opt=paths=source_relative \
		--go-grpc_out=$(PROTO_OUT_DIR) \
		--go-grpc_opt=paths=source_relative \
		-I $(PROTO_SRC_DIR) \
		$(PROTO_SRC_DIR)/rates/v1/rates.proto

clean:
	rm -rf $(BIN_DIR)
