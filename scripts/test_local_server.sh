#!/bin/bash
# Test local server for landing page

echo "Starting local server for QuicSuite landing page..."
echo "Visit http://localhost:8000 to view the site"
echo "Press Ctrl+C to stop"

cd landing-page
python3 -m http.server 8000