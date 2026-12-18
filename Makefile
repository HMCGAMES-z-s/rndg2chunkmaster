# @author Fred Brooker <git@gscloud.cz>

BINARY := rndg

.PHONY: all build run ent help test clean

all: help

help:
	@printf "Usage:\n\tmake [clean | build | run | ent | test]\n"

build:
	@echo "Building $(BINARY)..."
	@go mod tidy
	@go build -ldflags="-s -w" -o $(BINARY) .

run: build
	@echo "Running $(BINARY)..."
	@./$(BINARY)

ent:
	@echo "Testing chunks with ent..."
	@shopt_files=$$(ls -1 chunk-* 2>/dev/null || true); \
	if [ -z "$$shopt_files" ]; then \
		echo "No chunk-* files found."; \
		exit 1; \
	fi; \
	for f in $$shopt_files; do \
		echo "=== $$f ==="; \
		ent "$$f"; \
	done

test:
	@go test -v ./...

clean:
	@rm -rf $(BINARY) chunk-*
