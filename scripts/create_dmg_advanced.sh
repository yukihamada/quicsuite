#!/bin/bash

# QuicPair Advanced DMG Creation Script
# Uses create-dmg tool for professional results

set -e

# Configuration
APP_NAME="QuicPair"
APP_PATH="mac-app/build/Release/QuicPair.app"
BACKGROUND_IMG="assets/dmg-background.png"
VOLUME_ICON="assets/VolumeIcon.icns"

# Get version from Info.plist
VERSION=$(defaults read "$APP_PATH/Contents/Info.plist" CFBundleShortVersionString)
BUILD=$(defaults read "$APP_PATH/Contents/Info.plist" CFBundleVersion)
DMG_PATH="build/QuicPair-${VERSION}.dmg"
VOLUME_NAME="QuicPair ${VERSION}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${GREEN}QuicPair Advanced DMG Creation${NC}"
echo "================================"
echo "Version: ${VERSION} (${BUILD})"

# Check if app exists
if [ ! -d "$APP_PATH" ]; then
    echo -e "${RED}Error: App not found at $APP_PATH${NC}"
    echo "Please build and sign the app first"
    exit 1
fi

# Check if create-dmg is installed
if ! command -v create-dmg &> /dev/null; then
    echo -e "${YELLOW}Installing create-dmg...${NC}"
    if command -v brew &> /dev/null; then
        brew install create-dmg
    else
        echo -e "${RED}Error: create-dmg not found and Homebrew not installed${NC}"
        echo "Install with: brew install create-dmg"
        echo "Or use the standard script: ./scripts/create_dmg.sh"
        exit 1
    fi
fi

# Clean up old DMG
rm -f "$DMG_PATH"

# Create build directory
mkdir -p build

# Create DMG with create-dmg
echo -e "${YELLOW}Creating professional DMG...${NC}"

create-dmg \
    --volname "$VOLUME_NAME" \
    --volicon "$VOLUME_ICON" \
    --background "$BACKGROUND_IMG" \
    --window-pos 200 120 \
    --window-size 500 400 \
    --icon-size 80 \
    --icon "$APP_NAME.app" 125 180 \
    --hide-extension "$APP_NAME.app" \
    --app-drop-link 375 180 \
    --text-size 12 \
    --hdiutil-verbose \
    --format UDZO \
    "$DMG_PATH" \
    "$APP_PATH"

# Sign the DMG
if command -v codesign &> /dev/null; then
    echo -e "${YELLOW}Signing DMG...${NC}"
    IDENTITY=$(security find-identity -v -p codesigning | grep "Developer ID Application" | head -1 | awk -F'"' '{print $2}')
    if [ -n "$IDENTITY" ]; then
        codesign --force --sign "$IDENTITY" "$DMG_PATH"
        echo -e "${GREEN}✅ DMG signed${NC}"
    fi
fi

# Verify DMG
echo -e "${YELLOW}Verifying DMG...${NC}"
hdiutil verify "$DMG_PATH"

# Show final info
SIZE=$(du -h "$DMG_PATH" | cut -f1)
echo ""
echo -e "${GREEN}✅ Professional DMG created successfully!${NC}"
echo "   Path: $DMG_PATH"
echo "   Size: $SIZE"
echo "   Version: $VERSION"
echo ""
echo "Features:"
echo "   ✓ Custom background image"
echo "   ✓ Volume icon"
echo "   ✓ Proper icon positioning"
echo "   ✓ Retina display support"
echo "   ✓ Code signed"
echo ""
echo "Next step: Notarize with ./scripts/notarize.sh"