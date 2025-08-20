#!/bin/bash
# QuicSuite Installer Script

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Installation directories
INSTALL_DIR="/usr/local/quicsuite"
BIN_DIR="/usr/local/bin"
CONFIG_DIR="/usr/local/etc/quicsuite"
LOG_DIR="/var/log/quicsuite"
LAUNCHD_DIR="/Library/LaunchDaemons"

# Print colored output
print_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if running on macOS
check_platform() {
    if [[ "$OSTYPE" != "darwin"* ]]; then
        print_error "This installer is for macOS only"
        exit 1
    fi
}

# Check if running with sudo
check_sudo() {
    if [[ $EUID -ne 0 ]]; then
        print_error "This script must be run with sudo"
        exit 1
    fi
}

# Check dependencies
check_dependencies() {
    print_info "Checking dependencies..."
    
    # Check for Xcode Command Line Tools
    if ! xcode-select -p &> /dev/null; then
        print_warning "Xcode Command Line Tools not found. Installing..."
        xcode-select --install
        read -p "Press Enter after installation completes..."
    fi
    
    # Check for Homebrew
    if ! command -v brew &> /dev/null; then
        print_warning "Homebrew not found. Please install Homebrew first."
        echo "Visit https://brew.sh for installation instructions"
        exit 1
    fi
    
    print_success "All dependencies satisfied"
}

# Create directory structure
create_directories() {
    print_info "Creating directory structure..."
    
    mkdir -p "$INSTALL_DIR"/{bin,lib,share}
    mkdir -p "$CONFIG_DIR"/{certs,models}
    mkdir -p "$LOG_DIR"
    
    # Set permissions
    chmod 755 "$INSTALL_DIR"
    chmod 755 "$CONFIG_DIR"
    chmod 755 "$LOG_DIR"
    
    print_success "Directories created"
}

# Install binaries
install_binaries() {
    print_info "Installing QuicSuite binaries..."
    
    # Copy binaries
    cp build/quicpair-server "$INSTALL_DIR/bin/"
    cp build/quiver-provider "$INSTALL_DIR/bin/"
    cp build/qvctl "$INSTALL_DIR/bin/"
    
    # Create symlinks
    ln -sf "$INSTALL_DIR/bin/quicpair-server" "$BIN_DIR/quicpair-server"
    ln -sf "$INSTALL_DIR/bin/quiver-provider" "$BIN_DIR/quiver-provider"
    ln -sf "$INSTALL_DIR/bin/qvctl" "$BIN_DIR/qvctl"
    
    # Set permissions
    chmod 755 "$INSTALL_DIR/bin/"*
    
    print_success "Binaries installed"
}

# Install configuration
install_config() {
    print_info "Installing configuration..."
    
    # Copy default config
    cp shared/config/quicsuite.yaml "$CONFIG_DIR/quicsuite.yaml"
    
    # Generate mTLS certificates
    print_info "Generating mTLS certificates..."
    "$INSTALL_DIR/bin/quicpair-server" --generate-certs --cert-dir="$CONFIG_DIR/certs"
    
    print_success "Configuration installed"
}

# Install launchd services
install_services() {
    print_info "Installing launchd services..."
    
    # QuicPair server plist
    cat > "$LAUNCHD_DIR/com.quicsuite.quicpair.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.quicsuite.quicpair</string>
    <key>ProgramArguments</key>
    <array>
        <string>$INSTALL_DIR/bin/quicpair-server</string>
        <string>--config</string>
        <string>$CONFIG_DIR/quicsuite.yaml</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardErrorPath</key>
    <string>$LOG_DIR/quicpair-error.log</string>
    <key>StandardOutPath</key>
    <string>$LOG_DIR/quicpair-output.log</string>
</dict>
</plist>
EOF

    # QUIVer provider plist
    cat > "$LAUNCHD_DIR/com.quicsuite.quiver-provider.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>Label</key>
    <string>com.quicsuite.quiver-provider</string>
    <key>ProgramArguments</key>
    <array>
        <string>$INSTALL_DIR/bin/quiver-provider</string>
        <string>--config</string>
        <string>$CONFIG_DIR/quicsuite.yaml</string>
    </array>
    <key>RunAtLoad</key>
    <true/>
    <key>KeepAlive</key>
    <true/>
    <key>StandardErrorPath</key>
    <string>$LOG_DIR/quiver-provider-error.log</string>
    <key>StandardOutPath</key>
    <string>$LOG_DIR/quiver-provider-output.log</string>
</dict>
</plist>
EOF

    # Set permissions
    chmod 644 "$LAUNCHD_DIR/com.quicsuite.quicpair.plist"
    chmod 644 "$LAUNCHD_DIR/com.quicsuite.quiver-provider.plist"
    
    print_success "Services installed"
}

# Install macOS app
install_app() {
    print_info "Installing QuicPair.app..."
    
    if [ -d "quicpair-app/build/Build/Products/Release/QuicPair.app" ]; then
        cp -r "quicpair-app/build/Build/Products/Release/QuicPair.app" "/Applications/"
        print_success "QuicPair.app installed"
    else
        print_warning "QuicPair.app not found. Please build it manually."
    fi
}

# Start services
start_services() {
    print_info "Starting services..."
    
    launchctl load -w "$LAUNCHD_DIR/com.quicsuite.quicpair.plist"
    launchctl load -w "$LAUNCHD_DIR/com.quicsuite.quiver-provider.plist"
    
    print_success "Services started"
}

# Setup wizard
setup_wizard() {
    print_info "Running setup wizard..."
    
    echo
    echo "Welcome to QuicSuite Setup!"
    echo "=========================="
    echo
    
    # Select mode
    PS3="Select operational mode: "
    options=("Private-only (Recommended)" "Friends/Allowlist" "Public Market")
    select opt in "${options[@]}"
    do
        case $opt in
            "Private-only (Recommended)")
                MODE="private"
                break
                ;;
            "Friends/Allowlist")
                MODE="friends"
                break
                ;;
            "Public Market")
                MODE="public"
                break
                ;;
            *) echo "Invalid option";;
        esac
    done
    
    # Update config with selected mode
    sed -i '' "s/run_mode: \"private\"/run_mode: \"$MODE\"/" "$CONFIG_DIR/quicsuite.yaml"
    
    print_success "Setup complete!"
}

# Show completion message
show_completion() {
    echo
    echo "======================================"
    echo "   QuicSuite Installation Complete!"
    echo "======================================"
    echo
    echo "Installed components:"
    echo "  - QuicPair server (quicpair-server)"
    echo "  - QUIVer provider (quiver-provider)"
    echo "  - Control CLI (qvctl)"
    echo "  - QuicPair.app (if built)"
    echo
    echo "Services are running in the background."
    echo
    echo "To check status:"
    echo "  qvctl status"
    echo
    echo "To pair with iPhone:"
    echo "  1. Open QuicPair.app"
    echo "  2. Click 'Start Pairing'"
    echo "  3. Scan QR code with iPhone"
    echo
    echo "Configuration: $CONFIG_DIR/quicsuite.yaml"
    echo "Logs: $LOG_DIR/"
    echo
}

# Main installation flow
main() {
    echo "QuicSuite Installer v1.0.0"
    echo "========================="
    echo
    
    check_platform
    check_sudo
    check_dependencies
    
    create_directories
    install_binaries
    install_config
    install_services
    install_app
    start_services
    setup_wizard
    
    show_completion
}

# Run main function
main "$@"