#!/bin/bash

# Test script to simulate memory pressure and trigger AI analysis

echo "Memory Spike Test - This will allocate memory to trigger AI analysis"
echo "Current memory usage:"
free -h

echo ""
echo "Allocating 50GB of memory for 30 seconds..."
echo "This should push memory usage above 70% threshold"

# Use stress-ng if available, otherwise use dd
if command -v stress-ng &> /dev/null; then
    echo "Using stress-ng to allocate memory..."
    timeout 30 stress-ng --vm 1 --vm-bytes 50G --vm-keep &
else
    echo "stress-ng not found, using alternative method..."
    # Alternative: create a large file in tmpfs
    dd if=/dev/zero of=/dev/shm/test_mem bs=1G count=50 &
    PID=$!
    sleep 30
    kill $PID 2>/dev/null
    rm -f /dev/shm/test_mem
fi

echo ""
echo "Waiting for memory allocation..."
sleep 5

echo "Memory usage during spike:"
free -h

echo ""
echo "Checking if AI was triggered..."
sleep 10

# Check logs for AI activity
echo "Recent AI activity:"
tail -20 /tmp/aether.log | grep -E "AI inference|memory pressure" || echo "No AI activity found"

echo ""
echo "Memory after cleanup:"
free -h

echo "Test complete!"