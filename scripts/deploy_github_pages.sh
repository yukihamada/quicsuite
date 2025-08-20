#!/bin/bash
# Deploy to GitHub Pages

set -euo pipefail

echo "Deploying to GitHub Pages..."

# Create a temporary git repo for deployment
DEPLOY_DIR=$(mktemp -d)
cp -r landing-page/* "$DEPLOY_DIR/"

cd "$DEPLOY_DIR"

# Initialize git repo
git init
git add .
git commit -m "Deploy QuicSuite landing page"

# Push to GitHub Pages
echo ""
echo "To complete deployment:"
echo "1. Create a new repository on GitHub (e.g., 'quicsuite-landing')"
echo "2. Run these commands:"
echo ""
echo "cd $DEPLOY_DIR"
echo "git remote add origin https://github.com/YOUR_USERNAME/quicsuite-landing.git"
echo "git branch -M main"
echo "git push -u origin main"
echo ""
echo "3. Go to Settings > Pages in your GitHub repo"
echo "4. Select 'Deploy from a branch' and choose 'main'"
echo "5. Your site will be available at: https://YOUR_USERNAME.github.io/quicsuite-landing"