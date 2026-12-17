#!/bin/bash
ready=false
for attempt in {1..6}; do
	response=""
	if response=$(curl -ksS --connect-timeout 5 --max-time 10 \
		-w $'\nHTTP_STATUS:%{http_code}' "${BASE_URL%/}/health" 2>&1); then
		curl_status=0
	else
		curl_status=$?
	fi
	http_status=$(printf '%s\n' "$response" | sed -n 's/^HTTP_STATUS://p' | tail -1)
	response_body=$(printf '%s\n' "$response" | sed '/^HTTP_STATUS:/d')
	if [[ "$curl_status" -eq 0 && "$http_status" == "200" ]]; then
		echo "Production API health check passed (HTTP 200)"
		ready=true
		break
	fi
	echo "Health attempt $attempt/6 failed (curl=$curl_status, HTTP=${http_status:-unknown}): ${response_body:0:300}"
	if [[ "$attempt" -lt 6 ]]; then
		sleep 10
	fi
done
if [[ "$ready" != true ]]; then
	echo "::error::Production API did not become healthy at ${BASE_URL%/}/health"
	kubectl get pods -n fitness-platform-production -o wide || true
	kubectl get ingress,svc -n fitness-platform-production -o wide || true
	kubectl get endpointslice -n fitness-platform-production -o wide || true
	kubectl get events -n fitness-platform-production --sort-by=.lastTimestamp | tail -50 || true
	exit 1
fi
