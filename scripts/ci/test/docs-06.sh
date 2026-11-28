#!/bin/bash
LATEST_NODE=$(curl -s https://nodejs.org/dist/index.json | jq -r '.[[]] | select(.lts != false) | .version' | head -1 | sed 's/v//' | tr -d ' ')
echo "latest=$LATEST_NODE" >> "$GITHUB_OUTPUT"
CURRENT_NODE=$([[ -f .nvmrc ]] && tr -d ' ' < .nvmrc || echo "26")
echo "current=$CURRENT_NODE" >> "$GITHUB_OUTPUT"
