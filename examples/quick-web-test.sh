#!/bin/bash

# Quick HTTP Basic Auth brute-force test script
# Usage: ./quick-web-test.sh <target_url>

if [ $# -eq 0 ]; then
    echo "Usage: $0 <target_url>"
    echo "Example: $0 http://192.168.1.100/admin"
    echo "Example: $0 https://example.com:8443/manager"
    exit 1
fi

TARGET=$1

echo "🚀 Starting HTTP Basic Auth brute-force against $TARGET"
echo "📁 Using example wordlists..."

# Check if hydraxgo exists
if [ ! -f "../hydraxgo" ]; then
    echo "❌ hydraxgo binary not found. Please build it first:"
    echo "   cd .. && go build -o hydraxgo ."
    exit 1
fi

# Run the attack
../hydraxgo -t "$TARGET" -m http_basic \
    -L web-usernames.txt \
    -P common-passwords.txt \
    -T 8 -w 10s -v \
    -o web_results_$(date +%Y%m%d_%H%M%S).txt

echo "✅ Attack completed. Check the results file for successful logins."