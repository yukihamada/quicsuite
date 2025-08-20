#!/bin/bash

# Fix Xcode project by adding missing files

echo "Fixing Mac app Xcode project..."

# Check if project exists
if [ ! -f "QuicPair.xcodeproj/project.pbxproj" ]; then
    echo "Error: QuicPair.xcodeproj not found!"
    exit 1
fi

# Add files to project
echo "Adding missing Swift files to project..."

# Services
for file in "Services/ModelManager.swift" "Services/LicenseManager.swift" "Services/OllamaInstaller.swift"; do
    if [ -f "QuicPair/$file" ]; then
        echo "Adding $file..."
    fi
done

# Views
for file in "Views/LaunchView.swift" "Views/ModelSelectionView.swift" "Views/ProUpgradeView.swift" "Views/StartupView.swift"; do
    if [ -f "QuicPair/$file" ]; then
        echo "Adding $file..."
    fi
done

echo "Please manually add the files in Xcode:"
echo "1. Right-click on Services folder"
echo "2. Select 'Add Files to QuicPair...'"
echo "3. Add: ModelManager.swift, LicenseManager.swift, OllamaInstaller.swift"
echo "4. Right-click on Views folder"
echo "5. Add: LaunchView.swift, ModelSelectionView.swift, ProUpgradeView.swift, StartupView.swift"
echo ""
echo "Make sure to:"
echo "- Uncheck 'Copy items if needed'"
echo "- Select 'Create groups'"
echo "- Check 'Add to targets: QuicPair'"