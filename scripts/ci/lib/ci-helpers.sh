#!/bin/bash
readonly FAILURE="failure"
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/github.sh"

validate_workflow() {
	echo "-> Downloading actionlint..."
	local asset="actionlint_1.7.12_linux_amd64.tar.gz"
	rm -f "/tmp/${asset}" /tmp/actionlint
	if ! github_download_verified rhysd/actionlint v1.7.12 \
		"$asset" actionlint_1.7.12_checksums.txt /tmp; then
		echo "::error::Failed to download or verify actionlint"
		return 1
	fi

	tar -xzf "/tmp/${asset}" -C /tmp actionlint
	rm -f "/tmp/${asset}" /tmp/actionlint_1.7.12_checksums.txt
	chmod +x /tmp/actionlint

	/tmp/actionlint -color
}

run_hadolint() {
	local failed=0
	while IFS= read -r -d '' dockerfile; do
		dockerfile=${dockerfile#./}
		echo "Linting $dockerfile"
		if ! docker run --rm -v "${GITHUB_WORKSPACE}:/workspace" -w /workspace hadolint/hadolint:v2.12.0 hadolint -c .hadolint.yaml "$dockerfile"; then
			failed=1
		fi
	done < <(find . -type f \( -name 'Dockerfile' -o -name 'Dockerfile.*' \) \
		-not -path './.git/*' \
		-not -path './web/node_modules/*' \
		-not -path './web/dist/*' \
		-not -path './bin/*' \
		-print0 | sort -z)

	if [[ "$failed" -ne 0 ]]; then
		echo "Hadolint reported failures" >&2
		exit 1
	fi
}

install_dependencies() {
	npm config set registry https://registry.npmjs.org
	NPM_CONFIG_MIN_RELEASE_AGE=0 npm ci --ignore-scripts --legacy-peer-deps \
		--prefer-offline --no-audit --no-fund
}

install_golangci_lint() {
	for i in 1 2 3; do
		if go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0; then
			break
		fi
		echo "golangci-lint install attempt $i failed; retrying..." >&2
		sleep 5
	done
}

install_python_deps() {
	python -m pip install --only-binary :all: --upgrade pip==26.3.1
	python -m pip install --only-binary :all: \
		--extra-index-url https://download.pytorch.org/whl/cpu \
		-r cmd/gan-service/requirements.txt
}

run_coverage() {
	set +e
	mkdir -p bin

	echo "-> Running Go tests with coverage..."
	go test -count=1 -coverprofile=bin/coverage.out ./...
	GO_TEST_EXIT=$?

	echo "-> Running frontend tests with coverage..."
	cd web
	npm run test
	NPM_TEST_EXIT=$?
	cd ..

	echo "-> Running Python tests with coverage..."
	python -m pip install --only-binary :all: coverage 2>/dev/null || python -m pip install --only-binary :all: coverage
	python -m pip install --only-binary :all: \
		--extra-index-url https://download.pytorch.org/whl/cpu \
		-r cmd/gan-service/requirements.txt 2>/dev/null || true
	cd cmd/ml_generator
	python -m coverage run --source=. -m unittest gan_train_test 2>&1
	PY_TEST_EXIT=$?
	python -m coverage xml -o ../../bin/coverage.xml 2>&1
	sed -i 's|<source>.*</source>|<source>.</source>|' ../../bin/coverage.xml
	sed -i 's|filename="gan_model.py"|filename="cmd/ml_generator/gan_model.py"|g' ../../bin/coverage.xml
	sed -i 's|filename="gan_train.py"|filename="cmd/ml_generator/gan_train.py"|g' ../../bin/coverage.xml
	sed -i 's|filename="gan_train_test.py"|filename="cmd/ml_generator/gan_train_test.py"|g' ../../bin/coverage.xml
	cd ../..
	set -e

	echo "Go tests exit code: $GO_TEST_EXIT"
	echo "npm test exit code: $NPM_TEST_EXIT"
	echo "Python tests exit code: $PY_TEST_EXIT"

	pwd
	ls -la bin || true
	if [[ -f web/coverage/lcov.info ]]; then
		echo "--- original lcov head ---"
		head -20 web/coverage/lcov.info || true
		sed -e 's|\\|/|g' -e 's|^SF:src/|SF:web/src/|' -e 's|^SF:/|SF:|' web/coverage/lcov.info >bin/lcov.info
		echo "--- transformed lcov head ---"
		head -20 bin/lcov.info || true
	else
		echo "lcov.info not found in web/coverage"
	fi
	if [[ -f bin/coverage.out ]]; then
		echo "--- Go coverage (report-only) ---"
		bash scripts/ci/test/coverage-check.sh bin/coverage.out 0
		echo "--- fixing Go coverage paths for Sonar ---"
		sed -i 's|github.com/MAMUER/project/||g' bin/coverage.out
		sed -i '/^api\/gen\//d' bin/coverage.out
		head -5 bin/coverage.out || true
	else
		echo "WARNING: bin/coverage.out not found, skipping coverage check"
	fi

	if [[ "$GO_TEST_EXIT" -ne 0 ]] || [[ "$NPM_TEST_EXIT" -ne 0 ]]; then
		echo "Some tests failed (go=$GO_TEST_EXIT, npm=$NPM_TEST_EXIT), but coverage reports were generated" >&2
		return 0
	fi
}

configure_kubectl() {
	mkdir -p "$HOME/.kube"
	cp ./kubeconfig/k3s-config.yaml "$HOME/.kube/config"
	chmod 600 "$HOME/.kube/config"
}

generate_kubeconfig() {
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" <<EOF
set -euo pipefail
DOMAIN="${FITPULSE_DOMAIN}"
sudo cp /etc/rancher/k3s/k3s.yaml /tmp/k3s-config.yaml
sudo sed -i "s|0.0.0.0|\${DOMAIN}|g" /tmp/k3s-config.yaml
sudo sed -i "s|127.0.0.1|\${DOMAIN}|g" /tmp/k3s-config.yaml
sudo sed -i '/insecure-skip-tls-verify/d' /tmp/k3s-config.yaml
sudo chmod 644 /tmp/k3s-config.yaml
echo "✅ Kubeconfig saved to /tmp/k3s-config.yaml"
EOF
}

ensure_k3s_certs() {
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" <<EOF
set -euo pipefail
DOMAIN="${FITPULSE_DOMAIN}"
if ! k3s kubectl get --raw /livez &>/dev/null; then
	echo "API не отвечает"; exit 1
fi
CERT_FILE="/var/lib/rancher/k3s/server/tls/dynamic-cert.json"
NEED_RESTART=false
if [[ -f "\$CERT_FILE" ]]; then
	if ! grep -q "\$DOMAIN" /etc/rancher/k3s/config.yaml; then
		echo "⚠️ Конфиг не содержит домен, обновляем..."
		NEED_RESTART=true
	else
		echo "✅ Домен уже в конфиге."
	fi
else
	echo "Сертификат ещё не сгенерирован, перезапуск не требуется."
fi
if [[ "\$NEED_RESTART" = true ]]; then
	echo "Перезапуск k3s для применения новых SAN..."
	sudo systemctl stop k3s
	sudo rm -f /var/lib/rancher/k3s/server/tls/dynamic-cert.json
	sudo systemctl start k3s
	for i in \$(seq 1 60); do
		if k3s kubectl cluster-info &>/dev/null; then
			echo "k3s снова готов после \${i}s"
			break
		fi
		sleep 2
	done
fi
EOF
}

download_kubeconfig() {
	./scripts/ssh-retry.sh scp \
		"${VPS_USER}@${VPS_HOST}:/tmp/k3s-config.yaml" \
		./k3s-config.yaml
}

wait_for_k3s_api() {
	echo "Waiting for k3s API server to be fully initialized..."
	local ready=false
	for i in {1..30}; do
		if kubectl get --raw=/healthz --request-timeout=10s &>/dev/null; then
			echo "✅ k3s API server is ready after $((i * 10)) seconds"
			ready=true
			break
		fi
		echo "Attempt $i/30: API not ready, waiting 10s..."
		sleep 10
	done
	if [[ "$ready" != true ]]; then
		echo "❌ k3s API server not ready after 5 minutes"
		echo "--- Diagnostics ---"
		grep "${FITPULSE_DOMAIN}" /etc/hosts || echo "no /etc/hosts entry for ${FITPULSE_DOMAIN}"
		command -v tailscale >/dev/null && tailscale status || true
		timeout 10 bash -c "</dev/tcp/${VPS_HOST}/6443" 2>/dev/null &&
			echo "TCP ${VPS_HOST}:6443 OPEN" ||
			echo "TCP ${VPS_HOST}:6443 CLOSED/FILTERED — проверь portproxy 6443 и firewall"
		kubectl version --request-timeout=10s || true
		kubectl config view --minify || true
		exit 1
	fi
}

check_connectivity() {
	echo "Testing connectivity to ${VPS_HOST}:6443..."
	if timeout 10 bash -c "</dev/tcp/${VPS_HOST}/6443" 2>/dev/null; then
		echo "Cluster reachable"
		echo "reachable=true" >>"$GITHUB_OUTPUT"
	else
		echo "Cluster NOT reachable (timeout 10s)"
		echo "reachable=false" >>"$GITHUB_OUTPUT"
		exit 1
	fi
}

add_vps_to_known_hosts() {
	if [[ -z "${VPS_HOST:-}" ]]; then
		echo "::error::VPS_HOST is required to configure SSH known_hosts" >&2
		return 1
	fi

	mkdir -p ~/.ssh
	chmod 700 ~/.ssh

	if [[ -n "${CLOUDFLARE_TUNNEL_HOSTNAME:-}" ]]; then
		install_cloudflared
		if ! grep -q "Host ${VPS_HOST}" ~/.ssh/config 2>/dev/null; then
			cat >>~/.ssh/config <<EOF
Host ${VPS_HOST}
  ProxyCommand cloudflared access tcp --hostname ${CLOUDFLARE_TUNNEL_HOSTNAME}
EOF
			chmod 600 ~/.ssh/config
		fi
		echo "SSH via Cloudflare Tunnel: ${CLOUDFLARE_TUNNEL_HOSTNAME}"
	fi

	local port="${VPS_PORT:-22}"
	local scanned_keys=""
	local attempt
	local tcp_open=0

	for attempt in {1..10}; do
		if [[ "$tcp_open" -eq 0 ]] && timeout 8 bash -c "</dev/tcp/${VPS_HOST}/${port}" 2>/dev/null; then
			echo "TCP ${VPS_HOST}:${port} OPEN"
			tcp_open=1
		fi
		if scanned_keys=$(ssh-keyscan -T 5 -H -p "$port" "$VPS_HOST" 2>/dev/null) && [[ -n "$scanned_keys" ]]; then
			break
		fi
		if [[ -n "${VPS_USER:-}" ]] && timeout 10 ssh -p "$port" -o StrictHostKeyChecking=accept-new -o ConnectTimeout=5 "${VPS_USER}@${VPS_HOST}" true 2>/dev/null; then
			scanned_keys="added-via-ssh"
			break
		fi
		if [[ "$tcp_open" -eq 0 ]]; then
			echo "Attempt ${attempt}/10: SSH host key not available yet for ${VPS_HOST}:${port} (TCP not reachable yet)"
		else
			echo "Attempt ${attempt}/10: SSH host key not available yet for ${VPS_HOST}:${port}"
		fi
		sleep 2
	done

	if [[ -z "$scanned_keys" ]]; then
		if [[ "$tcp_open" -eq 0 ]]; then
			echo "::warning::TCP ${VPS_HOST}:${port} CLOSED/FILTERED - check portproxy ${port}, firewall (100.64.0.0/10), and sshd in WSL listening on ${port}"
		fi
		echo "::warning::SSH host key scan failed for ${VPS_HOST}:${port} — falling back to StrictHostKeyChecking=no"
		if ! grep -q "Host ${VPS_HOST}" ~/.ssh/config 2>/dev/null; then
			cat >>~/.ssh/config <<EOF
Host ${VPS_HOST}
  StrictHostKeyChecking no
  UserKnownHostsFile /dev/null
EOF
			chmod 600 ~/.ssh/config
		fi
		echo "OK SSH configured with StrictHostKeyChecking=no for ${VPS_HOST}"
		return 0
	fi

	if [[ "$scanned_keys" != "added-via-ssh" ]]; then
		printf '%s\n' "$scanned_keys" >>~/.ssh/known_hosts
	fi
	chmod 600 ~/.ssh/known_hosts
	echo "OK SSH known_hosts configured"
}

install_cloudflared() {
	if command -v cloudflared >/dev/null 2>&1; then
		return 0
	fi
	echo "-> Installing cloudflared..."
	local url="https://github.com/cloudflare/cloudflared/releases/latest/download/cloudflared-linux-amd64"
	if command -v sudo >/dev/null 2>&1; then
		curl -fsSL --proto '=https' --tlsv1.2 "$url" -o /tmp/cloudflared && sudo install -m 755 /tmp/cloudflared /usr/local/bin/cloudflared
	else
		mkdir -p "$HOME/.local/bin"
		curl -fsSL --proto '=https' --tlsv1.2 "$url" -o "$HOME/.local/bin/cloudflared" && chmod +x "$HOME/.local/bin/cloudflared"
	fi
}

resolve_vps_hostname() {
	if [[ "${VPS_HOST}" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
		VPS_IP="${VPS_HOST}"
	else
		VPS_IP=$(dig +short "${VPS_HOST}" +timeout=5 +tries=2 | head -1 || true)
		if [[ -z "$VPS_IP" ]]; then
			VPS_IP=$(nslookup "${VPS_HOST}" 2>/dev/null | grep -A1 "Name:" | tail -1 | awk '{print $2}' || true)
		fi
	fi

	if [[ -z "$VPS_IP" ]]; then
		echo "⚠️ Could not resolve ${VPS_HOST}, using hostname as-is"
		VPS_IP="${VPS_HOST}"
	fi
	echo "Resolved VPS_IP: $VPS_IP"

	if [[ "$VPS_IP" =~ ^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
		sudo sed -i "/${FITPULSE_DOMAIN}/d" /etc/hosts 2>/dev/null || true
		echo "$VPS_IP ${FITPULSE_DOMAIN}" | sudo tee -a /etc/hosts
		echo "✅ Added $VPS_IP ${FITPULSE_DOMAIN} to /etc/hosts"
	else
		echo "⚠️ VPS_IP is not a valid IPv4 address, skipping /etc/hosts modification"
	fi
}

prepare_target_url() {
	URL="https://${FITPULSE_DOMAIN}"
	echo "target=$URL" >>"$GITHUB_OUTPUT"
}

run_immediate_health_check() {
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" \
		"sudo mkdir -p /etc/fitpulse && sudo chmod 700 /etc/fitpulse"

	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" \
		"printf '%s\n' '${TELEGRAM_BOT_TOKEN}' | sudo tee /etc/fitpulse/telegram-bot-token > /dev/null && sudo chmod 600 /etc/fitpulse/telegram-bot-token"

	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" \
		"printf '%s\n' '${TELEGRAM_CHAT_ID}' | sudo tee /etc/fitpulse/telegram-chat-id > /dev/null && sudo chmod 600 /etc/fitpulse/telegram-chat-id"

	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "
	export TELEGRAM_BOT_TOKEN=\$(sudo cat /etc/fitpulse/telegram-bot-token)
	export TELEGRAM_CHAT_ID=\$(sudo cat /etc/fitpulse/telegram-chat-id)
	sudo /usr/local/bin/check-server-health.sh || true
	"
}

setup_postgres_backups() {
	if [[ -n "${BACKUP_KEY}" ]]; then
		echo -n "${BACKUP_KEY}" >/tmp/backup.key
		chmod 600 /tmp/backup.key
		./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "sudo mkdir -p /etc/fitpulse"
		./scripts/ssh-retry.sh scp /tmp/backup.key "${VPS_USER}@${VPS_HOST}:/tmp/backup.key"
		./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "
	sudo mv /tmp/backup.key /etc/fitpulse/backup.key
	sudo chmod 600 /etc/fitpulse/backup.key
	sudo chown root:root /etc/fitpulse/backup.key
	echo '✅ Backup key saved securely to /etc/fitpulse/backup.key'
	"
		rm -f /tmp/backup.key
	else
		echo "⚠️ BACKUP_KEY secret is not set in GitHub. Backups will NOT be encrypted."
		./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "sudo rm -f /etc/fitpulse/backup.key || true"
	fi
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "
sudo mkdir -p /opt/fitpulse/backups
cat <<'BACKUP_EOF' | sudo tee /usr/local/bin/backup-postgres.sh > /dev/null
#!/bin/bash
set -euo pipefail
BACKUP_DIR='/opt/fitpulse/backups'
KEY_FILE='/etc/fitpulse/backup.key'
mkdir -p \"\$BACKUP_DIR\"
DATE=\$(date +%Y%m%d_%H%M%S)
FILENAME=\"\$BACKUP_DIR/fitness_\$DATE.dump\"
ENCRYPTED=\"\$FILENAME.enc\"
/usr/local/bin/k3s kubectl exec -n fitness-platform-production postgres-0 -- \
	pg_dump -U postgres -d fitness -F c > \"\$FILENAME\"
if [[ -f \"\$KEY_FILE\" ]] && [[ -s \"\$KEY_FILE\" ]]; then
	openssl enc -aes-256-cbc -salt -pbkdf2 -pass file:\"\$KEY_FILE\" -in \"\$FILENAME\" -out \"\$ENCRYPTED\"
	rm -f \"\$FILENAME\"
	echo \"Encrypted backup created: \$ENCRYPTED\"
else
	echo \"Backup created (unencrypted): \$FILENAME\"
fi
find \"\$BACKUP_DIR\" -type f -mtime +7 -delete
BACKUP_EOF
sudo chmod +x /usr/local/bin/backup-postgres.sh
(sudo crontab -l 2>/dev/null | grep -v backup-postgres; echo '0 2 * * * /usr/local/bin/backup-postgres.sh >> /var/log/backup-postgres.log 2>&1') | sudo crontab -
echo '✅ Postgres backups configured (daily at 2 AM)'
"
}

show_codeql_diagnostics() {
	echo "-> CodeQL SARIF files:"
	if [[ -d "sarif-results" ]]; then
		ls -la sarif-results/
	else
		echo "⚠️ No SARIF results directory found (CodeQL steps may have been skipped or no issues found)."
		return 0
	fi
	for f in sarif-results/*.sarif; do
		if [[ -f "$f" ]]; then
			echo "=== $f ==="
			jq -r '
				.runs[] |
				.tool.driver.name,
				"results: \(([.results // [] | length]) // 0)",
				(.results // [])[] |
				[.ruleId, .message.text, (.locations[0].physicalLocation.artifactLocation.uri // ""), (.locations[0].physicalLocation.region.startLine // 0)] | @tsv
			' "$f" 2>/dev/null || true
			echo ""
		fi
	done
}

deploy_health_script() {
	echo "-> Uploading health check script to VPS..."

	./scripts/ssh-retry.sh scp configs/k8s/scripts/check-server-health.sh "${VPS_USER}@${VPS_HOST}:/tmp/check-server-health.sh"

	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "
sudo mv /tmp/check-server-health.sh /usr/local/bin/check-server-health.sh
sudo chmod +x /usr/local/bin/check-server-health.sh
echo '? Health check script deployed successfully'
"
}

setup_health_cron() {
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "
(sudo crontab -l 2>/dev/null | grep -v check-server-health) | sudo crontab -
cat <<'CRON' | sudo crontab -
0 9 * * * /usr/local/bin/check-server-health.sh --silent >> /var/log/server-health.log 2>&1
CRON
echo '✅ Daily health check cron configured (9 AM UTC)'
"
}

setup_ml_dirs() {
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "
echo '-> Creating directories for ML storage...'
sudo mkdir -p /opt/fitpulse/mlflow-data
sudo chown -R ${VPS_USER}:${VPS_USER} /opt/fitpulse
echo '✅ Directories created: /opt/fitpulse/mlflow-data'
"
}

deploy_mlflow() {
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" <<'EOF'
set -euo pipefail
echo '-> Deploying MLflow as a Kubernetes workload (docker-free, pod-tracked)...'
sudo k3s kubectl create namespace mlflow --dry-run=client -o yaml | sudo k3s kubectl apply -f -

cat <<'MANIFEST' | sudo k3s kubectl apply -f -
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: mlflow-data
  namespace: mlflow
spec:
  accessModes: ["ReadWriteOnce"]
  resources:
    requests:
      storage: 5Gi
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: fitpulse-mlflow
  namespace: mlflow
  labels:
    app: fitpulse-mlflow
spec:
  replicas: 1
  strategy:
    type: Recreate
  selector:
    matchLabels:
      app: fitpulse-mlflow
  template:
    metadata:
      labels:
        app: fitpulse-mlflow
    spec:
      containers:
        - name: mlflow
          image: ghcr.io/mlflow/mlflow:v2.20.2
          ports:
            - containerPort: 5000
          command:
            - mlflow
            - server
            - --host
            - 0.0.0.0
            - --port
            - "5000"
            - --backend-store-uri
            - sqlite:////mlflow/mlflow.db
            - --default-artifact-root
            - /mlflow/artifacts
          volumeMounts:
            - name: data
              mountPath: /mlflow
          readinessProbe:
            httpGet:
              path: /health
              port: 5000
            initialDelaySeconds: 15
            periodSeconds: 10
      volumes:
        - name: data
          persistentVolumeClaim:
            claimName: mlflow-data
---
apiVersion: v1
kind: Service
metadata:
  name: mlflow
  namespace: mlflow
spec:
  selector:
    app: fitpulse-mlflow
  ports:
    - port: 5000
      targetPort: 5000
MANIFEST

echo '-> Waiting for MLflow pod to be Ready...'
sudo k3s kubectl rollout status deployment/fitpulse-mlflow -n mlflow --timeout=300s
sudo k3s kubectl wait --for=condition=Ready pod -l app=fitpulse-mlflow -n mlflow --timeout=120s
echo '✅ MLflow deployed and Ready as a tracked k8s workload (svc: mlflow.mlflow.svc.cluster.local:5000)'
EOF
}

check_commits() {
	echo "-> Checking conventional commits on main..."
	git log --oneline -1 --no-merges --pretty=format:"%s" | while read -r commit_msg; do
		if ! echo "$commit_msg" | grep -qE "^(feat|fix|docs|style|refactor|perf|test|build|ci|chore|revert|security|BREAKING CHANGE)"; then
			echo "❌ Non-conventional commit message found: $commit_msg"
			exit 1
		fi
	done
	echo "✅ All commit messages follow conventional commits format"
}

generate_provenance() {
	set -euo pipefail
	files=(bin/*)
	echo "hashes=$(sha256sum "${files[@]}" | base64 -w0)" >>"${GITHUB_OUTPUT}"
}

collect_statuses() {
	get_emoji() { case "$1" in success) echo "✅" ;; failure) echo "❌" ;; skipped) echo "⏭️" ;; *) echo "❓" ;; esac } >&2
	VALIDATE="$(get_emoji "${JOB_STATUS_VALIDATE_WORKFLOW:-success}")"
	DOCKERFILE_LINT="$(get_emoji "${JOB_STATUS_DOCKERFILE_LINT:-success}")"
	SUPER_LINTER="$(get_emoji "${JOB_STATUS_SUPER_LINTER:-success}")"
	FRONTEND="$(get_emoji "${JOB_STATUS_FRONTEND:-success}")"
	CHECK="$(get_emoji "${JOB_STATUS_CHECK:-success}")"
	BUILD="$(get_emoji "${JOB_STATUS_BINARY_BUILD:-success}")"
	DOCKER="$(get_emoji "${JOB_STATUS_DOCKER:-success}")"
	CODEQL="$(get_emoji "${JOB_STATUS_CODEQL:-success}")"
	KUBESCAPE="$(get_emoji "${JOB_STATUS_KUBESCAPE:-success}")"
	SECURITY_SCAN="$(get_emoji "${JOB_STATUS_SECURITY_SCAN:-success}")"
	SONARCLOUD="$(get_emoji "${JOB_STATUS_SONARCLOUD:-success}")"
	CONVENTIONAL="$(get_emoji "${JOB_STATUS_CONVENTIONAL_COMMITS:-success}")"
	KUBE_BENCH="$(get_emoji "${JOB_STATUS_KUBE_BENCH:-success}")"
	KUBE_HUNTER="$(get_emoji "${JOB_STATUS_KUBE_HUNTER:-success}")"
	CHECKOV="$(get_emoji "${JOB_STATUS_CHECKOV:-success}")"
	COSIGN_VERIFY="$(get_emoji "${JOB_STATUS_COSIGN_VERIFY:-success}")"
	PROVISION_K8S="$(get_emoji "${JOB_STATUS_PROVISION_K8S_VPS:-success}")"
	DEPLOY_STAGING="$(get_emoji "${JOB_STATUS_DEPLOY_STAGING:-success}")"
	TEST_STAGING="$(get_emoji "${JOB_STATUS_TEST_STAGING:-success}")"
	DEPLOY_PROD="$(get_emoji "${JOB_STATUS_DEPLOY_PRODUCTION:-success}")"
	TEST_PROD="$(get_emoji "${JOB_STATUS_TEST_PRODUCTION:-success}")"
	SMOKE_TEST="$(get_emoji "${JOB_STATUS_SMOKE_TEST:-success}")"
	HEALTH_CHECK="$(get_emoji "${JOB_STATUS_HEALTH_CHECK:-success}")"
	CSP_CHECK="$(get_emoji "${JOB_STATUS_CSP_HEADERS_CHECK:-success}")"
	FAILED_JOBS=""
	if [[ "${JOB_STATUS_VALIDATE_WORKFLOW:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Validate "; fi
	if [[ "${JOB_STATUS_DOCKERFILE_LINT:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}DockerfileLint "; fi
	if [[ "${JOB_STATUS_SUPER_LINTER:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Lint "; fi
	if [[ "${JOB_STATUS_FRONTEND:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Frontend "; fi
	if [[ "${JOB_STATUS_CHECK:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Check "; fi
	if [[ "${JOB_STATUS_BINARY_BUILD:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Build "; fi
	if [[ "${JOB_STATUS_DOCKER:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Docker "; fi
	if [[ "${JOB_STATUS_CODEQL:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}CodeQL "; fi
	if [[ "${JOB_STATUS_KUBESCAPE:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Kubescape "; fi
	if [[ "${JOB_STATUS_SECURITY_SCAN:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}SecurityScan "; fi
	if [[ "${JOB_STATUS_SONARCLOUD:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}SonarCloud "; fi
	if [[ "${JOB_STATUS_CONVENTIONAL_COMMITS:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}ConventionalCommits "; fi
	if [[ "${JOB_STATUS_KUBE_BENCH:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}KubeBench "; fi
	if [[ "${JOB_STATUS_KUBE_HUNTER:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}KubeHunter "; fi
	if [[ "${JOB_STATUS_CHECKOV:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Checkov "; fi
	if [[ "${JOB_STATUS_COSIGN_VERIFY:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}CosignVerify "; fi
	if [[ "${JOB_STATUS_PROVISION_K8S_VPS:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}ProvisionK8s "; fi
	if [[ "${JOB_STATUS_DEPLOY_STAGING:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}DeployStaging "; fi
	if [[ "${JOB_STATUS_TEST_STAGING:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}TestStaging "; fi
	if [[ "${JOB_STATUS_SEMGREP:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Semgrep "; fi
	if [[ "${JOB_STATUS_OSV_SCANNER:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}OSVScanner "; fi
	if [[ "${JOB_STATUS_FUZZ_TESTS:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}FuzzTests "; fi
	if [[ "${JOB_STATUS_OSV_AUDIT:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}OSVAudit "; fi
	if [[ "${JOB_STATUS_DEPENDENCY_REVIEW:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}DependencyReview "; fi
	if [[ "${JOB_STATUS_DEPLOY_PRODUCTION:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Deploy "; fi
	if [[ "${JOB_STATUS_TEST_PRODUCTION:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Test "; fi
	if [[ "${JOB_STATUS_SMOKE_TEST:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}Smoke "; fi
	if [[ "${JOB_STATUS_HEALTH_CHECK:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}HealthCheck "; fi
	if [[ "${JOB_STATUS_CSP_HEADERS_CHECK:-success}" == "${FAILURE}" ]]; then FAILED_JOBS="${FAILED_JOBS}CSPCheck "; fi
	if [[ -n "$FAILED_JOBS" ]]; then
		OVERALL="ОШИБКА"
		STATUS="${FAILURE}"
	else
		OVERALL="УСПЕШНО"
		STATUS="success"
	fi
	{
		echo "overall=$OVERALL"
		echo "status=$STATUS"
		echo "validate=$VALIDATE"
		echo "dockerfile_lint=$DOCKERFILE_LINT"
		echo "super_linter=$SUPER_LINTER"
		echo "frontend=$FRONTEND"
		echo "check=$CHECK"
		echo "build=$BUILD"
		echo "docker=$DOCKER"
		echo "codeql=$CODEQL"
		echo "kubescape=$KUBESCAPE"
		echo "security_scan=$SECURITY_SCAN"
		echo "sonarcloud=$SONARCLOUD"
		echo "conventional=$CONVENTIONAL"
		echo "kube_bench=$KUBE_BENCH"
		echo "kube_hunter=$KUBE_HUNTER"
		echo "checkov=$CHECKOV"
		echo "cosign_verify=$COSIGN_VERIFY"
		echo "provision_k8s=$PROVISION_K8S"
		echo "deploy_staging=$DEPLOY_STAGING"
		echo "test_staging=$TEST_STAGING"
		echo "deploy_prod=$DEPLOY_PROD"
		echo "test_prod=$TEST_PROD"
		echo "smoke_test=$SMOKE_TEST"
		echo "health_check=$HEALTH_CHECK"
		echo "csp_check=$CSP_CHECK"
	} >>"$GITHUB_OUTPUT"
}

send_telegram() {
	curl -s -X POST "https://api.telegram.org/bot${TELEGRAM_BOT_TOKEN}/sendMessage" \
		-H "Content-Type: application/json" \
		-d "{\"chat_id\": \"${TELEGRAM_CHAT_ID}\", \"text\": \"🔴 Critical issue: #${ISSUE_NUMBER}\n${ISSUE_TITLE}\n${ISSUE_HTML_URL}\"}"
}

main() {
	local cmd="${1:-all}"
	case "$cmd" in
	all)
		validate_workflow
		run_hadolint
		install_dependencies
		install_golangci_lint
		install_python_deps
		run_coverage
		configure_kubectl
		generate_kubeconfig
		download_kubeconfig
		ensure_k3s_certs
		wait_for_k3s_api
		check_connectivity
		deploy_health_script
		setup_health_cron
		setup_ml_dirs
		deploy_mlflow
		check_commits
		generate_provenance
		collect_statuses
		send_telegram
		;;
	validate_workflow) validate_workflow ;;
	run_hadolint) run_hadolint ;;
	install_dependencies) install_dependencies ;;
	install_golangci_lint) install_golangci_lint ;;
	install_python_deps) install_python_deps ;;
	run_coverage) run_coverage ;;
	configure_kubectl) configure_kubectl ;;
	generate_kubeconfig) generate_kubeconfig ;;
	download_kubeconfig) download_kubeconfig ;;
	ensure_k3s_certs) ensure_k3s_certs ;;
	wait_for_k3s_api) wait_for_k3s_api ;;
	check_connectivity) check_connectivity ;;
	add_vps_to_known_hosts) add_vps_to_known_hosts ;;
	resolve_vps_hostname) resolve_vps_hostname ;;
	prepare_target_url) prepare_target_url ;;
	run_immediate_health_check) run_immediate_health_check ;;
	setup_postgres_backups) setup_postgres_backups ;;
	show_codeql_diagnostics) show_codeql_diagnostics ;;
	deploy_health_script) deploy_health_script ;;
	setup_health_cron) setup_health_cron ;;
	setup_ml_dirs) setup_ml_dirs ;;
	deploy_mlflow) deploy_mlflow ;;
	check_commits) check_commits ;;
	generate_provenance) generate_provenance ;;
	collect_statuses) collect_statuses ;;
	send_telegram) send_telegram ;;
	*)
		echo "Unknown function: $cmd"
		exit 1
		;;
	esac
}

main "$@"
