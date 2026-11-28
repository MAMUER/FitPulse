#!/bin/bash
set -euo pipefail
./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" 'bash -s' << 'EOF'
set -euo pipefail
mkdir -p ~/security-results
if ! command -v kube-hunter >/dev/null 2>&1 && ! python3 -m kube_hunter --help >/dev/null 2>&1; then
  sudo apt-get update -qq && sudo apt-get install -y -qq python3-pip
  python3 -m pip install --break-system-packages --only-binary :all: kube-hunter==0.6.8
fi
if python3 -m kube_hunter --help >/dev/null 2>&1; then
  python3 -m kube_hunter --remote 127.0.0.1 --report json > ~/security-results/kube-hunter-results.json || true
else
  kube-hunter --remote 127.0.0.1 --report json > ~/security-results/kube-hunter-results.json || true
fi
EOF
mkdir -p security-results
./scripts/ssh-retry.sh scp "${VPS_USER}@${VPS_HOST}:~/security-results/kube-hunter-results.json" security-results/ 2>/dev/null || true
