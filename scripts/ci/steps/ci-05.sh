#!/bin/bash
set -e
IMAGES=(
  "docker.io/library/rabbitmq:4.3-management-alpine"
  "docker.io/valkey/valkey:9-alpine"
  "docker.io/library/postgres:18-alpine"
  "registry.k8s.io/ingress-nginx/controller:v1.11.3"
  "docker.io/pgsty/silo:RELEASE.2026-11-12T00-00-00Z"
  "docker.io/grafana/grafana:11.2.0"
)
present=$(./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "sudo k3s ctr -n k8s.io images ls -q" || true)
for img in "${IMAGES[[@]]}"; do
  if grep -qxF "$img" <<<"$present"; then
    echo "-> $img already present on VPS, skipping"
    continue
  fi
  echo "-> Pulling $img on runner..."
  docker pull "$img" || { echo "Failed to pull $img, skipping"; continue; }
  safe_name=$(echo "$img" | tr '/:' '_')
  docker save "$img" -o "/tmp/${safe_name}.tar" || { echo "Failed to save $img, skipping"; continue; }
  echo "-> Uploading $img to VPS..."
  ./scripts/ssh-retry.sh scp "/tmp/${safe_name}.tar" "${VPS_USER}@${VPS_HOST}:/tmp/${safe_name}.tar" || { echo "Failed to upload $img, skipping"; continue; }
  echo "-> Importing $img into k3s containerd..."
  ./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "sudo k3s ctr -n k8s.io images import /tmp/${safe_name}.tar && sudo rm -f /tmp/${safe_name}.tar" || { echo "Failed to import $img, skipping"; continue; }
  echo "Imported $img"
done
