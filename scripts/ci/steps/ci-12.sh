#!/bin/bash

NAMESPACE="fitness-platform-production"
CLASSIFIER_PID=""
GAN_PID=""

start_forwards() {
	kubectl -n "$NAMESPACE" port-forward --pod-running-timeout=10m svc/classifier 18001:8001 &
	CLASSIFIER_PID=$!
	kubectl -n "$NAMESPACE" port-forward --pod-running-timeout=10m svc/ml-generator 18002:8002 &
	GAN_PID=$!
}

stop_forwards() {
	if [[ -n "$CLASSIFIER_PID" ]]; then
		kill "$CLASSIFIER_PID" 2>/dev/null || true
	fi
	if [[ -n "$GAN_PID" ]]; then
		kill "$GAN_PID" 2>/dev/null || true
	fi
	if [[ -n "$CLASSIFIER_PID" ]]; then
		wait "$CLASSIFIER_PID" 2>/dev/null || true
	fi
	if [[ -n "$GAN_PID" ]]; then
		wait "$GAN_PID" 2>/dev/null || true
	fi
	CLASSIFIER_PID=""
	GAN_PID=""
}

wait_for_health() {
	local name="$1"
	local url="$2"
	local pid="$3"
	local timeout="${4:-90}"
	local waited=0
	while ((waited < timeout)); do
		if ! kill -0 "$pid" 2>/dev/null; then
			echo "port-forward for $name exited before $url became ready" >&2
			return 1
		fi
		if curl -fsS --max-time 5 "$url" >/dev/null 2>&1; then
			echo "OK $name health: $url"
			return 0
		fi
		sleep 2
		waited=$((waited + 2))
	done
	echo "Timed out after ${timeout}s waiting for $name health at $url" >&2
	return 1
}

wait_for_services() {
	local failed=0
	wait_for_health classifier http://127.0.0.1:18001/health "$CLASSIFIER_PID" 90 || failed=1
	wait_for_health gan http://127.0.0.1:18002/health "$GAN_PID" 90 || failed=1
	return "$failed"
}

collect_ml_diagnostics() {
	echo "=== ML service diagnostics ===" >&2
	kubectl -n "$NAMESPACE" get pods -l 'app in (classifier,ml-generator)' -o wide >&2 || true
	kubectl -n "$NAMESPACE" describe pods -l app=ml-generator >&2 || true
	kubectl -n "$NAMESPACE" logs -l app=ml-generator --tail=150 --max-log-requests=2 >&2 || true
	kubectl -n "$NAMESPACE" logs -l app=classifier --tail=80 --max-log-requests=4 >&2 || true
	kubectl -n "$NAMESPACE" get events --sort-by=.lastTimestamp 2>/dev/null | tail -n 40 >&2 || true
}

trap stop_forwards EXIT

for attempt in 1 2; do
	echo "ML E2E attempt $attempt/2"
	start_forwards
	if ! wait_for_services; then
		echo "ML services did not become healthy on attempt $attempt/2" >&2
		collect_ml_diagnostics
		stop_forwards
		sleep 5
		continue
	fi
	if python scripts/ml-e2e.py --classifier-url http://127.0.0.1:18001 --gan-url http://127.0.0.1:18002; then
		exit 0
	fi
	echo "ML E2E attempt $attempt/2 failed; collecting diagnostics..." >&2
	collect_ml_diagnostics
	stop_forwards
	sleep 5
done
echo "ML E2E failed after 2 attempts" >&2
exit 1
