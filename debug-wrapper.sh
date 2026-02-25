#!/bin/bash
# Wrapper that logs all stdin/stdout between GoVega and the MCP server
LOG="/tmp/mcp-debug.log"
echo "=== MCP session started $(date) ===" >> "$LOG"

# Use tee to capture both directions
synkedup-vega-mcp 2>>"$LOG" | while IFS= read -r line; do
    echo "OUT: $line" >> "$LOG"
    echo "$line"
done &
PID=$!

while IFS= read -r line; do
    echo "IN:  $line" >> "$LOG"
    echo "$line"
done >&0

wait $PID
