#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/utils.sh"

export RABBITMQ_IMAGE="docker.io/library/rabbitmq:4.4.1-management-alpine"
export VALKEY_IMAGE="docker.io/valkey/valkey:9-alpine"
export POSTGRES_CLIENT_IMAGE="docker.io/library/postgres:19-alpine"
export SILO_IMAGE="docker.io/pgsty/silo:RELEASE.2026-11-12T00-00-00Z"
export GRAFANA_IMAGE="docker.io/grafana/grafana:13.4.0"

INFRA_IMAGES=(
	"$RABBITMQ_IMAGE"
	"$VALKEY_IMAGE"
	"$POSTGRES_CLIENT_IMAGE"
	"$SILO_IMAGE"
	"$GRAFANA_IMAGE"
)

export OTEL_COLLECTOR_IMAGE="docker.io/otel/opentelemetry-collector:0.167.0"
export LOKI_IMAGE="docker.io/grafana/loki:3.7.11"
export PROMTAIL_IMAGE="docker.io/grafana/promtail:3.6.11"
export PROMETHEUS_IMAGE="docker.io/prom/prometheus:v2.55.1"
export ALERTMANAGER_IMAGE="docker.io/prom/alertmanager:v0.35.1"
export JAEGER_IMAGE="docker.io/jaegertracing/all-in-one:1.76.0"

PUBLIC_IMAGES=(
	"$OTEL_COLLECTOR_IMAGE"
	"$LOKI_IMAGE"
	"$PROMTAIL_IMAGE"
	"$PROMETHEUS_IMAGE"
	"$ALERTMANAGER_IMAGE"
	"$JAEGER_IMAGE"
)

PROBLEM_IMAGES=("${INFRA_IMAGES[@]}" "${PUBLIC_IMAGES[@]}" "docker.io/rancher/mirrored-pause:3.10.2" "docker.io/library/busybox:1.37.0" "ghcr.io/mamuer/project/postgres-pgsodium:pg19")

pull_image_with_mirror_fallback() {
	local img="$1"
	local mirror="${img/docker.io\//docker.m.daocloud.io/}"

	if docker pull "$img" >/dev/null 2>&1; then
		return 0
	fi

	if [[ "$mirror" != "$img" ]]; then
		log_warn "Direct pull failed for $img; trying mirror $mirror"
		if docker pull "$mirror" >/dev/null 2>&1; then
			docker tag "$mirror" "$img" >/dev/null 2>&1 || return 1
			return 0
		fi
	fi

	return 1
}

import_problem_images() {
	log_info "=== Importing problem images manually via runner ==="
	if [[ -n "${DOCKER_USERNAME:-}" && -n "${DOCKER_PASSWORD:-}" ]]; then
		echo "${DOCKER_PASSWORD}" | docker login docker.io -u "${DOCKER_USERNAME}" --password-stdin >/dev/null 2>&1 ||
			log_warn "Docker Hub login failed, continuing anonymously"
	fi
	local present
	present=$(bash scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "sudo k3s ctr -n k8s.io images ls -q" || true)
	for img in "${PROBLEM_IMAGES[@]}"; do
		safe_name=$(echo "$img" | tr '/:' '_')
		tar_file="/tmp/${safe_name}.tar"

		if grep -qxF "$img" <<<"$present"; then
			log_info "Image already present on VPS: $img"
			continue
		fi

		log_info "-> [1/4] Pulling $img on runner..."
		if ! pull_image_with_mirror_fallback "$img"; then
			log_warn "Failed to pull $img (rate limit or auth) - skipping; VPS will pull directly if needed"
			continue
		fi

		log_info "-> [2/4] Saving image to $tar_file..."
		docker save "$img" -o "$tar_file"

		log_info "-> [3/4] Uploading archive to VPS..."
		bash scripts/ssh-retry.sh scp "$tar_file" "${VPS_USER}@${VPS_HOST}:/tmp/"

		log_info "-> [4/4] Importing image into k3s containerd on VPS..."
		bash scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "sudo k3s ctr -n k8s.io images import /tmp/${safe_name}.tar && sudo rm -f /tmp/${safe_name}.tar"
		present+=$'\n'"$img"
		log_info "Imported $img"
	done
	log_info "=== Problem images import completed ==="
}

