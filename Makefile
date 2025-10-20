.PHONY: all build install clean test fmt vet lint run dev

BINARY_NAME=habitmcp
VERSION=0.1.0
BUILD_DIR=build
INSTALL_PATH=/usr/local/bin

all: build

build:
	@echo "Building $(BINARY_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(BINARY_NAME) -ldflags="-X main.version=$(VERSION)" .

install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	sudo cp $(BUILD_DIR)/$(BINARY_NAME) $(INSTALL_PATH)/

clean:
	@echo "Cleaning..."
	rm -rf $(BUILD_DIR)
	go clean

test:
	@echo "Running tests..."
	go test ./...

fmt:
	@echo "Formatting code..."
	go fmt ./...

vet:
	@echo "Running go vet..."
	go vet ./...

lint: fmt vet

run: build
	@$(BUILD_DIR)/$(BINARY_NAME)

dev:
	@go run .
