#!/bin/bash
set -euo pipefail
./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" 'bash -s' <<'EOF'
set -euo pipefail
mkdir -p ~/security-results
chmod +x /tmp/kube-bench
CFG_DIR=/tmp/kube-bench-cfg/cfg
[[ -d "$CFG_DIR" ]] || CFG_DIR=/tmp/kube-bench-cfg
echo "Running $(/tmp/kube-bench --version 2>&1 | head -1) with cfg from $CFG_DIR"
sudo /tmp/kube-bench run --config-dir "$CFG_DIR" --targets node \
  --kubeconfig /etc/rancher/k3s/k3s.yaml --json \
  > ~/security-results/kube-bench-results.json
EOF

mkdir -p security-results
./scripts/ssh-retry.sh scp "${VPS_USER}@${VPS_HOST}:~/security-results/kube-bench-results.json" security-results/
