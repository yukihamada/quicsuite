#!/bin/bash
# Deploy to Vercel

echo "Deploying to Vercel..."

cd landing-page

# Use npx to run vercel without installing globally
npx vercel --yes --prod

echo ""
echo "Deployment complete!"
echo "You can manage your deployment at: https://vercel.com"