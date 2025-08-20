#!/bin/bash
# Deploy to Netlify using CLI

set -euo pipefail

echo "Deploying to Netlify..."

# Check if netlify-cli is installed
if ! command -v netlify &> /dev/null; then
    echo "Installing netlify-cli..."
    npm install -g netlify-cli
fi

# Deploy
cd landing-page

# Deploy without login (creates temporary site)
echo "Deploying to temporary Netlify site..."
netlify deploy --dir . --prod

echo ""
echo "To make this permanent:"
echo "1. Create a free Netlify account"
echo "2. Run: netlify init"
echo "3. Run: netlify deploy --prod"