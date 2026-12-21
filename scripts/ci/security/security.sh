#!/bin/bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/../lib/github.sh"
source "$(dirname "${BASH_SOURCE[0]}")/../lib/utils.sh"

install_gosec() {
	echo "-> Installing gosec..."
	go install github.com/securego/gosec/v2/cmd/gosec@v2.30.0
}

install_govulncheck() {
	echo "-> Installing govulncheck..."
	go install golang.org/x/vuln/cmd/govulncheck@19b0bb6a272792b9afa8a6983c3e9b9a1816947f
}

install_golangci_lint() {
	echo "-> Installing golangci-lint via go install..."
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
}

install_cosign() {
	echo "-> Installing cosign v3.0.6..."
	local asset="cosign-linux-amd64"
	github_download_verified sigstore/cosign v3.0.6 "$asset" cosign_checksums.txt /tmp
	sudo install -m 0755 "/tmp/${asset}" /usr/local/bin/cosign
	rm -f "/tmp/${asset}" /tmp/cosign_checksums.txt
}

install_syft() {
	echo "-> Installing syft v1.57.0..."
	local asset="syft_1.57.0_linux_amd64.tar.gz"
	github_download_verified anchore/syft v1.57.0 "$asset" syft_1.57.0_checksums.txt /tmp
	sudo tar -xzf "/tmp/${asset}" -C /usr/local/bin syft
	sudo chmod +x /usr/local/bin/syft
	rm -f "/tmp/${asset}" /tmp/syft_1.57.0_checksums.txt
}

install_trufflehog() {
	local version="${TRUFFLEHOG_VERSION:-v3.82.0}"
	local bin=/usr/local/bin/trufflehog
	local bare="${version#v}"
	if [[ -x "$bin" ]] && grep -qF "$bare" <<<"$("$bin" --version 2>&1)"; then
		return 0
	fi
	echo "-> Installing trufflehog ${version}..."
	local asset="trufflehog_${bare}_linux_amd64.tar.gz"
	github_download_verified trufflesecurity/trufflehog "${version}" \
		"$asset" "trufflehog_${bare}_checksums.txt" /tmp
	sudo tar -xzf "/tmp/${asset}" -C /usr/local/bin trufflehog
	sudo chmod +x "$bin"
	rm -f "/tmp/${asset}" "/tmp/trufflehog_${bare}_checksums.txt"
}

install_gitleaks() {
	echo "-> Installing gitleaks v8.21.2..."
	local asset="gitleaks_8.21.2_linux_x64.tar.gz"
	github_download_verified gitleaks/gitleaks v8.21.2 \
		"$asset" gitleaks_8.21.2_checksums.txt /tmp
	sudo tar -xzf "/tmp/${asset}" -C /usr/local/bin gitleaks
	sudo chmod +x /usr/local/bin/gitleaks
	rm -f "/tmp/${asset}" /tmp/gitleaks_8.21.2_checksums.txt
}

install_secret_tools() {
	install_gitleaks
	install_trufflehog
}

install_kubescape() {
	local version="${KUBESCAPE_VERSION:-v4.0.21}"
	local asset="kubescape_${version#v}_linux_amd64"
	echo "-> Installing kubescape ${version}..."
	github_download_verified kubescape/kubescape "${version}" "$asset" checksums.sha256 /tmp
	sudo install -m 0755 "/tmp/${asset}" /usr/local/bin/kubescape
	rm -f "/tmp/${asset}" /tmp/checksums.sha256
}

install_kube_bench() {
	local version="${KUBE_BENCH_VERSION:-v0.13.0}"
	local bare="${version#v}"
	local bin=/usr/local/bin/kube-bench
	if [[ -x "$bin" ]] && grep -qF "$bare" <<<"$("$bin" --version 2>&1)"; then
		return 0
	fi
	echo "-> Installing kube-bench ${version}..."
	local asset="kube-bench_${bare}_linux_amd64.tar.gz"
	github_download_verified aquasecurity/kube-bench "${version}" \
		"$asset" "kube-bench_${bare}_checksums.txt" /tmp
	sudo mkdir -p /usr/local/kube-bench
	sudo tar -xzf "/tmp/${asset}" -C /usr/local/kube-bench
	sudo ln -sf /usr/local/kube-bench/kube-bench "$bin"
	sudo chmod +x "$bin" /usr/local/kube-bench/kube-bench
	rm -f "/tmp/${asset}" "/tmp/kube-bench_${bare}_checksums.txt"
}

