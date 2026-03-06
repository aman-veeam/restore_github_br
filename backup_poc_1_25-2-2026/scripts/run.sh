#!/bin/bash
# GitHub Streaming Backup & Restore - Environment Setup Script for Linux/Mac
# This script loads environment variables from .env file and runs the application

set -e

# Change to project root directory (parent of scripts/)
cd "$(dirname "$0")/.."

echo "Loading environment variables from config/.env file..."

if [ ! -f config/.env ]; then
    echo "ERROR: config/.env file not found!"
    echo "Please copy scripts/.env.example to config/.env and configure it with your values."
    exit 1
fi

# Load environment variables from .env file
set -a
source config/.env
set +a

echo "Environment variables loaded successfully!"
echo ""

# Check if we should just set variables or run the application
if [ "$1" = "--set-only" ]; then
    echo "Environment variables have been exported for this session."
    exit 0
fi

# Run the application
echo "Starting GitHub Streaming Backup & Restore..."
echo ""

go run .

if [ $? -eq 0 ]; then
    echo ""
    echo "Application completed successfully!"
else
    echo ""
    echo "ERROR: Application failed! Check the error messages above."
    exit 1
fi
