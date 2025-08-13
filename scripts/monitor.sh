#!/bin/bash

# Aether Daemon Monitor Script
# Shows real-time activity and AI analysis

GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
RED='\033[0;31m'
NC='\033[0m' # No Color

clear
echo -e "${BLUE}═══════════════════════════════════════════════════════════════${NC}"
echo -e "${GREEN}           Aether System Monitor - AI-Powered Orchestration${NC}"
echo -e "${BLUE}═══════════════════════════════════════════════════════════════${NC}"
echo ""

# Check if daemon is running
if pgrep aetherd > /dev/null; then
    echo -e "${GREEN}✓ Daemon Status: RUNNING${NC}"
else
    echo -e "${RED}✗ Daemon Status: NOT RUNNING${NC}"
    exit 1
fi

echo ""
echo "Monitoring AI analysis activity (refreshes every 10 seconds)..."
echo "Press Ctrl+C to exit"
echo ""

# Monitor the bridge log for AI activity
if [ -f /home/ken/darkfoo/bridge-v2.log ]; then
    echo -e "${YELLOW}AI Model Activity:${NC}"
    tail -f /home/ken/darkfoo/bridge-v2.log | grep --line-buffered "Bridge" | while read line; do
        if echo "$line" | grep -q "Request"; then
            echo -e "${BLUE}[$(date '+%H:%M:%S')] AI Request sent${NC}"
        elif echo "$line" | grep -q "Response"; then
            response_time=$(echo "$line" | grep -oP 'Time: \K[0-9.]+')
            tokens=$(echo "$line" | grep -oP 'Length: \K[0-9]+')
            echo -e "${GREEN}[$(date '+%H:%M:%S')] AI Response: ${tokens} chars in ${response_time}s${NC}"
        fi
    done &
fi

# Also monitor daemon logs
DAEMON_PID=$(pgrep aetherd)
if [ ! -z "$DAEMON_PID" ]; then
    echo ""
    echo -e "${YELLOW}System Telemetry:${NC}"
    
    # Use strace to watch daemon activity (requires sudo)
    if command -v strace &> /dev/null; then
        sudo strace -p $DAEMON_PID -e trace=write -s 200 2>&1 | grep --line-buffered "Memory\|inference\|Decision" | while read line; do
            if echo "$line" | grep -q "Memory stats"; then
                mem_usage=$(echo "$line" | grep -oP 'used_percent=[0-9.]+')
                echo -e "${BLUE}[$(date '+%H:%M:%S')] Memory Check: ${mem_usage}%${NC}"
            elif echo "$line" | grep -q "inference"; then
                echo -e "${YELLOW}[$(date '+%H:%M:%S')] AI Analysis triggered${NC}"
            elif echo "$line" | grep -q "Decision"; then
                decision=$(echo "$line" | grep -oP 'decision=\w+')
                echo -e "${GREEN}[$(date '+%H:%M:%S')] AI Decision: ${decision}${NC}"
            fi
        done
    fi
fi

wait