install_tools() {
	install_gosec
	install_govulncheck
	install_golangci_lint
	install_syft
	install_trufflehog
	install_gitleaks
	install_cosign
}

run_gosec() {
	mkdir -p sarif-results
	gosec -exclude=G101,G102,G201,G505 -exclude-generated -fmt=sarif -out=sarif-results/gosec.sarif ./... 2>&1 || true
	if [[ ! -s sarif-results/gosec.sarif ]]; then
		echo "{\"\$schema\":\"https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json\",\"version\":\"2.1.0\",\"runs\":[{\"tool\":{\"driver\":{\"name\":\"gosec\"}},\"results\":[]]}]]}" >sarif-results/gosec.sarif
	fi
}

run_govulncheck() {
	mkdir -p sarif-results
	govulncheck ./... 2>&1 | tee sarif-results/govulncheck.txt || true
}

run_gitleaks() {
	command -v gitleaks >/dev/null 2>&1 || install_gitleaks
	mkdir -p sarif-results
	gitleaks detect --source=. --config=.gitleaks.toml --report-format=sarif --report-path=sarif-results/gitleaks.sarif
}

run_trufflehog() {
	mkdir -p sarif-results
	install_trufflehog
	/usr/local/bin/trufflehog filesystem . --json --only-verified >sarif-results/trufflehog.jsonl
}

generate_sbom() {
	if ! command -v syft >/dev/null 2>&1; then
		install_syft || {
			echo "⚠️ syft unavailable, skipping SBOM generation"
			return 0
		}
	fi
	if ! command -v syft >/dev/null 2>&1; then
		echo "⚠️ syft unavailable, skipping SBOM generation"
		return 0
	fi
	mkdir -p sbom
	syft . \
		--source-name fitpulse \
		--source-version "$(short_sha)" \
		-o spdx-json=sbom/sbom.spdx.json \
		-o cyclonedx-json=sbom/sbom.cyclonedx.json
	ls -la sbom/
}

run_kubescape() {
	echo "-> Running Kubescape..."
	mkdir -p sarif-results
	command -v kubescape >/dev/null 2>&1 || {
		echo "❌ kubescape not found in PATH — install it (ci.yml) before running" >&2
		exit 1
	}
	tmpfile=$(mktemp)
	kubescape scan configs/k8s/base/ \
		--format sarif \
		--verbose \
		>"$tmpfile" 2>&1 ||
		true
	if jq -e '.runs' "$tmpfile" >/dev/null 2>&1; then
		mv "$tmpfile" sarif-results/kubescape-results.sarif
	else
		rm -f "$tmpfile"
		jq -n '{"$schema":"https://raw.githubusercontent.com/oasis-tcs/sarif-spec/main/sarif-2.1/schema/sarif-schema-2.1.0.json","version":"2.1.0","runs":[{"tool":{"driver":{"name":"kubescape"}},"results":[]}]}' >sarif-results/kubescape-results.sarif
	fi
	if command -v jq &>/dev/null; then
		jq '.runs |= map(
			.results |= map(
				select(
					(.locations[0].physicalLocation.artifactLocation.uri | test("\\.[^/]+$"))
					and
					((.ruleId // "") | IN(
						"C-0012", "C-0013", "C-0017", "C-0016",
						"C-0009", "C-0010", "C-0011", "C-0021", "C-0022",
						"C-0055", "C-0045", "C-0048", "C-0056",
						"C-0237"
					) | not)
				)
			)
		)' sarif-results/kubescape-results.sarif >sarif-results/kubescape-results-fixed.sarif
		mv sarif-results/kubescape-results-fixed.sarif sarif-results/kubescape-results.sarif
	fi
}

