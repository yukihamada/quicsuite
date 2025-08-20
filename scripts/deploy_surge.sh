#!/bin/bash
# Deploy to Surge.sh (instant static hosting)

set -euo pipefail

echo "Deploying to Surge.sh..."

# Check if surge is installed
if ! command -v surge &> /dev/null; then
    echo "Installing surge..."
    npm install -g surge
fi

# Deploy
cd landing-page
surge .

echo ""
echo "Your site is now live!"
echo "You can update it anytime by running: surge landing-page"