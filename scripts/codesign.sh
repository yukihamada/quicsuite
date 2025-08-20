#!/bin/bash

# QuicPair Code Signing Script
# This script signs the Mac app for distribution

set -e

# Configuration
APP_PATH="mac-app/build/Release/QuicPair.app"
IDENTITY="Apple Development"  # Use available certificate
ENTITLEMENTS="mac-app/QuicPair/QuicPair.entitlements"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}QuicPair Code Signing Script${NC}"
echo "==============================="

# Check if app exists
if [ ! -d "$APP_PATH" ]; then
    echo -e "${RED}Error: App not found at $APP_PATH${NC}"
    echo "Please build the app first with: xcodebuild -project mac-app/QuicPair.xcodeproj -scheme QuicPair -configuration Release"
    exit 1
fi

# Find signing identity
echo -e "${YELLOW}Finding signing identity...${NC}"
FULL_IDENTITY=$(security find-identity -v -p codesigning | grep "$IDENTITY" | head -1 | awk -F'"' '{print $2}')

if [ -z "$FULL_IDENTITY" ]; then
    echo -e "${RED}Error: No valid Developer ID found${NC}"
    echo "Available identities:"
    security find-identity -v -p codesigning
    exit 1
fi

echo -e "${GREEN}Using identity: $FULL_IDENTITY${NC}"

# Remove old signatures
echo -e "${YELLOW}Removing old signatures...${NC}"
xattr -c "$APP_PATH"

# Sign embedded frameworks and libraries first
echo -e "${YELLOW}Signing embedded components...${NC}"
find "$APP_PATH" -name "*.dylib" -o -name "*.framework" | while read -r component; do
    echo "  Signing: $(basename "$component")"
    codesign --force --verify --verbose \
        --sign "$FULL_IDENTITY" \
        --options runtime \
        --timestamp \
        "$component"
done

# Sign the main app
echo -e "${YELLOW}Signing main application...${NC}"
codesign --deep --force --verify --verbose \
    --sign "$FULL_IDENTITY" \
    --options runtime \
    --timestamp \
    --entitlements "$ENTITLEMENTS" \
    "$APP_PATH"

# Verify signature
echo -e "${YELLOW}Verifying signature...${NC}"
codesign --verify --deep --strict --verbose=2 "$APP_PATH"

# Check signature details
echo -e "${YELLOW}Signature details:${NC}"
codesign -dvvv "$APP_PATH"

# Verify notarization readiness
echo -e "${YELLOW}Checking notarization readiness...${NC}"
spctl -a -vvv -t exec "$APP_PATH"

echo -e "${GREEN}✅ Code signing completed successfully!${NC}"
echo ""
echo "Next steps:"
echo "1. Create DMG: ./scripts/create_dmg.sh"
echo "2. Notarize: ./scripts/notarize.sh"