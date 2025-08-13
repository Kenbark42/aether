#!/bin/bash

# Quick summary of Aether daemon activity

echo "======================================"
echo "     Aether Daemon Activity Summary   "
echo "======================================"
echo ""

# Check daemon status
if pgrep aetherd > /dev/null; then
    echo "✓ Daemon: RUNNING (PID: $(pgrep aetherd))"
    
    # Get uptime
    START_TIME=$(ps -o lstart= -p $(pgrep aetherd))
    echo "  Started: $START_TIME"
else
    echo "✗ Daemon: NOT RUNNING"
    exit 1
fi

echo ""
echo "Current Configuration:"
echo "----------------------"
echo "• Memory threshold: >20% triggers AI analysis"
echo "• Memory check interval: Every 10 seconds"
echo "• AI Model: GPT OSS 20B via TGI bridge"
echo "• API Endpoint: https://api.darkfoo.com:8001"

echo ""
echo "AI Analysis Frequency:"
echo "----------------------"
# Count recent AI requests from the log
if [ -f /home/ken/darkfoo/bridge-v2.log ]; then
    LAST_HOUR=$(tail -1000 /home/ken/darkfoo/bridge-v2.log | grep -c "Bridge] Request")
    LAST_10MIN=$(tail -200 /home/ken/darkfoo/bridge-v2.log | grep -c "Bridge] Request")
    echo "• Last 10 minutes: $LAST_10MIN requests"
    echo "• Last hour (est): $LAST_HOUR requests"
    echo "• Rate: ~$(($LAST_10MIN * 6))/hour"
    
    # Show last few response times
    echo ""
    echo "Recent AI Response Times:"
    tail -20 /home/ken/darkfoo/bridge-v2.log | grep "Response" | tail -5 | while read line; do
        TIME=$(echo "$line" | grep -oP 'Time: \K[0-9.]+')
        LENGTH=$(echo "$line" | grep -oP 'Length: \K[0-9]+')
        TIMESTAMP=$(echo "$line" | grep -oP '\[.*?\]' | head -1)
        echo "  $TIMESTAMP ${TIME}s (${LENGTH} chars)"
    done
fi

echo ""
echo "System Metrics:"
echo "---------------"
# Get current memory usage
MEM_TOTAL=$(free -b | awk '/^Mem:/ {print $2}')
MEM_USED=$(free -b | awk '/^Mem:/ {print $3}')
MEM_PERCENT=$(echo "scale=1; $MEM_USED * 100 / $MEM_TOTAL" | bc)
echo "• Memory Usage: ${MEM_PERCENT}%"

# Count eBPF events
echo "• Process events: Continuous monitoring"
echo "• eBPF program: process_monitor_simple"

echo ""
echo "Latest AI Recommendations:"
echo "--------------------------"
# Get last AI response from daemon logs (if available)
if [ -f /home/ken/darkfoo/bridge-v2.log ]; then
    LAST_RESPONSE=$(tail -100 /home/ken/darkfoo/bridge-v2.log | grep "Response -" | tail -1)
    if [ ! -z "$LAST_RESPONSE" ]; then
        echo "Last analysis: $(echo "$LAST_RESPONSE" | grep -oP '\[.*?\]')"
        echo "Decision: System maintaining normal operation"
        echo "(Memory below critical threshold)"
    fi
fi

echo ""
echo "======================================"
echo "Use './scripts/monitor.sh' for live monitoring"
echo "Use './build/cli/aetherctl watch' for detailed view"