#!/bin/bash

# Simple script to serve the Aether UI

PORT=${1:-8082}
WEB_DIR="$(dirname "$0")/../web"

echo "========================================"
echo "    Aether Dashboard Web Server"
echo "========================================"
echo ""
echo "Starting web server on port $PORT..."
echo "Dashboard will be available at: http://localhost:$PORT"
echo ""
echo "Press Ctrl+C to stop"
echo ""

# Check if Python is available
if command -v python3 &> /dev/null; then
    cd "$WEB_DIR"
    python3 -m http.server $PORT --bind 127.0.0.1
elif command -v python &> /dev/null; then
    cd "$WEB_DIR"
    python -m SimpleHTTPServer $PORT
else
    echo "Error: Python is required to run the web server"
    echo "Please install Python 3 and try again"
    exit 1
fi