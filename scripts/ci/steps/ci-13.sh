#!/bin/bash
set -euo pipefail
./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" 'rm -rf /tmp/kube-bench /tmp/kube-bench-cfg'
./scripts/ssh-retry.sh scp /usr/local/bin/kube-bench "${VPS_USER}@${VPS_HOST}:/tmp/kube-bench"
tar -C /usr/local/kube-bench -czf - cfg \
  | ./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" \
    'rm -rf /tmp/kube-bench-cfg && mkdir -p /tmp/kube-bench-cfg && tar -C /tmp/kube-bench-cfg -xzf -'
