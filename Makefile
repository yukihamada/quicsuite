.PHONY: all build test clean release install

# Build targets
all: build

build: build-provider build-backend build-app build-cli

build-cli:
	@echo "Building qvctl CLI..."
	go build -o build/qvctl scripts/qvctl.go

build-provider:
	@echo "Building QUIVer provider..."
	cd quiver-provider && go build -o ../build/quiver-provider ./cmd/provider

build-backend:
	@echo "Building QuicPair backend..."
	cd quicpair-backend && go build -o ../build/quicpair-server simple_server.go

build-app:
	@echo "Building QuicPair macOS app..."
	cd quicpair-app && ./compile_swift.sh

# Test targets
test: test-provider test-backend test-app

test-provider:
	cd quiver-provider && go test ./...

test-backend:
	@echo "Skipping backend tests (requires dependency setup)"

test-app:
	@echo "Skipping app tests (requires Xcode setup)"

# Installation
install: build
	@echo "Installing QuicSuite..."
	sudo cp build/quiver-provider /usr/local/bin/
	sudo cp build/quicpair-server /usr/local/bin/
	cp -r quicpair-app/build/Build/Products/Release/QuicPair.app /Applications/

# Release packaging
release: build
	@echo "Creating release package..."
	./scripts/create_release.sh

# Cleanup
clean:
	rm -rf build/
	cd quiver-provider && go clean
	cd quicpair-backend && go clean
	cd quicpair-app && rm -rf build/

# Development helpers
dev-setup:
	@echo "Setting up development environment..."
	brew install go node cosign create-dmg
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

proto:
	@echo "Generating protobuf files..."
	cd shared/api && protoc --go_out=. --go-grpc_out=. *.proto