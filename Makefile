# @author Fred Brooker <git@gscloud.cz>

BINARY := rndg

.PHONY: all build run clean help

all: help

help:
	@echo "Usage:\n\tmake [build | run]\n"

build:
	@echo "Building $(BINARY)..."
	@go mod vendor
	@go mod download
	@go mod verify
	@go mod tidy
	@go build -ldflags="-s -w" -o $(BINARY) .

run: build
	@echo "Running $(BINARY)..."
	@./$(BINARY)

clean: build
	@echo "Cleaning..."
	@rm -f $(BINARY)
