#!/bin/bash
# Setup Xcode project for QuicSuite

set -euo pipefail

echo "Setting up Xcode project..."

# Create a minimal xcconfig file
cat > QuicPair.xcconfig <<EOF
PRODUCT_NAME = QuicPair
PRODUCT_BUNDLE_IDENTIFIER = com.quicsuite.quicpair
MACOSX_DEPLOYMENT_TARGET = 13.0
SWIFT_VERSION = 5.0
CODE_SIGN_IDENTITY = -
CODE_SIGNING_REQUIRED = NO
DEVELOPMENT_TEAM = 
EOF

# Create shared scheme
mkdir -p QuicPair.xcodeproj/xcshareddata/xcschemes

cat > QuicPair.xcodeproj/xcshareddata/xcschemes/QuicPair.xcscheme <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<Scheme
   LastUpgradeVersion = "1500"
   version = "1.3">
   <BuildAction
      parallelizeBuildables = "YES"
      buildImplicitDependencies = "YES">
      <BuildActionEntries>
         <BuildActionEntry
            buildForTesting = "YES"
            buildForRunning = "YES"
            buildForProfiling = "YES"
            buildForArchiving = "YES"
            buildForAnalyzing = "YES">
            <BuildableReference
               BuildableIdentifier = "primary"
               BlueprintIdentifier = "7555FF7A242A565900829871"
               BuildableName = "QuicPair.app"
               BlueprintName = "QuicPair"
               ReferencedContainer = "container:QuicPair.xcodeproj">
            </BuildableReference>
         </BuildActionEntry>
      </BuildActionEntries>
   </BuildAction>
   <TestAction
      buildConfiguration = "Debug"
      selectedDebuggerIdentifier = "Xcode.DebuggerFoundation.Debugger.LLDB"
      selectedLauncherIdentifier = "Xcode.DebuggerFoundation.Launcher.LLDB"
      shouldUseLaunchSchemeArgsEnv = "YES">
   </TestAction>
   <LaunchAction
      buildConfiguration = "Debug"
      selectedDebuggerIdentifier = "Xcode.DebuggerFoundation.Debugger.LLDB"
      selectedLauncherIdentifier = "Xcode.DebuggerFoundation.Launcher.LLDB"
      launchStyle = "0"
      useCustomWorkingDirectory = "NO"
      ignoresPersistentStateOnLaunch = "NO"
      debugDocumentVersioning = "YES"
      debugServiceExtension = "internal"
      allowLocationSimulation = "YES">
      <BuildableProductRunnable
         runnableDebuggingMode = "0">
         <BuildableReference
            BuildableIdentifier = "primary"
            BlueprintIdentifier = "7555FF7A242A565900829871"
            BuildableName = "QuicPair.app"
            BlueprintName = "QuicPair"
            ReferencedContainer = "container:QuicPair.xcodeproj">
         </BuildableReference>
      </BuildableProductRunnable>
   </LaunchAction>
   <ProfileAction
      buildConfiguration = "Release"
      shouldUseLaunchSchemeArgsEnv = "YES"
      savedToolIdentifier = ""
      useCustomWorkingDirectory = "NO"
      debugDocumentVersioning = "YES">
      <BuildableProductRunnable
         runnableDebuggingMode = "0">
         <BuildableReference
            BuildableIdentifier = "primary"
            BlueprintIdentifier = "7555FF7A242A565900829871"
            BuildableName = "QuicPair.app"
            BlueprintName = "QuicPair"
            ReferencedContainer = "container:QuicPair.xcodeproj">
         </BuildableReference>
      </BuildableProductRunnable>
   </ProfileAction>
   <AnalyzeAction
      buildConfiguration = "Debug">
   </AnalyzeAction>
   <ArchiveAction
      buildConfiguration = "Release"
      revealArchiveInOrganizer = "YES">
   </ArchiveAction>
</Scheme>
EOF

echo "Xcode setup complete!"
echo ""
echo "Next steps:"
echo "1. Open QuicPair.xcodeproj in Xcode"
echo "2. Select 'QuicPair' scheme"
echo "3. Build and run (Cmd+R)"
echo ""
echo "Or use command line:"
echo "./build-mac.sh"