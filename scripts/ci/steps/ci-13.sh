#!/bin/bash
set -euo pipefail

# Download kube-bench directly on the VPS (fast VPS internet) instead of
# transferring ~57MB runner->VPS over Tailscale. Keeps the /tmp layout that
# ci-14.sh expects: binary at /tmp/kube-bench, config at /tmp/kube-bench-cfg/cfg.
VERSION="${KUBE_BENCH_VERSION:-v0.13.0}"
BARE="${VERSION#v}"
ASSET="kube-bench_${BARE}_linux_amd64.tar.gz"
CHECKSUMS="kube-bench_${BARE}_checksums.txt"
BASE_URL="https://github.com/aquasecurity/kube-bench/releases/download/${VERSION}"

# shellcheck disable=SC2153
REMOTE="${VPS_USER}@${VPS_HOST}"

./scripts/ssh-retry.sh ssh "$REMOTE" "VERSION='${VERSION}' ASSET='${ASSET}' CHECKSUMS='${CHECKSUMS}' BASE_URL='${BASE_URL}' bash -s" <<'EOF'
set -euo pipefail
VERSION="${VERSION:?VERSION is required}"
ASSET="${ASSET:?ASSET is required}"
CHECKSUMS="${CHECKSUMS:?CHECKSUMS is required}"
BASE_URL="${BASE_URL:?BASE_URL is required}"
MARKER="/tmp/kube-bench.version"

if [[ -x /tmp/kube-bench && -d /tmp/kube-bench-cfg/cfg ]] && [[ "$(cat "$MARKER" 2>/dev/null || true)" == "$VERSION" ]]; then
	echo "-> kube-bench ${VERSION} already present on VPS, skipping download."
	exit 0
fi

echo "-> Downloading kube-bench ${VERSION} directly on VPS..."
rm -rf /tmp/kube-bench /tmp/kube-bench-cfg /tmp/kube-bench-dl
mkdir -p /tmp/kube-bench-dl /tmp/kube-bench-cfg
curl -fL --proto '=https' --proto-redir '=https' --tlsv1.2 --retry 3 --retry-delay 2 \
	-o "/tmp/${ASSET}" "${BASE_URL}/${ASSET}"
curl -fL --proto '=https' --proto-redir '=https' --tlsv1.2 --retry 3 --retry-delay 2 \
	-o "/tmp/${CHECKSUMS}" "${BASE_URL}/${CHECKSUMS}"
(
	cd /tmp
	awk -v name="$ASSET" '$2 == name { print }' "$CHECKSUMS" | sha256sum -c --status -
)
echo "-> Verified SHA-256 checksum for ${ASSET}"
tar -xzf "/tmp/${ASSET}" -C /tmp/kube-bench-dl
install -m 0755 /tmp/kube-bench-dl/kube-bench /tmp/kube-bench
cp -a /tmp/kube-bench-dl/cfg /tmp/kube-bench-cfg/cfg
printf '%s\n' "$VERSION" > "$MARKER"
rm -rf "/tmp/${ASSET}" "/tmp/${CHECKSUMS}" /tmp/kube-bench-dl
echo "-> kube-bench ${VERSION} staged on VPS."
EOF