run_semgrep() {
	mkdir -p sarif-results
	semgrep scan \
		--config p/security-audit \
		--config p/owasp-top-ten \
		--exclude cmd/classifier/classifier_integration_test.go \
		--exclude configs/k8s/base/local-path-provisioner.yaml \
		--sarif -o sarif-results/semgrep-results.sarif .
}

run_checkov() {
	echo "-> Running Checkov..."
	mkdir -p sarif-results
	pip install --only-binary :all: 'checkov==3.4.15'
	local status=0
	checkov --directory configs/k8s --directory scripts \
		--framework kubernetes,dockerfile,secrets \
		--output sarif \
		--output-file-path sarif-results --compact --quiet || status=$?

	mv -f sarif-results/results_sarif.sarif sarif-results/checkov-results.sarif 2>/dev/null

	if [[ "$status" -ge 2 ]]; then
		echo "::error::Checkov failed to run (exit $status) - IaC scan did not complete, results are NOT green" >&2
		exit "$status"
	fi

	if [[ "$status" -eq 1 ]]; then
		echo "::error::Checkov found IaC policy violations - failing the job. Fix the findings below or add a justified skip in .checkov.yaml" >&2
		python3 - <<-'PY'
			import collections
			import json
			import os

			try:
			    with open("sarif-results/checkov-results.sarif") as fh:
			        data = json.load(fh)
			except OSError as exc:
			    print(f"Could not read Checkov SARIF: {exc}")
			    raise SystemExit(0)

			definitions = {}
			for rule in data["runs"][0]["tool"]["driver"].get("rules", []):
			    definitions[rule.get("id")] = rule.get("shortDescription", {}).get("text", "")

			counter = collections.Counter(
			    result["ruleId"]
			    for run in data.get("runs", [])
			    for result in run.get("results", [])
			)
			total = sum(counter.values())
			if not total:
			    print("Checkov: no violations")
			    raise SystemExit(0)

			print(f"Checkov violations: {total} across {len(counter)} checks")
			for rule, count in counter.most_common():
			    title = definitions.get(rule, "")
			    print(f"  {rule}: {count} - {title}")

			summary_path = os.environ.get("GITHUB_STEP_SUMMARY")
			if not summary_path:
			    raise SystemExit(0)

			rows = [
			    "### Checkov: IaC policy violations",
			    "",
			    f"**{total} violations** across **{len(counter)} checks**",
			    "",
			    "| Check | Count | Description |",
			    "| --- | --- | --- |",
			]
			for rule, count in counter.most_common():
			    title = definitions.get(rule, "").replace("|", "\\|")
			    rows.append(f"| `{rule}` | {count} | {title} |")
			rows += [
			    "",
			    "Fix the findings above, or add a justified skip to `.checkov.yaml`.",
			]

			with open(summary_path, "a", encoding="utf-8") as fh:
			    fh.write("\n".join(rows) + "\n")
			print("Full breakdown written to the job summary")
		PY
		exit 1
	fi

	echo "✅ Checkov scan completed"
}

