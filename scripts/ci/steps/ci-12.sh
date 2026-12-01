#!/bin/bash
start_forwards() {
	kubectl -n fitness-platform-production port-forward --pod-running-timeout=10m svc/classifier 18001:8001 &
	CLASSIFIER_PID=$!
	kubectl -n fitness-platform-production port-forward --pod-running-timeout=10m svc/ml-generator 18002:8002 &
	GAN_PID=$!
}

stop_forwards() {
	kill "$CLASSIFIER_PID" "$GAN_PID" 2>/dev/null || true
}

trap stop_forwards EXIT

start_forwards
for _ in $(seq 1 30); do
	curl -fsS http://127.0.0.1:18001/health >/dev/null 2>&1 && break
	sleep 1
done

for attempt in 1 2; do
	if python scripts/ml-e2e.py --classifier-url http://127.0.0.1:18001 --gan-url http://127.0.0.1:18002; then
		exit 0
	fi
	echo "ML E2E attempt $attempt/2 failed; restarting port-forwards..." >&2
	stop_forwards
	sleep 5
	start_forwards
	for _ in $(seq 1 30); do
		curl -fsS http://127.0.0.1:18001/health >/dev/null 2>&1 && break
		sleep 1
	done
done
exit 1
