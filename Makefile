.PHONY: build install uninstall release-dry-run clean help

BINARY_NAME := prompthistory
BUILD_DIR := ./cmd/prompthistory
INSTALL_DIR := $(HOME)/.local/bin

# Version info
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS := -ldflags "-X github.com/anthropics/prompthistory/internal/cli.Version=$(VERSION)"

## build: Build the binary
build:
	@echo "Building $(BINARY_NAME)..."
	@go build $(LDFLAGS) -o $(BINARY_NAME) $(BUILD_DIR)
	@echo "Done! Binary: ./$(BINARY_NAME)"

## install: Build and install to ~/.local/bin
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_DIR)..."
	@mkdir -p $(INSTALL_DIR)
	@cp $(BINARY_NAME) $(INSTALL_DIR)/
	@chmod +x $(INSTALL_DIR)/$(BINARY_NAME)
	@echo ""
	@echo "Installed successfully!"
	@echo ""
	@# Check if PATH includes install dir
	@if ! echo "$$PATH" | grep -q "$(INSTALL_DIR)"; then \
		echo "Add this to your shell config (~/.zshrc or ~/.bashrc):"; \
		echo ""; \
		echo '  export PATH="$$HOME/.local/bin:$$PATH"'; \
		echo ""; \
		echo "Then run: source ~/.zshrc"; \
		echo ""; \
		SHELL_RC=""; \
		if [ -f "$(HOME)/.zshrc" ]; then \
			SHELL_RC="$(HOME)/.zshrc"; \
		elif [ -f "$(HOME)/.bashrc" ]; then \
			SHELL_RC="$(HOME)/.bashrc"; \
		fi; \
		if [ -n "$$SHELL_RC" ] && ! grep -q '\.local/bin' "$$SHELL_RC" 2>/dev/null; then \
			read -p "Add to $$SHELL_RC automatically? [y/N] " choice; \
			if [ "$$choice" = "y" ] || [ "$$choice" = "Y" ]; then \
				echo '' >> "$$SHELL_RC"; \
				echo '# Added by prompthistory installer' >> "$$SHELL_RC"; \
				echo 'export PATH="$$HOME/.local/bin:$$PATH"' >> "$$SHELL_RC"; \
				echo "Added to $$SHELL_RC. Run: source $$SHELL_RC"; \
			fi; \
		fi; \
	else \
		echo "You can now run: $(BINARY_NAME)"; \
	fi

## uninstall: Remove installed binary
uninstall:
	@echo "Removing $(BINARY_NAME) from $(INSTALL_DIR)..."
	@rm -f $(INSTALL_DIR)/$(BINARY_NAME)
	@echo "Done!"

## release-dry-run: Test GoReleaser locally (no publish)
release-dry-run:
	@echo "Running GoReleaser dry run..."
	@goreleaser release --snapshot --clean --skip=publish

## clean: Remove build artifacts
clean:
	@echo "Cleaning..."
	@rm -f $(BINARY_NAME)
	@echo "Done!"

## help: Show this help
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed 's/^/  /'
