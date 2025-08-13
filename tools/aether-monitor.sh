#!/bin/bash

# Aether AI Monitor - Detailed view of AI interactions and system state

API_URL="http://127.0.0.1:9090/api/v1"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color
BOLD='\033[1m'

function show_header() {
    clear
    echo -e "${CYAN}${BOLD}╔════════════════════════════════════════════════════════════════════╗${NC}"
    echo -e "${CYAN}${BOLD}║           AETHER AI SYSTEM MONITOR - DETAILED VIEW                ║${NC}"
    echo -e "${CYAN}${BOLD}╚════════════════════════════════════════════════════════════════════╝${NC}"
    echo ""
}

function show_ai_stats() {
    echo -e "${YELLOW}${BOLD}AI Analysis Statistics:${NC}"
    echo -e "${YELLOW}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    
    stats=$(curl -s "$API_URL/ai/stats")
    
    total_requests=$(echo "$stats" | jq -r '.total_requests // 0')
    successful=$(echo "$stats" | jq -r '.successful // 0')
    failed=$(echo "$stats" | jq -r '.failed // 0')
    avg_response=$(echo "$stats" | jq -r '.avg_response_time // 0' | xargs printf "%.2f")
    last_request=$(echo "$stats" | jq -r '.last_request_time // "Never"')
    
    echo -e "  ${BOLD}Total Requests:${NC} $total_requests"
    echo -e "  ${GREEN}${BOLD}Successful:${NC} ${GREEN}$successful${NC}"
    echo -e "  ${RED}${BOLD}Failed:${NC} ${RED}$failed${NC}"
    echo -e "  ${BOLD}Avg Response Time:${NC} ${avg_response}s"
    echo -e "  ${BOLD}Last Request:${NC} $last_request"
    echo ""
}

function show_recent_decisions() {
    echo -e "${PURPLE}${BOLD}Recent AI Decisions (Last 5):${NC}"
    echo -e "${PURPLE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    
    stats=$(curl -s "$API_URL/ai/stats")
    
    echo "$stats" | jq -r '.decision_history[-5:] | reverse | .[] | 
        "  [\(.decision // "unknown")] \(.description // .reason // "No description")" | .[0:80]'
    
    echo ""
}

function show_system_metrics() {
    echo -e "${GREEN}${BOLD}System Metrics:${NC}"
    echo -e "${GREEN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    
    system=$(curl -s "$API_URL/system")
    
    mem_percent=$(echo "$system" | jq -r '.memory.current_percent // 0' | xargs printf "%.1f")
    events_total=$(echo "$system" | jq -r '.events.total_processed // 0')
    events_per_min=$(echo "$system" | jq -r '.events.per_minute // 0' | xargs printf "%.1f")
    cpu_usage=$(echo "$system" | jq -r '.cpu.usage_percent // 0' | xargs printf "%.1f")
    uptime=$(echo "$system" | jq -r '.uptime // 0' | xargs printf "%.0f")
    
    # Calculate uptime in human readable format
    uptime_hours=$(( uptime / 3600 ))
    uptime_minutes=$(( (uptime % 3600) / 60 ))
    uptime_seconds=$(( uptime % 60 ))
    
    echo -e "  ${BOLD}Memory Usage:${NC} ${mem_percent}%"
    echo -e "  ${BOLD}CPU Usage:${NC} ${cpu_usage}%"
    echo -e "  ${BOLD}Events Processed:${NC} $events_total (${events_per_min}/min)"
    echo -e "  ${BOLD}Uptime:${NC} ${uptime_hours}h ${uptime_minutes}m ${uptime_seconds}s"
    echo ""
}

function show_memory_details() {
    echo -e "${BLUE}${BOLD}Memory Details:${NC}"
    echo -e "${BLUE}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    
    system=$(curl -s "$API_URL/system")
    
    total_mb=$(echo "$system" | jq -r '.memory.details.MemTotal_MB // 0')
    free_mb=$(echo "$system" | jq -r '.memory.details.MemFree_MB // 0')
    available_mb=$(echo "$system" | jq -r '.memory.details.MemAvailable_MB // 0')
    cached_mb=$(echo "$system" | jq -r '.memory.details.Cached_MB // 0')
    
    echo -e "  ${BOLD}Total:${NC} ${total_mb} MB"
    echo -e "  ${BOLD}Free:${NC} ${free_mb} MB"
    echo -e "  ${BOLD}Available:${NC} ${available_mb} MB"
    echo -e "  ${BOLD}Cached:${NC} ${cached_mb} MB"
    echo ""
}

function show_ai_interactions() {
    echo -e "${CYAN}${BOLD}Latest AI Interaction Details:${NC}"
    echo -e "${CYAN}━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━${NC}"
    
    interactions=$(curl -s "$API_URL/ai/interactions")
    
    # Get the last interaction
    last_interaction=$(echo "$interactions" | jq -r '.interactions[-1] // empty')
    
    if [ -n "$last_interaction" ]; then
        request_id=$(echo "$last_interaction" | jq -r '.request_id // "N/A"')
        context=$(echo "$last_interaction" | jq -r '.context // "N/A"')
        query=$(echo "$last_interaction" | jq -r '.query // "N/A"')
        response_time=$(echo "$last_interaction" | jq -r '.response_time_seconds // 0' | xargs printf "%.2f")
        tokens=$(echo "$last_interaction" | jq -r '.tokens_used // 0')
        decision=$(echo "$last_interaction" | jq -r '.decision // "N/A"')
        
        echo -e "  ${BOLD}Request ID:${NC} $request_id"
        echo -e "  ${BOLD}Context:${NC} $context"
        echo -e "  ${BOLD}Query:${NC} $query"
        echo -e "  ${BOLD}Decision:${NC} $decision"
        echo -e "  ${BOLD}Response Time:${NC} ${response_time}s"
        echo -e "  ${BOLD}Tokens Used:${NC} $tokens"
        
        # Show truncated response
        response=$(echo "$last_interaction" | jq -r '.response // "N/A"' | head -c 200)
        echo -e "  ${BOLD}Response Preview:${NC}"
        echo -e "    $response..."
    else
        echo -e "  No interactions recorded yet"
    fi
    echo ""
}

function watch_mode() {
    while true; do
        show_header
        show_ai_stats
        show_system_metrics
        show_memory_details
        show_recent_decisions
        show_ai_interactions
        
        echo -e "${BOLD}Press Ctrl+C to exit. Refreshing in 5 seconds...${NC}"
        sleep 5
    done
}

# Main execution
case "${1:-watch}" in
    once)
        show_header
        show_ai_stats
        show_system_metrics
        show_memory_details
        show_recent_decisions
        show_ai_interactions
        ;;
    watch|*)
        watch_mode
        ;;
esac