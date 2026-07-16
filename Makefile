# hetzner-cloud-manager - build automation

BINARY  := hcm
PKG     := ./...
MODULE  := github.com/franckferman/hetzner-cloud-manager
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
GOBIN   := $(shell go env GOPATH)/bin
LDFLAGS := -s -w -X $(MODULE)/cmd.Version=$(VERSION)

.DEFAULT_GOAL := build

.PHONY: build install test fmt vet tidy clean

## build: compile the CLI to ./$(BINARY)
build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

## install: build and install $(BINARY) into $(GOBIN)
install:
	go build -ldflags "$(LDFLAGS)" -o $(GOBIN)/$(BINARY) .

## test: run the test suite
test:
	go test $(PKG)

## fmt: format all Go source
fmt:
	gofmt -s -w .

## vet: run go vet
vet:
	go vet $(PKG)

## tidy: sync go.mod / go.sum
tidy:
	go mod tidy

## clean: remove build artifacts
clean:
	rm -f $(BINARY) hetzner-cloud-manager
	go clean
