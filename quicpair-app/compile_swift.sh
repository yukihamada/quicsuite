#!/bin/bash
# Compile Swift directly

set -euo pipefail

echo "Compiling QuicPair directly with Swift..."

# Create app bundle structure
APP_DIR="build/QuicPair.app"
mkdir -p "$APP_DIR/Contents/MacOS"
mkdir -p "$APP_DIR/Contents/Resources"

# Create proper Info.plist
cat > "$APP_DIR/Contents/Info.plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
    <key>CFBundleDevelopmentRegion</key>
    <string>en</string>
    <key>CFBundleExecutable</key>
    <string>QuicPair</string>
    <key>CFBundleIconFile</key>
    <string></string>
    <key>CFBundleIdentifier</key>
    <string>com.quicsuite.quicpair</string>
    <key>CFBundleInfoDictionaryVersion</key>
    <string>6.0</string>
    <key>CFBundleName</key>
    <string>QuicPair</string>
    <key>CFBundlePackageType</key>
    <string>APPL</string>
    <key>CFBundleShortVersionString</key>
    <string>1.0.0</string>
    <key>CFBundleVersion</key>
    <string>1</string>
    <key>LSMinimumSystemVersion</key>
    <string>13.0</string>
    <key>NSPrincipalClass</key>
    <string>NSApplication</string>
    <key>NSHighResolutionCapable</key>
    <true/>
</dict>
</plist>
EOF

# Copy icon if exists
if [ -d "QuicPair/Assets.xcassets" ]; then
    cp -r QuicPair/Assets.xcassets "$APP_DIR/Contents/Resources/"
fi

# Compile Swift file
swiftc -o "$APP_DIR/Contents/MacOS/QuicPair" \
       -target arm64-apple-macos13.0 \
       -parse-as-library \
       QuicPair/QuicPairApp.swift

echo "✅ Swift compilation successful!"
echo "App created at: $APP_DIR"

# Make executable
chmod +x "$APP_DIR/Contents/MacOS/QuicPair"

echo "App is ready to run!"