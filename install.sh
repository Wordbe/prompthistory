#!/bin/bash
# prompthistory installer
# Usage: curl -fsSL https://raw.githubusercontent.com/anthropics/prompthistory/main/install.sh | bash
#    or: ./install.sh (from repo directory)

set -e

REPO="anthropics/prompthistory"
BINARY="prompthistory"
INSTALL_DIR="${HOME}/.local/bin"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

info() { echo -e "${BLUE}==>${NC} $1"; }
success() { echo -e "${GREEN}✓${NC} $1"; }
warn() { echo -e "${YELLOW}!${NC} $1"; }
error() { echo -e "${RED}✗${NC} $1"; exit 1; }

# Check if Go is installed
check_go() {
    command -v go &> /dev/null
}

# Detect platform for binary download
detect_platform() {
    local os arch
    os=$(uname -s | tr '[:upper:]' '[:lower:]')
    arch=$(uname -m)

    case "$arch" in
        x86_64|amd64) arch="amd64" ;;
        aarch64|arm64) arch="arm64" ;;
        *) return 1 ;;
    esac

    case "$os" in
        darwin|linux) ;;
        *) return 1 ;;
    esac

    echo "${os}-${arch}"
}

# Download pre-built binary from GitHub Releases
download_binary() {
    local platform
    platform=$(detect_platform) || return 1

    info "Detecting platform: $platform"

    # Check for curl or wget
    local download_cmd=""
    if command -v curl &> /dev/null; then
        download_cmd="curl"
    elif command -v wget &> /dev/null; then
        download_cmd="wget"
    else
        warn "Neither curl nor wget found, skipping binary download"
        return 1
    fi

    # Get latest release tag
    info "Checking latest release..."
    local release_url="https://api.github.com/repos/${REPO}/releases/latest"
    local tag_name=""

    if [[ "$download_cmd" == "curl" ]]; then
        tag_name=$(curl -fsSL "$release_url" 2>/dev/null | grep '"tag_name"' | head -1 | sed 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/')
    else
        tag_name=$(wget -qO- "$release_url" 2>/dev/null | grep '"tag_name"' | head -1 | sed 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/')
    fi

    if [[ -z "$tag_name" ]]; then
        warn "No releases found, falling back to source install"
        return 1
    fi

    info "Latest version: $tag_name"

    local asset_name="prompthistory-${platform}"
    local download_url="https://github.com/${REPO}/releases/download/${tag_name}/${asset_name}"

    info "Downloading ${asset_name}..."

    mkdir -p "$INSTALL_DIR"
    local tmp_file
    tmp_file=$(mktemp)
    trap "rm -f $tmp_file" RETURN

    if [[ "$download_cmd" == "curl" ]]; then
        if ! curl -fSL --progress-bar -o "$tmp_file" "$download_url" 2>/dev/null; then
            warn "Binary download failed, falling back to source install"
            return 1
        fi
    else
        if ! wget -q --show-progress -O "$tmp_file" "$download_url" 2>/dev/null; then
            warn "Binary download failed, falling back to source install"
            return 1
        fi
    fi

    mv "$tmp_file" "$INSTALL_DIR/$BINARY"
    chmod +x "$INSTALL_DIR/$BINARY"

    success "Installed $tag_name to $INSTALL_DIR/$BINARY"
    return 0
}

# Check if we're in the repo directory
is_local_repo() {
    [[ -f "go.mod" ]] && grep -q "prompthistory" go.mod 2>/dev/null
}

# Install locally (from repo directory)
install_local() {
    info "Building from local source..."

    if ! check_go; then
        error "Go is required. Install from https://go.dev/dl/"
    fi

    go build -o "$BINARY" ./cmd/prompthistory

    mkdir -p "$INSTALL_DIR"
    mv "$BINARY" "$INSTALL_DIR/"
    chmod +x "$INSTALL_DIR/$BINARY"

    success "Built and installed to $INSTALL_DIR/$BINARY"
}

# Install using go install
install_with_go() {
    info "Installing with go install..."

    if go install "github.com/${REPO}/cmd/${BINARY}@latest" 2>/dev/null; then
        GOBIN=$(go env GOPATH)/bin
        success "Installed to $GOBIN/$BINARY"

        if [[ ":$PATH:" != *":$GOBIN:"* ]]; then
            warn "Add to PATH: export PATH=\"\$PATH:$GOBIN\""
        fi
        return 0
    fi
    return 1
}

# Install from source (clone repo)
install_from_source() {
    info "Installing from source..."

    if ! check_go; then
        error "Go is required. Install from https://go.dev/dl/"
    fi

    if ! command -v git &> /dev/null; then
        error "Git is required to clone the repository."
    fi

    TMP_DIR=$(mktemp -d)
    trap "rm -rf $TMP_DIR" EXIT

    info "Cloning repository..."
    if ! git clone --depth 1 "https://github.com/${REPO}.git" "$TMP_DIR" 2>/dev/null; then
        error "Failed to clone repository. Is it public?"
    fi

    info "Building..."
    cd "$TMP_DIR"
    go build -o "$BINARY" ./cmd/prompthistory

    mkdir -p "$INSTALL_DIR"
    mv "$BINARY" "$INSTALL_DIR/"
    chmod +x "$INSTALL_DIR/$BINARY"

    success "Installed to $INSTALL_DIR/$BINARY"
}

# Add to PATH if needed
setup_path() {
    if [[ ":$PATH:" == *":$INSTALL_DIR:"* ]]; then
        return 0
    fi

    echo ""
    warn "$INSTALL_DIR is not in your PATH"

    # Detect shell config file
    SHELL_NAME=$(basename "$SHELL")
    case "$SHELL_NAME" in
        zsh) SHELL_RC="$HOME/.zshrc" ;;
        bash)
            if [[ -f "$HOME/.bash_profile" ]]; then
                SHELL_RC="$HOME/.bash_profile"
            else
                SHELL_RC="$HOME/.bashrc"
            fi
            ;;
        fish) SHELL_RC="$HOME/.config/fish/config.fish" ;;
        *) SHELL_RC="" ;;
    esac

    if [[ -n "$SHELL_RC" ]] && [[ -f "$SHELL_RC" ]]; then
        # Check if already added
        if grep -q '\.local/bin' "$SHELL_RC" 2>/dev/null; then
            info "PATH already configured in $SHELL_RC"
            info "Run: source $SHELL_RC"
            return 0
        fi

        echo ""
        read -p "Add to $SHELL_RC? [Y/n] " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]] || [[ -z $REPLY ]]; then
            echo '' >> "$SHELL_RC"
            echo '# prompthistory' >> "$SHELL_RC"
            echo 'export PATH="$HOME/.local/bin:$PATH"' >> "$SHELL_RC"
            success "Added to $SHELL_RC"
            echo ""
            echo -e "  Run: ${CYAN}source $SHELL_RC${NC}"
        fi
    else
        echo ""
        echo "  Add this to your shell config:"
        echo ""
        echo -e "  ${CYAN}export PATH=\"\$HOME/.local/bin:\$PATH\"${NC}"
    fi
}

# Main
main() {
    echo ""
    echo -e "  ${CYAN}╔═══════════════════════════════════════╗${NC}"
    echo -e "  ${CYAN}║${NC}       ${GREEN}prompthistory${NC} installer        ${CYAN}║${NC}"
    echo -e "  ${CYAN}╚═══════════════════════════════════════╝${NC}"
    echo ""

    # Check installation method (priority: local build > binary download > go install > source clone)
    if is_local_repo; then
        install_local
    elif download_binary; then
        : # Success via binary download
    elif check_go && install_with_go; then
        : # Success via go install
    else
        install_from_source
    fi

    setup_path

    echo ""
    success "Installation complete!"
    echo ""
    echo -e "  Run ${CYAN}prompthistory${NC} to start"
    echo ""
}

main "$@"
