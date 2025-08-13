#!/bin/bash

echo "=== AI Feedback Verification ==="
echo

echo "1. Checking AI interactions endpoint:"
INTERACTIONS=$(curl -s http://127.0.0.1:9090/api/v1/ai/interactions | jq '.count')
echo "   Total interactions: $INTERACTIONS"

echo
echo "2. Latest AI interaction:"
curl -s http://127.0.0.1:9090/api/v1/ai/interactions | jq '.interactions[-1] | {
    timestamp: .timestamp,
    cpu: .input_data.cpu.usage_percent,
    memory: .input_data.memory.MemUsedPercent,
    decision: .decision,
    response: (.response | if length > 100 then .[0:100] + "..." else . end)
}'

echo
echo "3. Current system metrics:"
curl -s http://127.0.0.1:9090/api/v1/system | jq '{
    cpu: .cpu.usage_percent,
    memory: .memory.MemUsedPercent
}'

echo
echo "4. Dashboard URLs:"
echo "   Main Dashboard: http://localhost:8082/"
echo "   AI Test Page: http://localhost:8082/ai-test.html"
echo
echo "The AI Analysis panel should now show:"
echo "- Recent AI interactions with severity colors"
echo "- CPU and Memory percentages at time of analysis"
echo "- AI decisions (maintain/optimize/etc)"
echo "- Timestamps for each analysis"