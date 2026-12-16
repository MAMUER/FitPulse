#!/bin/bash
set -euo pipefail

IMAGES=(
	"docker.io/library/rabbitmq:4.3-management-alpine"
	"docker.io/valkey/valkey:9-alpine"
	"docker.io/library/postgres:19-alpine"
	"registry.k8s.io/ingress-nginx/controller:v1.11.3"
	"docker.io/pgsty/silo:RELEASE.2026-11-12T00-00-00Z"
	"docker.io/grafana/grafana:11.2.0"
)

SSH_TARGET="${VPS_USER}@${VPS_HOST}"
SSH_OPTS=(
	-p "${VPS_PORT:-22}"
	-o BatchMode=yes
	-o ConnectTimeout=30
	-o ServerAliveInterval=15
	-o ServerAliveCountMax=10
	-o TCPKeepAlive=yes
	-o IPQoS=throughput
	-o StrictHostKeyChecking=yes
)

import_via_stream() {
	local img="$1"
	local attempt=1 max_attempts=3
	while true; do
		echo "-> Streaming $img to VPS k3s (attempt ${attempt}/${max_attempts})..."
		if docker save "$img" | ssh "${SSH_OPTS[@]}" "$SSH_TARGET" "sudo k3s ctr -n k8s.io images import -"; then
			return 0
		fi
		if [[ $attempt -ge $max_attempts ]]; then
			return 1
		fi
		echo "Retrying stream import in 10s..." >&2
		sleep 10
		attempt=$((attempt + 1))
	done
}

present=$(./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "sudo k3s ctr -n k8s.io images ls -q" || true)
for img in "${IMAGES[@]}"; do
	if grep -qxF "$img" <<<"$present"; then
		echo "-> $img already present on VPS, skipping"
		continue
	fi
	echo "-> Pulling $img on runner..."
	if ! docker pull "$img"; then
		echo "Failed to pull $img, skipping"
		continue
	fi
	if import_via_stream "$img"; then
		echo "Imported $img"
	else
		echo "⚠️ Warning: Failed to stream/import $img, skipping"
	fi
done
