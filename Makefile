.PHONY: build test clean install help run

BINARY_NAME=vibecopy
VERSION=0.1.0
GO=go
GOFLAGS=-v
LDFLAGS=-ldflags "-X main.Version=$(VERSION)"

help:
	@echo "vibecopy - Smart Clipboard Formatter"
	@echo ""
	@echo "Usage:"
	@echo "  make build        - Build binary for current platform"
	@echo "  make build-macos  - Build for macOS (x86_64 and arm64)"
	@echo "  make test         - Run tests"
	@echo "  make install      - Install binary to /usr/local/bin"
	@echo "  make clean        - Remove build artifacts"
	@echo "  make run          - Run without installing"
	@echo ""

build:
	$(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_NAME) .

build-macos:
	GOOS=darwin GOARCH=amd64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_NAME)-amd64 .
	GOOS=darwin GOARCH=arm64 $(GO) build $(GOFLAGS) $(LDFLAGS) -o $(BINARY_NAME)-arm64 .

test:
	$(GO) test $(GOFLAGS) -cover ./...

test-verbose:
	$(GO) test $(GOFLAGS) -cover -v ./...

test-coverage:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

clean:
	$(GO) clean
	rm -f $(BINARY_NAME)
	rm -f $(BINARY_NAME)-amd64
	rm -f $(BINARY_NAME)-arm64
	rm -f coverage.out coverage.html

install: build
	mkdir -p ~/.local/bin
	cp $(BINARY_NAME) ~/.local/bin/
	@echo "Installed to ~/.local/bin/$(BINARY_NAME)"

install-system: build
	sudo mkdir -p /usr/local/bin
	sudo cp $(BINARY_NAME) /usr/local/bin/
	@echo "Installed to /usr/local/bin/$(BINARY_NAME)"

run: build
	./$(BINARY_NAME)

deps:
	$(GO) mod download
	$(GO) mod tidy

fmt:
	$(GO) fmt ./...

lint:
	golangci-lint run ./...

vet:
	$(GO) vet ./...

dev-setup: deps
	@echo "Development environment ready"
	@echo "Run 'make test' to verify everything works"

.PHONY: all build build-macos test test-verbose test-coverage clean install install-system run deps fmt lint vet dev-setup help
