.PHONY: build install clean help

BINARY_NAME=clean-mac
VERSION=1.0.0
INSTALL_PATH=/usr/local/bin/$(BINARY_NAME)

help:
	@echo "Available targets:"
	@echo "  build       - Build the binary"
	@echo "  install     - Build and install to /usr/local/bin"
	@echo "  uninstall   - Remove the binary from /usr/local/bin"
	@echo "  clean       - Remove built binary"
	@echo "  test        - Run tests (dry-run mode)"

build:
	@echo "Building $(BINARY_NAME)..."
	go build -o $(BINARY_NAME) -ldflags "-X main.Version=$(VERSION)" .
	@echo "✓ Built: ./$(BINARY_NAME)"

install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	@sudo cp $(BINARY_NAME) $(INSTALL_PATH)
	@sudo chmod +x $(INSTALL_PATH)
	@echo "✓ Installed: $(INSTALL_PATH)"
	@echo "You can now run: clean-mac --version"

uninstall:
	@echo "Removing $(BINARY_NAME)..."
	@sudo rm -f $(INSTALL_PATH)
	@echo "✓ Uninstalled"

clean:
	@echo "Cleaning up..."
	@rm -f $(BINARY_NAME)
	@echo "✓ Cleaned"

test:
	@echo "Testing dry-run mode..."
	./$(BINARY_NAME) -dry-run all
