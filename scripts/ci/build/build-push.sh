#!/bin/bash
set -euo pipefail

list_deploy_images() {
	source "$(dirname "${BASH_SOURCE[0]}")/../lib/images.sh"
	deploy_image_refs "${1:-$(git rev-parse --short HEAD)}"
}

build_go_services() {
	SHA=$(git rev-parse --short HEAD)
	services=(user-service biometric-service training-service gateway device-aggregator data-processor)
	pids=()
	names=()
	for svc in "${services[@]}"; do
		(
			echo "Building $svc..."
			dockerfile="Dockerfile.service"
			build_args=()
			case "$svc" in
			user-service) build_args=(--build-arg SERVICE=user-service --build-arg PORTS=50051) ;;
			biometric-service) build_args=(--build-arg SERVICE=biometric-service --build-arg PORTS=50052) ;;
			training-service) build_args=(--build-arg SERVICE=training-service --build-arg PORTS=50053) ;;
			data-processor) build_args=(--build-arg SERVICE=data-processor --build-arg PORTS=8084) ;;
			gateway) dockerfile="cmd/gateway/Dockerfile" ;;
			device-aggregator) dockerfile="cmd/device-aggregator/Dockerfile" ;;
			*)
				echo "No build config for $svc" >&2
				exit 1
				;;
			esac
			docker buildx build \
				--build-arg GOPROXY=https://proxy.golang.org,direct \
				--cache-from=type=gha,scope="${svc}" \
				--cache-to=type=gha,scope="${svc}",mode=max \
				-t "$REGISTRY/mamuer/project/$svc:$SHA" \
				-t "$REGISTRY/mamuer/project/$svc:latest" \
				-f "$dockerfile" . \
				"${build_args[@]}" \
				--push
		) &
		pids+=($!)
		names+=("$svc")
	done
	for i in "${!pids[@]}"; do
		wait "${pids[$i]}" || {
			echo "Build failed for ${names[$i]}" >&2
			exit 1
		}
	done
	echo "All Go service images built and pushed"
}

build_ml_images() {
	SHA=$(git rev-parse --short HEAD)
	pids=()
	names=()
	if [[ -f "cmd/classifier/Dockerfile" ]]; then
		(
			echo "Building classifier..."
			docker buildx build \
				--cache-from=type=gha,scope=classifier \
				--cache-to=type=gha,scope=classifier,mode=max \
				-t "$REGISTRY/mamuer/project/classifier:$SHA" \
				-t "$REGISTRY/mamuer/project/classifier:latest" \
				-f cmd/classifier/Dockerfile . \
				--push
		) &
		pids+=($!)
		names+=("classifier")
	fi
	if [[ -f "cmd/gan-service/Dockerfile" ]]; then
		(
			echo "Building ml-generator from gan-service..."
			docker buildx build \
				--cache-from=type=gha,scope=ml-generator \
				--cache-to=type=gha,scope=ml-generator,mode=max \
				-t "$REGISTRY/mamuer/project/ml-generator:$SHA" \
				-t "$REGISTRY/mamuer/project/ml-generator:latest" \
				-f cmd/gan-service/Dockerfile . \
				--push
		) &
		pids+=($!)
		names+=("ml-generator")
	fi
	for i in "${!pids[@]}"; do
		wait "${pids[$i]}" || {
			echo "Build failed for ${names[$i]}" >&2
			exit 1
		}
	done
	echo "ML images built and pushed"
}

build_crs_updater() {
	docker buildx build \
		--cache-from=type=gha \
		--cache-to=type=gha,mode=max \
		-t "$REGISTRY/mamuer/project/crs-updater:v1" \
		-f "configs/k8s/base/jobs/Dockerfile" configs/k8s/base/jobs \
		--push
}

build_backup_tools() {
	docker buildx build \
		--cache-from=type=gha,scope=backup-tools \
		--cache-to=type=gha,scope=backup-tools,mode=max \
		-t "$REGISTRY/mamuer/project/backup-tools:pg19" \
		-f "configs/k8s/base/jobs/Dockerfile.backup" configs/k8s/base/jobs \
		--push
}

build_oncall_bot() {
	local image_tag
	image_tag=$(git rev-parse --short HEAD)
	docker buildx build \
		--cache-from=type=gha,scope=oncall-bot \
		--cache-to=type=gha,scope=oncall-bot,mode=max \
		-t "$REGISTRY/mamuer/project/oncall-bot:$image_tag" \
		-t "$REGISTRY/mamuer/project/oncall-bot:v1" \
		-f "scripts/oncall-bot/Dockerfile" scripts/oncall-bot \
		--push
}

