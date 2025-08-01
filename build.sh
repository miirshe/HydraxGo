#!/bin/bash

echo "🚀 Building HydraxGo for multiple platforms..."

# Clean previous builds
echo "🧹 Cleaning previous builds..."
rm -f hydraxgo-* hydraxgo credential-brute-forcer

# Create builds directory
mkdir -p builds

# Build for Linux (most common for pentesting)
echo "🐧 Building for Linux AMD64..."
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o builds/hydraxgo-linux-amd64 .

# Build for Linux ARM64 (Raspberry Pi, newer ARM systems)
echo "🐧 Building for Linux ARM64..."
GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o builds/hydraxgo-linux-arm64 .

# Build for Windows
echo "🪟 Building for Windows AMD64..."
GOOS=windows GOARCH=amd64 go build -ldflags="-s -w" -o builds/hydraxgo-windows-amd64.exe .

# Build for macOS Intel
echo "🍎 Building for macOS AMD64..."
GOOS=darwin GOARCH=amd64 go build -ldflags="-s -w" -o builds/hydraxgo-darwin-amd64 .

# Build for macOS Apple Silicon
echo "🍎 Building for macOS ARM64..."
GOOS=darwin GOARCH=arm64 go build -ldflags="-s -w" -o builds/hydraxgo-darwin-arm64 .

# Make Linux/macOS binaries executable
chmod +x builds/hydraxgo-linux-*
chmod +x builds/hydraxgo-darwin-*

echo "✅ Build complete!"
echo ""
echo "📦 Generated binaries:"
ls -la builds/

echo ""
echo "🎯 For Kali Linux, use: builds/hydraxgo-linux-amd64"
echo "🎯 For Windows, use: builds/hydraxgo-windows-amd64.exe"
echo "🎯 For macOS Intel, use: builds/hydraxgo-darwin-amd64"
echo "🎯 For macOS Apple Silicon, use: builds/hydraxgo-darwin-arm64"

# Create a quick test
echo ""
echo "🧪 Quick test of Linux binary:"
if command -v file &> /dev/null; then
    file builds/hydraxgo-linux-amd64
else
    echo "File command not available, skipping binary verification"
fi