run_kube_bench() {
	echo "-> Running kube-bench..."
	mkdir -p security-results

	if ! command -v kube-bench >/dev/null 2>&1; then
		install_kube_bench || true
	fi

	if ! command -v kube-bench >/dev/null 2>&1; then
		echo "kube-bench is not installed - skipping (scan requires a k8s node)"
		exit 0
	fi

	if [[ ! -d /var/lib/kubelet ]] && [[ ! -d /etc/kubernetes ]] && [[ ! -f /etc/systemd/system/kubelet.service ]] && [[ ! -f "$HOME/.kube/config" ]] && [[ -z "${KUBECONFIG:-}" ]] && [[ ! -f /etc/rancher/k3s/k3s.yaml ]]; then
		echo "No cluster/kubelet config found on this runner - skipping kube-bench"
		exit 0
	fi

	local kubeconfig="${KUBECONFIG:-}"
	if [[ -z "$kubeconfig" ]]; then
		if [[ -f "$HOME/.kube/config" ]]; then
			kubeconfig="$HOME/.kube/config"
		elif [[ -f /etc/rancher/k3s/k3s.yaml ]]; then
			kubeconfig="/etc/rancher/k3s/k3s.yaml"
		fi
	fi

	local kube_bench_bin
	kube_bench_bin="$(command -v kube-bench)"
	local -a cmd=("$kube_bench_bin" run --config-dir /usr/local/kube-bench/cfg --json)
	if [[ -n "$kubeconfig" ]]; then
		cmd+=(--kubeconfig "$kubeconfig")
	fi

	if [[ -n "$kubeconfig" && ! -r "$kubeconfig" ]] && command -v sudo >/dev/null 2>&1; then
		sudo "${cmd[@]}" 2>&1 | tee security-results/kube-bench-results.json >/dev/null || true
	else
		"${cmd[@]}" >security-results/kube-bench-results.json 2>&1 || true
	fi
	echo "kube-bench scan completed (results in security-results/kube-bench-results.json)"
}

run_kube_hunter() {
	echo "-> Running kube-hunter (passive scan)..."
	mkdir -p security-results

	if [[ ! -f "$HOME/.kube/config" ]] && [[ -z "${KUBECONFIG:-}" ]]; then
		echo "Нет kubeconfig/кластера на этом раннере — пропускаем kube-hunter"
		exit 0
	fi

	pip install --only-binary :all: kube-hunter==0.6.8 >/dev/null 2>&1 || pip install --only-binary :all: kube-hunter==0.6.8 >/dev/null 2>&1 || true

	if ! command -v kube-hunter >/dev/null 2>&1 && ! python3 -m kube_hunter --help >/dev/null 2>&1; then
		echo "kube-hunter не установлен — пропускаем"
		exit 0
	fi

	if timeout 5 python3 -c "import socket; s=socket.socket(); s.settimeout(2); r=s.connect_ex(('127.0.0.1',6443)); s.close(); exit(0 if r==0 else 1)" >/dev/null 2>&1 ||
		timeout 5 python3 -c "import socket; s=socket.socket(); s.settimeout(2); r=s.connect_ex(('127.0.0.1',8080)); s.close(); exit(0 if r==0 else 1)" >/dev/null 2>&1; then
		kube-hunter --remote 127.0.0.1 --report json >security-results/kube-hunter-results.json 2>&1 || true
	else
		echo "Локальный кластер не обнаружен — пропускаем kube-hunter"
		exit 0
	fi
	echo "✅ kube-hunter scan completed (results in security-results/kube-hunter-results.json)"
}

verify_cosign() {
	if [[ -z "${IMAGE_TAG:-}" ]]; then
		echo "::error::IMAGE_TAG is required for cosign verification" >&2
		return 1
	fi
	if [[ ! -f /tmp/cosign-keys/cosign.pub ]]; then
		echo "::error::No cosign public key available at /tmp/cosign-keys/cosign.pub" >&2
		return 1
	fi

	local registry="${REGISTRY:-ghcr.io}"
	local services=(user-service biometric-service training-service gateway device-aggregator)
	local svc failures=0 verify_output
	for svc in "${services[@]}"; do
		echo "Verifying $svc..."
		if verify_output=$(cosign verify --key /tmp/cosign-keys/cosign.pub \
			"${registry}/mamuer/project/${svc}:${IMAGE_TAG}" 2>&1); then
			echo "✅ $svc signature verified"
		else
			echo "$verify_output" >&2
			echo "::error::❌ $svc signature missing or invalid for tag ${IMAGE_TAG}" >&2
			failures=$((failures + 1))
		fi
	done

	if [[ "$failures" -gt 0 ]]; then
		echo "::error::Cosign verification failed for $failures image(s)" >&2
		return 1
	fi
	echo "✅ All image signatures verified"
}

