#!/bin/bash
LATEST_GO=$(curl -s https://go.dev/dl/?mode=json | jq -r '.[[0]].version' | sed 's/go//' | sed 's/^v//' | tr -d ' ')
echo "latest=$LATEST_GO" >> "$GITHUB_OUTPUT"
CURRENT_GO=$(grep -E '^go [[0-9]]+\.[[0-9]]+(\.[[0-9]]+)?' go.mod | sed 's/go //' | tr -d ' ')
echo "current=$CURRENT_GO" >> "$GITHUB_OUTPUT"
