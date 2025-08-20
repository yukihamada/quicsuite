#!/bin/bash
# Build simple version of QuicPair

set -euo pipefail

echo "Building QuicPair (Simple Version)..."

# Build just the main app file
xcodebuild -project QuicPair.xcodeproj \
           -target QuicPair \
           -configuration Release \
           -derivedDataPath build \
           PRODUCT_BUNDLE_IDENTIFIER="com.quicsuite.quicpair" \
           CODE_SIGN_IDENTITY="" \
           CODE_SIGNING_REQUIRED=NO \
           SWIFT_COMPILATION_MODE="singlefile" \
           GCC_OPTIMIZATION_LEVEL="0" \
           SWIFT_OPTIMIZATION_LEVEL="-Onone" \
           clean build

# Find the built app
APP_PATH=$(find build -name "QuicPair.app" -type d | head -1)

if [ -z "$APP_PATH" ]; then
    echo "Error: Could not find built app"
    exit 1
fi

echo "✅ Build successful!"
echo "App location: $APP_PATH"

# Copy to build directory
cp -r "$APP_PATH" ../build/ 2>/dev/null || true

echo "App copied to ../build/QuicPair.app"