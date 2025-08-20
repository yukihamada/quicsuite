#!/bin/bash

echo "Starting QuicPair..."

# First check if the server is already running
if ! pgrep -x "quicpair-server" > /dev/null; then
    echo "Starting Go server..."
    cd /Users/yuki/QuicPair/server
    ./quicpair-server > /tmp/quicpair-server.log 2>&1 &
    echo "Server started with PID: $!"
    sleep 2
else
    echo "Server is already running"
fi

# Open the Mac app
echo "Opening QuicPair Mac app..."
open /Users/yuki/QuicPair/mac-app/build/Debug/QuicPair.app

echo "QuicPair is now running!"
echo ""
echo "New features you can try:"
echo "- Click the 'New Chat' button (square and pencil icon) to start a fresh conversation"
echo "- Click the 'Chat History' button (clock icon) to view past conversations"
echo "- Export conversations from the history view"