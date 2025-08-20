#!/bin/bash
# Quick share using file transfer services

echo "QuicSuite Quick Share Options:"
echo ""
echo "1. Create a ZIP file for easy sharing:"
echo ""

# Create a zip of the landing page
cd landing-page
zip -r ../quicsuite-landing.zip .
cd ..

echo "✅ Created: quicsuite-landing.zip"
echo ""
echo "2. Share options:"
echo ""
echo "   a) WeTransfer: https://wetransfer.com"
echo "      - Upload quicsuite-landing.zip"
echo "      - No account needed"
echo "      - Get shareable link"
echo ""
echo "   b) Google Drive / Dropbox / OneDrive"
echo "      - Upload the ZIP file"
echo "      - Share public link"
echo ""
echo "   c) GitHub Gist (for single file)"
echo "      - Go to: https://gist.github.com"
echo "      - Paste index.html content"
echo "      - Save and share link"
echo ""
echo "3. Or use Python local server:"
echo "   cd landing-page && python3 -m http.server 8000"
echo "   Then share your IP: $(ipconfig getifaddr en0 2>/dev/null || echo "your-ip"):8000"