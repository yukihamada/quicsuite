#\!/bin/bash
# Create DMG installer for QuicSuite

set -euo pipefail

# Configuration
APP_NAME="QuicSuite"
VERSION="1.0.0"
DMG_NAME="${APP_NAME}-${VERSION}.dmg"
VOLUME_NAME="${APP_NAME} ${VERSION}"
DMG_DIR="dmg_contents"
BUILD_DIR="build"

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}Creating DMG installer for ${APP_NAME}...${NC}"

# Clean up previous builds
rm -rf "$DMG_DIR" "$DMG_NAME"
mkdir -p "$DMG_DIR"

# Build all components
echo "Building components..."
make clean build

# Create DMG contents
echo "Preparing DMG contents..."

# Copy QuicPair.app
if [ -d "quicpair-app/build/Build/Products/Release/QuicPair.app" ]; then
    cp -r "quicpair-app/build/Build/Products/Release/QuicPair.app" "$DMG_DIR/"
fi

# Create installer package
mkdir -p "$DMG_DIR/QuicSuite Installer"
cp scripts/install.sh "$DMG_DIR/QuicSuite Installer/"
cp -r build/* "$DMG_DIR/QuicSuite Installer/"
cp README.md "$DMG_DIR/"

# Create Applications symlink
ln -s /Applications "$DMG_DIR/Applications"

# Create temporary DMG
echo "Creating temporary DMG..."
hdiutil create -volname "$VOLUME_NAME" -srcfolder "$DMG_DIR" -ov -format UDRW "temp.dmg"

# Mount temporary DMG
echo "Mounting temporary DMG..."
DEVICE=$(hdiutil attach -readwrite -noverify -noautoopen "temp.dmg" | egrep '^/dev/' | sed 1q | awk '{print $1}')
VOLUME="/Volumes/$VOLUME_NAME"

# Wait for volume to mount
sleep 2

# Set window properties using AppleScript
echo "Setting DMG window properties..."
osascript <<EOD
tell application "Finder"
    tell disk "$VOLUME_NAME"
        open
        set current view of container window to icon view
        set toolbar visible of container window to false
        set statusbar visible of container window to false
        set the bounds of container window to {400, 100, 1000, 500}
        set viewOptions to the icon view options of container window
        set arrangement of viewOptions to not arranged
        set icon size of viewOptions to 72
        set position of item "QuicPair.app" of container window to {150, 200}
        set position of item "QuicSuite Installer" of container window to {300, 200}
        set position of item "Applications" of container window to {450, 200}
        close
        open
        update without registering applications
        delay 2
    end tell
end tell
EOD

# Unmount temporary DMG
echo "Unmounting temporary DMG..."
hdiutil detach "$DEVICE"

# Convert to compressed DMG
echo "Creating final DMG..."
hdiutil convert "temp.dmg" -format UDZO -imagekey zlib-level=9 -o "$DMG_NAME"
rm -f "temp.dmg"

# Sign DMG if certificate is available
if security find-identity -v -p codesigning | grep -q "Developer ID Application"; then
    echo "Signing DMG..."
    codesign --force --sign "Developer ID Application" "$DMG_NAME"
fi

# Clean up
rm -rf "$DMG_DIR"

echo -e "${GREEN}DMG created successfully: $DMG_NAME${NC}"
echo "Size: $(du -h "$DMG_NAME" | cut -f1)"
echo "SHA256: $(shasum -a 256 "$DMG_NAME" | cut -d' ' -f1)"