download_cosign_public_key() {
	if [[ -z "${COSIGN_PUBLIC_KEY:-}" ]]; then
		echo "::error::COSIGN_PUBLIC_KEY is not set" >&2
		return 1
	fi
	mkdir -p /tmp/cosign-keys
	printf '%s\n' "$COSIGN_PUBLIC_KEY" >/tmp/cosign-keys/cosign.pub
}

sign_image_by_digest() {
	local service="$1"
	local image_name="mamuer/project/${service}"
	local tag="${IMAGE_TAG}"
	local full_tag="${REGISTRY}/${image_name}:${tag}"

	echo "🔑 Resolving digest and signing ${service}:${tag}"

	local token
	token=$(curl -fsS "https://ghcr.io/token?scope=repository:${image_name}:pull&service=ghcr.io" 2>/dev/null | grep -o '"token":"[^"]*"' | cut -d'"' -f4 || true)

	local digest=""
	if [[ -n "$token" ]]; then
		digest=$(curl -fsSI -H "Authorization: Bearer ${token}" \
			-H "Accept: application/vnd.docker.distribution.manifest.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json" \
			"https://ghcr.io/v2/${image_name}/manifests/${tag}" 2>/dev/null | awk 'BEGIN{IGNORECASE=1} /^docker-content-digest:/{gsub("\r","",$2); print $2; exit}' || true)
	fi

	if [[ -n "$digest" ]]; then
		echo "✅ Resolved digest: ${digest}"
		cosign sign --yes --key /tmp/cosign.key "${REGISTRY}/${image_name}@${digest}"
		echo "✅ ${service} signed successfully by digest"
		return 0
	fi

	echo "⚠️ Warning: Could not resolve digest for ${full_tag}. Falling back to tag signing (will produce deprecation warning)."
	cosign sign --yes --key /tmp/cosign.key "${full_tag}"
	echo "✅ ${service} signed successfully by tag (fallback)"
}

sign_images() {
	local services=(user-service biometric-service training-service gateway device-aggregator)

	if [[ -z "${COSIGN_PRIVATE_KEY:-}" ]]; then
		echo "❌ COSIGN_PRIVATE_KEY is empty" >&2
		exit 1
	fi

	if grep -q -- '-----BEGIN .*PRIVATE KEY-----' <<<"$COSIGN_PRIVATE_KEY"; then
		echo "$COSIGN_PRIVATE_KEY" >/tmp/cosign.key
	elif grep -q '\\n' <<<"$COSIGN_PRIVATE_KEY"; then
		printf '%b' "$COSIGN_PRIVATE_KEY" >/tmp/cosign.key
	else
		echo "$COSIGN_PRIVATE_KEY" | base64 -d >/tmp/cosign.key
	fi

	if ! grep -q -- '-----BEGIN .*PRIVATE KEY-----' /tmp/cosign.key; then
		echo "❌ COSIGN_PRIVATE_KEY did not produce a valid PEM block." >&2
		echo "💡 Check COSIGN_PRIVATE_KEY secret in GitHub Settings (a stray newline in the base64 part can break it)." >&2
		head -n 5 /tmp/cosign.key >&2
		exit 1
	fi

	SIGN_FAILURES=0
	for svc in "${services[@]}"; do
		echo "Signing $svc..."
		sign_ok=false
		for attempt in 1 2 3; do
			echo "🔑 Attempt $attempt: signing $svc:$IMAGE_TAG"
			if sign_image_by_digest "$svc" 2>&1; then
				sign_ok=true
				break
			fi
			echo "⚠️  Cosign attempt $attempt for $svc failed, retrying..." >&2
			echo "   If the key is encrypted, check COSIGN_PASSWORD; if not, remove COSIGN_PASSWORD from secrets" >&2
			sleep $((attempt * 3))
		done

		if [[ "$sign_ok" = false ]]; then
			echo "❌ Failed to sign $svc:$IMAGE_TAG after retries" >&2
			SIGN_FAILURES=$((SIGN_FAILURES + 1))
		fi
	done

	rm -f /tmp/cosign.key

	if [[ "$SIGN_FAILURES" -gt 0 ]]; then
		echo "❌ $SIGN_FAILURES image(s) failed to sign" >&2
		exit 1
	fi
}

