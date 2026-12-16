.PHONY: proto build test test-stress run-server run-client demo

TOOLS_DIR := $(abspath $(CURDIR)/../.tools)
ifneq ($(wildcard $(TOOLS_DIR)/go/bin),)
export GOROOT := $(TOOLS_DIR)/go
export GOPATH := $(TOOLS_DIR)/gopath
export PATH := $(TOOLS_DIR)/go/bin:$(TOOLS_DIR)/protoc/bin:$(TOOLS_DIR)/bin:$(PATH)
endif

proto:
	protoc --go_out=. --go_opt=module=leilao \
	       --go-grpc_out=. --go-grpc_opt=module=leilao proto/leilao.proto

build: proto
	go mod tidy
	mkdir -p bin
	go build -o bin/servidor ./cmd/server
	go build -o bin/cliente  ./cmd/client

test: proto
	go test -race -v ./...

test-stress: proto
	go test -race -count=20 ./...

run-server:
	./servidor.sh

run-client:
	./cliente.sh

demo:
	./demo.sh
