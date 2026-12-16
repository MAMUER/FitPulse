#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/../../.."
source scripts/ci/lib/images.sh

ssh_target="${VPS_USER}@${VPS_HOST}"
ssh_opts=(-p "${VPS_PORT:-22}" -o BatchMode=yes -o ConnectTimeout=30
	-o ServerAliveInterval=15 -o ServerAliveCountMax=8)

echo "Checking images already present in containerd..."
present="$(ssh "${ssh_opts[@]}" "$ssh_target" 'sudo k3s ctr -n k8s.io images ls -q' || true)"

pull_one() {
	local img="$1" budget="${2:-600}"
	if grep -qxF "$img" <<<"$present"; then
		echo "$img already present, skipping"
		return 0
	fi
	echo "$img pulling directly on VPS (budget ${budget}s)..."
	if printf 'sudo timeout %d k3s ctr -n k8s.io images pull --platform linux/amd64 %q >/dev/null 2>&1\n' \
		"$((budget - 30))" "$img" |
		ssh "${ssh_opts[@]}" "$ssh_target" 'bash -s'; then
		echo "$img"
		present+=$'\n'"$img"
	else
		echo "$img did not complete within ${budget}s kubelet will pull on pod start"
	fi
}

for img in "${INFRA_IMAGES[@]}"; do
	pull_one "$img" 600
done

echo "Infrastructure image pre-pull completed"
