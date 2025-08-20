#!/bin/bash

# QuicPair Notarization Script
# Notarizes the app with Apple for Gatekeeper approval

set -e

# Configuration
DMG_PATH="build/QuicPair-Installer.dmg"
BUNDLE_ID="com.yukihamada.quicpair"
TEAM_ID="" # Will be auto-detected
APPLE_ID="" # Set via environment variable
APP_PASSWORD="" # Set via environment variable

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${GREEN}QuicPair Notarization Script${NC}"
echo "============================"

# Check environment variables
if [ -z "$APPLE_ID" ]; then
    echo -e "${YELLOW}APPLE_ID not set. Checking keychain...${NC}"
    APPLE_ID=$(security find-generic-password -s "AC_USERNAME" -w 2>/dev/null || echo "")
fi

if [ -z "$APP_PASSWORD" ]; then
    echo -e "${YELLOW}APP_PASSWORD not set. Checking keychain...${NC}"
    APP_PASSWORD=$(security find-generic-password -s "AC_PASSWORD" -w 2>/dev/null || echo "")
fi

if [ -z "$APPLE_ID" ] || [ -z "$APP_PASSWORD" ]; then
    echo -e "${RED}Error: APPLE_ID and APP_PASSWORD must be set${NC}"
    echo "Set them as environment variables or add to keychain:"
    echo "  export APPLE_ID='your@email.com'"
    echo "  export APP_PASSWORD='xxxx-xxxx-xxxx-xxxx'"
    echo ""
    echo "To store in keychain:"
    echo "  security add-generic-password -a your@email.com -s AC_USERNAME -w your@email.com"
    echo "  security add-generic-password -a your@email.com -s AC_PASSWORD -w xxxx-xxxx-xxxx-xxxx"
    exit 1
fi

# Check if DMG exists
if [ ! -f "$DMG_PATH" ]; then
    echo -e "${RED}Error: DMG not found at $DMG_PATH${NC}"
    echo "Please create DMG first with: ./scripts/create_dmg.sh"
    exit 1
fi

# Get Team ID
echo -e "${YELLOW}Finding Team ID...${NC}"
TEAM_ID=$(security find-identity -v -p codesigning | grep "Developer ID Application" | head -1 | sed -E 's/.*\(([A-Z0-9]+)\).*/\1/')
if [ -z "$TEAM_ID" ]; then
    echo -e "${RED}Error: Could not find Team ID${NC}"
    exit 1
fi
echo -e "${GREEN}Team ID: $TEAM_ID${NC}"

# Submit for notarization
echo -e "${YELLOW}Submitting for notarization...${NC}"
echo "This may take several minutes..."

# Use notarytool (Xcode 13+)
if command -v xcrun notarytool &> /dev/null; then
    xcrun notarytool submit "$DMG_PATH" \
        --apple-id "$APPLE_ID" \
        --password "$APP_PASSWORD" \
        --team-id "$TEAM_ID" \
        --wait \
        --progress
    
    NOTARIZE_STATUS=$?
else
    # Fallback to altool (older Xcode)
    NOTARIZE_OUTPUT=$(xcrun altool --notarize-app \
        --primary-bundle-id "$BUNDLE_ID" \
        --username "$APPLE_ID" \
        --password "$APP_PASSWORD" \
        --file "$DMG_PATH" 2>&1)
    
    echo "$NOTARIZE_OUTPUT"
    
    # Extract request UUID
    REQUEST_UUID=$(echo "$NOTARIZE_OUTPUT" | grep "RequestUUID" | awk '{print $3}')
    
    if [ -z "$REQUEST_UUID" ]; then
        echo -e "${RED}Error: Failed to submit for notarization${NC}"
        exit 1
    fi
    
    echo -e "${YELLOW}Request UUID: $REQUEST_UUID${NC}"
    echo "Waiting for notarization to complete..."
    
    # Wait for notarization
    while true; do
        sleep 30
        STATUS_OUTPUT=$(xcrun altool --notarization-info "$REQUEST_UUID" \
            --username "$APPLE_ID" \
            --password "$APP_PASSWORD" 2>&1)
        
        if echo "$STATUS_OUTPUT" | grep -q "Status: success"; then
            echo -e "${GREEN}Notarization successful!${NC}"
            break
        elif echo "$STATUS_OUTPUT" | grep -q "Status: invalid"; then
            echo -e "${RED}Notarization failed!${NC}"
            echo "$STATUS_OUTPUT"
            exit 1
        else
            echo -n "."
        fi
    done
    
    NOTARIZE_STATUS=0
fi

if [ $NOTARIZE_STATUS -eq 0 ]; then
    # Staple the notarization ticket
    echo -e "${YELLOW}Stapling notarization ticket...${NC}"
    xcrun stapler staple "$DMG_PATH"
    
    # Verify
    echo -e "${YELLOW}Verifying notarization...${NC}"
    xcrun stapler validate "$DMG_PATH"
    spctl -a -vvv -t install "$DMG_PATH"
    
    echo -e "${GREEN}✅ Notarization completed successfully!${NC}"
    echo "   DMG is ready for distribution: $DMG_PATH"
else
    echo -e "${RED}❌ Notarization failed!${NC}"
    exit 1
fi