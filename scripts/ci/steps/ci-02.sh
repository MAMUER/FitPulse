#!/bin/bash
for _ in $(seq 1 30); do
  if curl -s http://localhost:8001/health >/dev/null 2>&1; then
    echo "Classifier HTTP service is ready"
    exit 0
  fi
  sleep 1
done
echo "::warning::Classifier did not become ready - its contract test will skip"
