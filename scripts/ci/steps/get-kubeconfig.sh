#!/bin/bash
set -euo pipefail

if [[ -z "${VPS_HOST:-}" || -z "${VPS_PORT:-}" || -z "${VPS_USER:-}" || -z "${SSH_PRIVATE_KEY:-}" ]]; then
  echo "::error::VPS_HOST, VPS_PORT, VPS_USER and SSH_PRIVATE_KEY must be set" >&2
  exit 1
fi

KUBECONFIG_PATH="${KUBECONFIG_PATH:-/tmp/kubeconfig}"

bash scripts/ci/lib/ci-helpers.sh ssh_retry ssh "${VPS_USER}@${VPS_HOST}" \
  "sudo cat /etc/rancher/k3s/k3s.yaml" > "$KUBECONFIG_PATH"

echo "KUBECONFIG=$KUBECONFIG_PATH" >>"$GITHUB_ENV"
echo "✅ kubeconfig fetched to $KUBECONFIG_PATH"
