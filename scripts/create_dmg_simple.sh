#\!/bin/bash
# Simple DMG creation for QuicSuite

set -euo pipefail

# Configuration
APP_NAME="QuicSuite"
VERSION="1.0.0"
DMG_NAME="${APP_NAME}-${VERSION}.dmg"
VOLUME_NAME="${APP_NAME} ${VERSION}"
DMG_DIR="dmg_contents"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}Creating simple DMG installer for ${APP_NAME}...${NC}"

# Clean up
rm -rf "$DMG_DIR" "$DMG_NAME" temp.dmg

# Create DMG contents
echo "Preparing DMG contents..."
mkdir -p "$DMG_DIR/QuicSuite Installer"

# Copy installer and binaries
cp scripts/install.sh "$DMG_DIR/QuicSuite Installer/"
cp -r build/* "$DMG_DIR/QuicSuite Installer/" 2>/dev/null || true
cp README.md "$DMG_DIR/"

# Create a simple installer command
cat > "$DMG_DIR/Install QuicSuite.command" <<'EOF'
#\!/bin/bash
cd "$(dirname "$0")"
echo "Installing QuicSuite..."
echo "This would normally run the installer."
echo "For now, please run: sudo ./QuicSuite\ Installer/install.sh"
read -p "Press Enter to continue..."
EOF
chmod +x "$DMG_DIR/Install QuicSuite.command"

# Create DMG
echo "Creating DMG..."
hdiutil create -volname "$VOLUME_NAME" -srcfolder "$DMG_DIR" -ov -format UDZO "$DMG_NAME"

# Clean up
rm -rf "$DMG_DIR"

echo -e "${GREEN}DMG created successfully: $DMG_NAME${NC}"
echo "Size: $(du -h "$DMG_NAME" | cut -f1)"
echo "SHA256: $(shasum -a 256 "$DMG_NAME" | cut -d' ' -f1)"