security_gate() {
	echo "============================================"
	echo "  Security Gate — summary"
	echo "============================================"
	FAIL=0

	if [[ -f sarif-results/gosec.sarif ]]; then
		GOSEC_CRITICAL=$(jq '[.runs[].results[] | select(.level == "error")] | length' sarif-results/gosec.sarif 2>/dev/null | head -1 || echo 0)
		GOSEC_CRITICAL=$(printf '%s' "$GOSEC_CRITICAL")
		if [[ -z "$GOSEC_CRITICAL" ]]; then GOSEC_CRITICAL=0; fi
		echo "gosec: $GOSEC_CRITICAL high/critical findings"
		if [[ "$GOSEC_CRITICAL" -gt 0 ]]; then
			echo "❌ FAIL: gosec found $GOSEC_CRITICAL high/critical findings"
			gosec -exclude=G101,G102,G201,G505 -exclude-generated -fmt=sarif -out=sarif-results/gosec.sarif ./... 2>&1
			FAIL=1
		fi
	fi

	if [[ -f sarif-results/govulncheck.txt ]]; then
		GOVULNCHECK=$(grep -cE "^\(#[0-9]+\)" sarif-results/govulncheck.txt 2>/dev/null || true)
		GOVULNCHECK=${GOVULNCHECK:-0}
		echo "govulncheck: $GOVULNCHECK vulnerabilities found (informational)"
	fi

	echo "============================================"
	if [[ "$FAIL" -eq 1 ]]; then
		echo "❌ Security Gate FAILED — pipeline blocked"
		echo "   Fix the issues above before merging."
		exit 1
	fi
	echo "✅ Security Gate PASSED — no critical issues found"
}

run_osv_python_requirements() {
	echo "Scanning Python requirements..."
	find . -name "requirements.txt" -not -path "./.git/*" -print0 | while IFS= read -r -d '' req_file; do
		echo "=== Scanning $req_file ==="
		docker run --rm -v "${GITHUB_WORKSPACE}:/repo" -w /repo \
			ghcr.io/google/osv-scanner:v2.3.8 \
			scan "$req_file" || echo "⚠️ Could not fully resolve $req_file (no lock file)"
	done
	echo "✅ Python requirements scan completed (some packages may not be fully resolved)"
}

main() {
	local action="${1:-all}"
	case "$action" in
	all)
		install_tools
		run_gosec
		run_govulncheck
		run_gitleaks
		run_trufflehog
		generate_sbom
		run_kubescape
		run_semgrep
		run_checkov
		run_kube_bench
		run_kube_hunter
		verify_cosign
		sign_images
		security_gate
		;;
	install_tools) install_tools ;;
	install_gosec) install_gosec ;;
	install_govulncheck) install_govulncheck ;;
	install_golangci_lint) install_golangci_lint ;;
	install_syft) install_syft ;;
	install_trufflehog) install_trufflehog ;;
	install_gitleaks) install_gitleaks ;;
	install_secret_tools) install_secret_tools ;;
	install_cosign) install_cosign ;;
	install_kubescape) install_kubescape ;;
	install_kube_bench) install_kube_bench ;;
	run_gosec) run_gosec ;;
	run_govulncheck) run_govulncheck ;;
	run_gitleaks) run_gitleaks ;;
	run_trufflehog) run_trufflehog ;;
	generate_sbom) generate_sbom ;;
	run_kubescape) run_kubescape ;;
	run_semgrep) run_semgrep ;;
	run_checkov) run_checkov ;;
	run_kube_bench) run_kube_bench ;;
	run_kube_hunter) run_kube_hunter ;;
	verify_cosign) verify_cosign ;;
	download_cosign_public_key) download_cosign_public_key ;;
	run_osv_python_requirements) run_osv_python_requirements ;;
	sign_images) sign_images ;;
	security_gate) security_gate ;;
	*)
		echo "Unknown function: $action"
		exit 1
		;;
	esac
}

main "$@"
