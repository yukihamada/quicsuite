#!/bin/bash
# Deploy to Cloudflare Pages

set -euo pipefail

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m'

echo -e "${BLUE}Deploying QuicSuite to Cloudflare Pages...${NC}"

# Change to landing page directory
cd landing-page

# Check if wrangler is installed
if ! command -v wrangler &> /dev/null; then
    echo -e "${RED}Error: wrangler CLI not found${NC}"
    echo "Install with: npm install -g wrangler"
    exit 1
fi

# Check if logged in to Cloudflare
if ! wrangler whoami &> /dev/null; then
    echo -e "${BLUE}Please log in to Cloudflare:${NC}"
    wrangler login
fi

# Build the site (if needed)
echo -e "${BLUE}Preparing site for deployment...${NC}"

# Create a simple 404 page
cat > 404.html <<EOF
<!DOCTYPE html>
<html lang="ja">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>404 - ページが見つかりません | QuicSuite</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif;
            display: flex;
            align-items: center;
            justify-content: center;
            height: 100vh;
            margin: 0;
            background: #f8fafc;
        }
        .container {
            text-align: center;
        }
        h1 {
            font-size: 4rem;
            margin: 0;
            color: #2563eb;
        }
        p {
            font-size: 1.5rem;
            color: #64748b;
            margin: 1rem 0;
        }
        a {
            color: #2563eb;
            text-decoration: none;
            font-weight: 600;
        }
        a:hover {
            text-decoration: underline;
        }
    </style>
</head>
<body>
    <div class="container">
        <h1>404</h1>
        <p>ページが見つかりません</p>
        <a href="/">ホームに戻る</a>
    </div>
</body>
</html>
EOF

# Create favicon if not exists
if [ ! -f favicon.png ]; then
    echo -e "${BLUE}Creating placeholder favicon...${NC}"
    # Create a simple 16x16 PNG (base64 encoded blue square)
    echo "iVBORw0KGgoAAAANSUhEUgAAABAAAAAQCAYAAAAf8/9hAAAABHNCSVQICAgIfAhkiAAAAAlwSFlzAAAAbwAAAG8B8aLcQwAAABl0RVh0U29mdHdhcmUAd3d3Lmlua3NjYXBlLm9yZ5vuPBoAAABFSURBVDiNY2RgYPjPQAFgolCzBgMDwwYGBoYNDAwMG0jVzEKqZpBmJlI1M5FjADOJmpnJcQEziZqZKfEGM4mamSnxBgBWnwYJqZE5ZwAAAABJRU5ErkJggg==" | base64 -d > favicon.png
fi

# Deploy to Cloudflare Pages
echo -e "${BLUE}Deploying to Cloudflare Pages...${NC}"

# For initial deployment
if ! wrangler pages project list | grep -q "quicsuite"; then
    echo -e "${BLUE}Creating new Pages project...${NC}"
    wrangler pages project create quicsuite --production-branch main
fi

# Deploy
wrangler pages deploy . --project-name=quicsuite

echo -e "${GREEN}Deployment complete!${NC}"
echo -e "Your site will be available at: https://quicsuite.pages.dev"
echo -e "Custom domain setup: https://dash.cloudflare.com/pages/project/quicsuite"