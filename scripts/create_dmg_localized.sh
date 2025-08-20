#!/bin/bash

# QuicPair Localized DMG Creation Script
# Creates DMG with Japanese localization

set -e

# Configuration
APP_NAME="QuicPair"
APP_PATH="mac-app/build/Release/QuicPair.app"
DMG_DIR="build/dmg"
VOLUME_NAME="QuicPair インストーラー"
BACKGROUND_IMG="assets/dmg-background.png"
VOLUME_ICON="assets/VolumeIcon.icns"

# Get version
VERSION=$(defaults read "$APP_PATH/Contents/Info.plist" CFBundleShortVersionString)
DMG_PATH="build/QuicPair-${VERSION}-ja.dmg"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m'

echo -e "${GREEN}QuicPair ローカライズDMG作成${NC}"
echo "==============================="
echo "バージョン: ${VERSION}"

# Check app
if [ ! -d "$APP_PATH" ]; then
    echo -e "${RED}エラー: アプリが見つかりません${NC}"
    exit 1
fi

# Clean and create
rm -rf "$DMG_DIR"
rm -f "$DMG_PATH"
rm -f "${DMG_PATH}.temp"
mkdir -p "$DMG_DIR"

# Copy app
echo -e "${YELLOW}アプリケーションをコピー中...${NC}"
cp -R "$APP_PATH" "$DMG_DIR/"

# Create localized Applications alias
echo -e "${YELLOW}アプリケーションフォルダのエイリアスを作成中...${NC}"
osascript <<EOF
tell application "Finder"
    set appFolder to path to applications folder
    make alias file to appFolder at POSIX file "$DMG_DIR" with properties {name:"アプリケーション"}
end tell
EOF

# Create license files
echo -e "${YELLOW}ライセンスファイルを作成中...${NC}"
cat > "$DMG_DIR/お読みください.txt" << 'EOF'
QuicPair インストール方法
========================

1. QuicPair.app を「アプリケーション」フォルダにドラッグしてください
2. アプリケーションフォルダから QuicPair を起動してください
3. 初回起動時は、Controlキーを押しながらクリックして「開く」を選択してください

サポート
--------
ウェブサイト: https://yukihamada.github.io/QuicPair/
メール: support@quicpair.com

ありがとうございます！
EOF

# Create initial DMG
echo -e "${YELLOW}DMGを作成中...${NC}"
hdiutil create -srcfolder "$DMG_DIR" \
    -volname "$VOLUME_NAME" \
    -fs HFS+ \
    -format UDRW \
    -size 250m \
    "${DMG_PATH}.temp"

# Mount and customize
echo -e "${YELLOW}DMGをカスタマイズ中...${NC}"
DEVICE=$(hdiutil attach -readwrite -noverify -noautoopen "${DMG_PATH}.temp" | grep '^/dev/' | awk '{print $1}')
MOUNT_POINT="/Volumes/$VOLUME_NAME"

sleep 2

# Apply Japanese window settings
osascript <<EOF
tell application "Finder"
    tell disk "$VOLUME_NAME"
        open
        set current view of container window to icon view
        set toolbar visible of container window to false
        set statusbar visible of container window to false
        set the bounds of container window to {400, 100, 900, 500}
        set viewOptions to the icon view options of container window
        set arrangement of viewOptions to not arranged
        set icon size of viewOptions to 80
        set text size of viewOptions to 12
        set position of item "QuicPair.app" of container window to {125, 180}
        set position of item "アプリケーション" of container window to {375, 180}
        set position of item "お読みください.txt" of container window to {250, 320}
        close
        open
        update without registering applications
        delay 2
    end tell
end tell
EOF

# Add background
if [ -f "$BACKGROUND_IMG" ]; then
    echo -e "${YELLOW}背景画像を追加中...${NC}"
    mkdir -p "$MOUNT_POINT/.background"
    cp "$BACKGROUND_IMG" "$MOUNT_POINT/.background/dmg-background.png"
    
    osascript <<EOF
tell application "Finder"
    tell disk "$VOLUME_NAME"
        set background picture of container window to file ".background:dmg-background.png"
    end tell
end tell
EOF
    
    SetFile -a V "$MOUNT_POINT/.background"
fi

# Add volume icon
if [ -f "$VOLUME_ICON" ]; then
    echo -e "${YELLOW}ボリュームアイコンを追加中...${NC}"
    cp "$VOLUME_ICON" "$MOUNT_POINT/.VolumeIcon.icns"
    SetFile -c icnC "$MOUNT_POINT/.VolumeIcon.icns"
    SetFile -a C "$MOUNT_POINT"
fi

# Finalize
echo -e "${YELLOW}DMGを完成させています...${NC}"
sync
hdiutil detach "$DEVICE"

# Convert to compressed
hdiutil convert "${DMG_PATH}.temp" \
    -format UDZO \
    -imagekey zlib-level=9 \
    -o "$DMG_PATH"

rm -f "${DMG_PATH}.temp"
rm -rf "$DMG_DIR"

# Sign
if command -v codesign &> /dev/null; then
    echo -e "${YELLOW}DMGに署名中...${NC}"
    IDENTITY=$(security find-identity -v -p codesigning | grep "Developer ID Application" | head -1 | awk -F'"' '{print $2}')
    if [ -n "$IDENTITY" ]; then
        codesign --force --sign "$IDENTITY" "$DMG_PATH"
    fi
fi

# Show result
SIZE=$(du -h "$DMG_PATH" | cut -f1)
echo -e "${GREEN}✅ 日本語版DMGが作成されました！${NC}"
echo "   パス: $DMG_PATH"
echo "   サイズ: $SIZE"
echo ""
echo "次のステップ: ./scripts/notarize.sh で公証"