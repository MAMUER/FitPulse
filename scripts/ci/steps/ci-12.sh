#!/bin/bash
kubectl -n fitness-platform-production port-forward svc/classifier 18001:8001 &
CLASSIFIER_PID=$!
kubectl -n fitness-platform-production port-forward svc/ml-generator 18002:8002 &
GAN_PID=$!
trap 'kill $CLASSIFIER_PID $GAN_PID 2>/dev/null || true' EXIT
for _ in $(seq 1 10); do
  curl -fsS http://127.0.0.1:18001/health >/dev/null 2>&1 && break
  sleep 1
done
python scripts/ml-e2e.py --classifier-url http://127.0.0.1:18001 --gan-url http://127.0.0.1:18002