pre_pull_public_images() {
	local ssh_target="${VPS_USER}@${VPS_HOST}"
	local ssh_opts=(-p "${VPS_PORT:-22}" -o BatchMode=yes -o ConnectTimeout=30
		-o ServerAliveInterval=15 -o ServerAliveCountMax=8)
	local present
	present="$(ssh "${ssh_opts[@]}" "$ssh_target" 'sudo k3s ctr -n k8s.io images ls -q' || true)"

	for img in "${PUBLIC_IMAGES[@]}"; do
		if grep -qxF "$img" <<<"$present"; then
			log_info "Image already present on VPS: $img"
			continue
		fi
		log_info "-> Pulling $img directly on VPS..."
		if printf 'sudo timeout 870 k3s ctr -n k8s.io images pull --platform linux/amd64 %q >/dev/null 2>&1\n' "$img" |
			ssh "${ssh_opts[@]}" "$ssh_target" 'bash -s'; then
			log_info "Pulled $img"
			present+=$'\n'"$img"
		else
			log_warn "Failed to pull $img on VPS; the pod will retry via imagePullPolicy"
		fi
	done
	log_info "Public images pre-pull completed"
}

deploy_image_refs() {
	local image_tag="${1:-$(short_sha)}"
	printf '%s\n' \
		"ghcr.io/mamuer/project/user-service:${image_tag}" \
		"ghcr.io/mamuer/project/biometric-service:${image_tag}" \
		"ghcr.io/mamuer/project/training-service:${image_tag}" \
		"ghcr.io/mamuer/project/gateway:${image_tag}" \
		"ghcr.io/mamuer/project/classifier:${image_tag}" \
		"ghcr.io/mamuer/project/device-aggregator:${image_tag}" \
		"ghcr.io/mamuer/project/ml-generator:${image_tag}" \
		"ghcr.io/mamuer/project/open-wearables-backend:${image_tag}" \
		"ghcr.io/mamuer/project/open-wearables-frontend:${image_tag}" \
		"ghcr.io/mamuer/project/data-processor:${image_tag}" \
		"ghcr.io/mamuer/project/postgres-pgsodium:pg19" \
		"ghcr.io/mamuer/project/backup-tools:pg19" \
		"ghcr.io/mamuer/project/oncall-bot:${image_tag}"
}

pre_pull_images() {
	local image_tag remote_script present
	image_tag=$(short_sha)
	if [[ -z "${GITHUB_ACTOR:-}" || -z "${GHCR_TOKEN:-}" ]]; then
		echo "::error::GITHUB_ACTOR and GHCR_TOKEN are required to pre-pull private GHCR images" >&2
		return 1
	fi

	log_info "-> Pre-pulling application images on VPS..."

	local ssh_target="${VPS_USER}@${VPS_HOST}"
	local ssh_opts=(-p "${VPS_PORT:-22}" -o BatchMode=yes -o ConnectTimeout=30
		-o ServerAliveInterval=15 -o ServerAliveCountMax=8)
	present="$(ssh "${ssh_opts[@]}" "$ssh_target" 'sudo k3s ctr -n k8s.io images ls -q' 2>/dev/null || true)"

	remote_script=$(
		printf 'GITHUB_ACTOR=%q\nGHCR_TOKEN=%q\n' \
			"$GITHUB_ACTOR" "$GHCR_TOKEN"
		printf 'set -euo pipefail\n\nimages=(\n%s\n)\n' "$(deploy_image_refs "$image_tag")"
		cat <<'REMOTE'

present_images="$(sudo k3s ctr -n k8s.io images ls -q 2>/dev/null || true)"

for img in "${images[@]}"; do
	if printf '%s\n' "$present_images" | grep -qxF "$img"; then
		echo "-> $img already present on VPS, skipping pull"
		continue
	fi
	echo "-> Pulling $img (download progress hidden)..."
	ctr_output=""
	pulled=0
	for attempt in 1 2; do
		if ctr_output=$(sudo k3s ctr -n k8s.io images pull --user "${GITHUB_ACTOR}:${GHCR_TOKEN}" "$img" 2>&1); then
			pulled=1
			break
		fi
		echo "    ctr attempt ${attempt}/2 failed" >&2
		sleep 3
	done
	if [[ "$pulled" -eq 1 ]]; then
		echo "Pulled $img"
		continue
	fi

	printf '%s\n' "${ctr_output//"$GHCR_TOKEN"/[REDACTED]}" | tail -n 5 | sed 's/^/    ctr: /' >&2

	if cri_output=$(sudo k3s crictl pull --creds "${GITHUB_ACTOR}:${GHCR_TOKEN}" "$img" 2>&1); then
		echo "Pulled $img through CRI (ctr failed, CRI fallback succeeded)"
		continue
	fi
	echo "::error::Failed to pull $img from GHCR; last 30 lines from each method:" >&2
	printf '%s\n' "${ctr_output//"$GHCR_TOKEN"/[REDACTED]}" | tail -n 30 >&2
	printf '%s\n' "${cri_output//"$GHCR_TOKEN"/[REDACTED]}" | tail -n 30 >&2
	exit 1
done
REMOTE
	)
	if ! printf '%s\n' "$remote_script" |
		bash scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "bash -s"; then
		echo "::error::Failed to pre-pull application images; stopping deployment" >&2
		return 1
	fi
	log_info "Pre-pull step completed"
}
