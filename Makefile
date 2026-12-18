# @author Fred Brooker <git@gscloud.cz>

BINARY := rndg
ENT := $(shell command -v ent 2>/dev/null)

.PHONY: all build run ent help test clean

all: help

help:
	@printf "RNDG Offline Chunk Generator\n\nUsage:\n\tmake [clean | build | test | run | ent ]\n"

build:
	@echo "Building $(BINARY)..."
	@go mod tidy
	@go build -ldflags="-s -w" -o $(BINARY) .

run: build
	@echo "Running $(BINARY)..."
	@./$(BINARY)

ent:
	@if [ -z "$(ENT)" ]; then \
		echo "Error: 'ent' binary not found in PATH."; \
		echo "Install 'ent' binary (e.g. Debian/Ubuntu: sudo apt install ent) and retry."; \
		exit 1; \
	fi
	@echo "Testing chunks with ent..."
	@files=$$(ls -1 chunk-* 2>/dev/null || true); \
	if [ -z "$$files" ]; then \
		echo "No chunk-* files found."; \
		exit 1; \
	fi; \
	for f in $$files; do \
		echo "=== $$f ==="; \
		ent "$$f"; \
	done

test:
	@go test -v ./...

clean:
	@rm -rf $(BINARY) chunk-*
