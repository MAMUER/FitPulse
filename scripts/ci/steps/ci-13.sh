#!/bin/bash
set -euo pipefail

KUBE_BENCH_SRC=/usr/local/bin/kube-bench
if [[ -L "$KUBE_BENCH_SRC" ]]; then
	KUBE_BENCH_SRC="$(readlink -f "$KUBE_BENCH_SRC")"
fi
# shellcheck disable=SC2153
REMOTE="${VPS_USER}@${VPS_HOST}"
REMOTE_BIN=/tmp/kube-bench

./scripts/ssh-retry.sh ssh "$REMOTE" 'rm -rf /tmp/kube-bench /tmp/kube-bench-cfg'

upload_binary() {
	local -a rsync_ssh=(ssh -o BatchMode=yes -o ConnectTimeout=30 -o ServerAliveInterval=15 -o ServerAliveCountMax=10 -o TCPKeepAlive=yes -o IPQoS=throughput)
	if [[ "${SSH_STRICT_HOST_KEY_CHECKING:-yes}" == "yes" || "${SSH_STRICT_HOST_KEY_CHECKING:-yes}" == "true" ]]; then
		rsync_ssh+=(-o StrictHostKeyChecking=yes)
	else
		rsync_ssh+=(-o StrictHostKeyChecking=no -o UserKnownHostsFile=/dev/null)
	fi
	if [[ -n "${BASTION_HOST:-}" && -n "${BASTION_USER:-}" ]]; then
		rsync_ssh+=(-o "ProxyJump=${BASTION_USER}@${BASTION_HOST}")
	elif [[ -n "${SSH_JUMP_HOST:-}" ]]; then
		rsync_ssh+=(-o "ProxyJump=${SSH_JUMP_HOST}")
	fi
	if [[ -n "${VPS_PORT:-}" ]]; then
		rsync_ssh+=(-p "${VPS_PORT}")
	fi
	if [[ -n "${SSH_OPTS:-}" ]]; then
		local -a extra_ssh_opts
		read -r -a extra_ssh_opts <<<"$SSH_OPTS"
		rsync_ssh+=("${extra_ssh_opts[@]}")
	fi

	if command -v rsync >/dev/null 2>&1; then
		./scripts/ssh-retry.sh ssh "$REMOTE" \
			"command -v rsync >/dev/null 2>&1 || (sudo apt-get update -y && sudo apt-get install -y rsync)" >/dev/null 2>&1 || true

		local attempt=1 max_attempts="${SSH_RETRY_SCP_MAX_ATTEMPTS:-3}"
		while true; do
			echo "-> rsync attempt ${attempt}/${max_attempts}"
			if rsync -aL --partial --inplace --info=progress2 --timeout=120 \
				-e "${rsync_ssh[*]}" "$KUBE_BENCH_SRC" "${REMOTE}:${REMOTE_BIN}"; then
				return 0
			fi
			if [[ $attempt -ge $max_attempts ]]; then
				echo "rsync upload failed after ${max_attempts} attempts, falling back to scp" >&2
				break
			fi
			echo "Retrying rsync in 15s..." >&2
			sleep 15
			attempt=$((attempt + 1))
		done
	fi

	echo "-> scp fallback" >&2
	SSH_RETRY_SCP_TIMEOUT="${SSH_RETRY_SCP_TIMEOUT:-1800}" \
		SSH_RETRY_SCP_MAX_ATTEMPTS="${SSH_RETRY_SCP_MAX_ATTEMPTS:-3}" \
		SSH_OPTS="${SSH_OPTS:-} -o IPQoS=throughput -o TCPKeepAlive=yes -o ServerAliveInterval=15 -o ServerAliveCountMax=10" \
		./scripts/ssh-retry.sh scp "$KUBE_BENCH_SRC" "${REMOTE}:${REMOTE_BIN}"
}

upload_binary

tar -C /usr/local/kube-bench -czf - cfg |
	./scripts/ssh-retry.sh ssh "$REMOTE" \
		'rm -rf /tmp/kube-bench-cfg && mkdir -p /tmp/kube-bench-cfg && tar -C /tmp/kube-bench-cfg -xzf -'
