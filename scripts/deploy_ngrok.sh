#!/bin/bash
# Temporarily expose local server using ngrok

set -euo pipefail

echo "Setting up temporary public URL with ngrok..."

# Check if ngrok is installed
if ! command -v ngrok &> /dev/null; then
    echo "Please install ngrok first:"
    echo "brew install ngrok/ngrok/ngrok"
    echo "or download from: https://ngrok.com/download"
    exit 1
fi

# Start local server in background
cd landing-page
python3 -m http.server 8000 &
SERVER_PID=$!

# Give server time to start
sleep 2

# Start ngrok
echo ""
echo "Starting ngrok tunnel..."
echo "Your public URL will appear below:"
echo ""
ngrok http 8000

# Cleanup on exit
trap "kill $SERVER_PID" EXIT