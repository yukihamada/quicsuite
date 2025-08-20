#!/bin/bash

echo "Testing Mac app new chat and history features..."

# First, make sure the Go server is running
echo "1. Starting Go server..."
cd /Users/yuki/QuicPair/server
./quicpair-server &
SERVER_PID=$!
sleep 2

# Open the Mac app
echo "2. Opening QuicPair Mac app..."
open /Users/yuki/QuicPair/mac-app/build/Debug/QuicPair.app

echo ""
echo "Please test the following features:"
echo "- Click the 'New Chat' button (square and pencil icon) in the header"
echo "- Send a few messages to create a conversation"
echo "- Click the 'Chat History' button (clock icon) in the header"
echo "- Verify that conversations are listed and can be viewed"
echo "- Try exporting a conversation"
echo ""
echo "Press Enter when done testing..."
read

# Cleanup
echo "Stopping server..."
kill $SERVER_PID

echo "Test complete!"