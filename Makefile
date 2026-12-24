# Makefile

.PHONY: all clean install uninstall fmt test

BINARY_NAME := gweather
GO_BIN_DIR := $(shell go env GOPATH)/bin
SOURCES := $(wildcard *.go) go.mod go.sum

all: $(BINARY_NAME)

$(BINARY_NAME): $(SOURCES)
	go build -o $(BINARY_NAME)

clean:
	rm -f $(BINARY_NAME)

install:
	go install

uninstall:
	rm -f $(GO_BIN_DIR)/$(BINARY_NAME)

test:
	go test ./...

fmt:
	gofmt -w .