build_open_wearables() {
	OPEN_WEARABLES_REF="${OPEN_WEARABLES_REF:-0.11.0}"

	echo "Cloning Open Wearables repo at ${OPEN_WEARABLES_REF}..."
	git clone --depth 1 --branch "${OPEN_WEARABLES_REF}" https://github.com/the-momentum/open-wearables.git /tmp/open-wearables

	OW_UPSTREAM_SHA=$(git -C /tmp/open-wearables rev-parse HEAD)
	echo "Open Wearables upstream: ${OPEN_WEARABLES_REF} (${OW_UPSTREAM_SHA})"

	cat >>/tmp/open-wearables/backend/Dockerfile <<'HARDEN'

USER root
RUN set -eu; \
    PKGS="urllib3>=2.8.0 msgpack>=1.2.3 pyasn1>=0.6.5 dnspython>=2.9.2 setuptools>=78.1.1 tornado opentelemetry-api"; \
    for PY in /opt/venv/bin/python python3 python; do \
        if [ -x "$PY" ] || command -v "$PY" >/dev/null 2>&1; then \
            "$PY" -m pip install --no-cache-dir --upgrade --break-system-packages $PKGS || true; \
        fi; \
    done; \
    if [ -x /opt/venv/bin/python ] && command -v uv >/dev/null 2>&1; then \
        uv pip install --python /opt/venv/bin/python --no-cache-dir --upgrade $PKGS || true; \
    fi; \
    if command -v apt-get >/dev/null 2>&1; then \
        apt-get update && apt-get upgrade -y && rm -rf /var/lib/apt/lists/* || true; \
    fi
HARDEN

	if [[ ! -f /tmp/open-wearables/frontend/svelte.config.js ]]; then
		cat >/tmp/open-wearables/frontend/svelte.config.js <<'SVELTE'
import adapter from '@sveltejs/adapter-node';

/** @type {import('@sveltejs/kit').Config} */
export default {
	kit: {
		adapter: adapter(),
		paths: {
			base: process.env.SVELTEKIT_BASE || '',
			relative: false
		}
	}
};
SVELTE
	fi

	for ow_vite in /tmp/open-wearables/frontend/vite.config.ts /tmp/open-wearables/frontend/vite.config.js; do
		if [[ -f "$ow_vite" ]] && grep -q 'paths:' "$ow_vite"; then
			if grep -q 'paths: { relative: false }' "$ow_vite"; then
				sed -i "s#paths: { relative: false }#paths: { base: process.env.SVELTEKIT_BASE || '', relative: false }#" "$ow_vite"
			fi
			if ! grep -q 'base: process.env.SVELTEKIT_BASE' "$ow_vite"; then
				echo "::error::Failed to wire SVELTEKIT_BASE into $ow_vite" >&2
				exit 1
			fi
		fi
	done

	sed -i 's|^RUN bun run build|ENV SVELTEKIT_BASE=/open-wearables\nRUN bun run build|' /tmp/open-wearables/frontend/Dockerfile

	SHA=$(git rev-parse --short HEAD)
	pids=()
	names=()
	(
		echo "Building Open Wearables backend..."
		docker buildx build \
			--cache-from=type=gha,scope=ow-backend \
			--cache-to=type=gha,scope=ow-backend,mode=max \
			-t ghcr.io/mamuer/project/open-wearables-backend:"$SHA" \
			-t ghcr.io/mamuer/project/open-wearables-backend:latest \
			-f /tmp/open-wearables/backend/Dockerfile /tmp/open-wearables/backend \
			--push
	) &
	pids+=($!)
	names+=("open-wearables-backend")
	(
		echo "Building Open Wearables frontend..."
		docker buildx build \
			--cache-from=type=gha,scope=ow-frontend \
			--cache-to=type=gha,scope=ow-frontend,mode=max \
			-t ghcr.io/mamuer/project/open-wearables-frontend:"$SHA" \
			-t ghcr.io/mamuer/project/open-wearables-frontend:latest \
			-f /tmp/open-wearables/frontend/Dockerfile /tmp/open-wearables/frontend \
			--push
	) &
	pids+=($!)
	names+=("open-wearables-frontend")
	for i in "${!pids[@]}"; do
		wait "${pids[$i]}" || {
			echo "Build failed for ${names[$i]}" >&2
			exit 1
		}
	done
	echo "Open Wearables images pushed"
}

build_go_binaries() {
	set -euo pipefail
	mkdir -p bin
	echo "-> Downloading Go modules sequentially to avoid race conditions..."
	go mod download
	echo "-> Building Go services in parallel..."
	GOMAXPROCS=$(nproc)
	export GOMAXPROCS
	services=()
	while IFS= read -r svc; do
		[[ -n "$svc" ]] && services+=("$svc")
	done < <(find cmd -mindepth 2 -maxdepth 2 -name main.go -printf '%h\n' | sed 's|^cmd/||' | sort)
	pids=()
	names=()
	for svc in "${services[@]}"; do
		echo "  Building $svc..."
		go build -ldflags="-s -w" -o "bin/$svc" ./cmd/"$svc" &
		pids+=($!)
		names+=("$svc")
	done
	for i in "${!pids[@]}"; do
		wait "${pids[$i]}" || {
			echo "Build failed for ${names[$i]}" >&2
			exit 1
		}
	done
	echo "All binaries built successfully (${#services[@]} services)"
	ls -lh bin/
}

build_pgsodium_image() {
	SHA=$(git rev-parse --short HEAD)
	echo "Building pgsodium image..."
	docker buildx build \
		--cache-from=type=gha,scope=pgsodium \
		--cache-to=type=gha,scope=pgsodium,mode=max \
		-t "$REGISTRY/mamuer/project/postgres-pgsodium:$SHA" \
		-t "$REGISTRY/mamuer/project/postgres-pgsodium:latest" \
		-t "$REGISTRY/mamuer/project/postgres-pgsodium:pg19" \
		-f docker/postgres-pgsodium/Dockerfile . \
		--push
}

main() {
	local cmd="${1:-all}"
	case "$cmd" in
	all)
		build_go_services
		build_ml_images
		build_crs_updater
		build_backup_tools
		build_oncall_bot
		build_open_wearables
		build_pgsodium_image
		build_go_binaries
		;;
	build_go_services) build_go_services ;;
	build_ml_images) build_ml_images ;;
	build_crs_updater) build_crs_updater ;;
	build_backup_tools) build_backup_tools ;;
	build_oncall_bot) build_oncall_bot ;;
	build_open_wearables) build_open_wearables ;;
	build_pgsodium_image) build_pgsodium_image ;;
	build_go_binaries) build_go_binaries ;;
	list_deploy_images) list_deploy_images "${2:-}" ;;
	*)
		echo "Unknown function: $cmd"
		exit 1
		;;
	esac
}

main "$@"
