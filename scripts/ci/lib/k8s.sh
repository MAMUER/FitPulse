#!/usr/bin/env bash
set -euo pipefail

source "$(dirname "${BASH_SOURCE[0]}")/utils.sh"

readonly GH_GROUP_END="::endgroup::"
readonly PRODUCTION_NAMESPACE="fitness-platform-production"

cleanup_cluster_resources() {
	echo "=== Cleaning up stale cluster resources ==="
	local ns="$PRODUCTION_NAMESPACE"
	local stale

	for namespace in "$ns" minio monitoring; do
		stale=$(kubectl get rs -n "$namespace" -o json 2>/dev/null |
			jq -r '.items[]
				| select((.spec.replicas // 0) == 0)
				| select(.metadata.creationTimestamp != null)
				| select((now - (.metadata.creationTimestamp | fromdateiso8601)) > 3600)
				| .metadata.name' 2>/dev/null || true)
		if [[ -n "$stale" ]]; then
			echo "-> Pruning $(printf '%s\n' "$stale" | wc -l) stale ReplicaSet(s) in $namespace"
			printf '%s\n' "$stale" | xargs -r -n 20 kubectl delete rs -n "$namespace" --wait=false >/dev/null 2>&1 || true
		fi
	done

	stale=$(kubectl get jobs -n "$ns" -o json 2>/dev/null |
		jq -r '.items[]
			| select(
				((.status.succeeded // 0) > 0)
				or ((.status.failed // 0) > 0)
				or (((.status.active // 0) > 0)
					and (.metadata.creationTimestamp != null)
					and ((now - (.metadata.creationTimestamp | fromdateiso8601)) > 1800))
			)
			| .metadata.name' 2>/dev/null || true)
	if [[ -n "$stale" ]]; then
		echo "-> Deleting $(printf '%s\n' "$stale" | wc -l) stale Job(s)"
		printf '%s\n' "$stale" | xargs -r -n 20 kubectl delete job -n "$ns" --wait=false >/dev/null 2>&1 || true
	fi

	kubectl get pods -n "$ns" -o name 2>/dev/null | grep 'cm-acme-http-solver' |
		xargs -r -n 20 kubectl delete -n "$ns" --wait=false >/dev/null 2>&1 || true
	kubectl get svc -n "$ns" -o name 2>/dev/null | grep 'cm-acme-http-solver' |
		xargs -r -n 20 kubectl delete -n "$ns" --wait=false >/dev/null 2>&1 || true

	kubectl delete hpa --all -n "$ns" --ignore-not-found=true >/dev/null 2>&1 || true

	kubectl delete ingress jaeger-ingress open-wearables-ingress -n "$ns" \
		--ignore-not-found=true >/dev/null 2>&1 || true

	if kubectl get pvc postgres-wal-archive -n "$ns" >/dev/null 2>&1 &&
		! { kubectl get pods -n "$ns" -o json 2>/dev/null |
			jq -e '.items[] | select(.spec.volumes[]? | .persistentVolumeClaim?.claimName == "postgres-wal-archive")' >/dev/null 2>&1; }; then
		echo "-> Deleting orphan PVC postgres-wal-archive"
		kubectl delete pvc postgres-wal-archive -n "$ns" --wait=false >/dev/null 2>&1 || true
	fi

	echo "Cleanup complete"
}

scale_open_wearables_deployments() {
	local replicas="$1"
	local deploy
	ensure_k8s_api_ready 300 || return 1
	for deploy in open-wearables open-wearables-frontend; do
		kubectl_retry kubectl scale deployment/"$deploy" -n "${PRODUCTION_NAMESPACE}" --replicas="$replicas" --timeout=60s || return 1
	done
}

apply_manifests() {
	local profile
	profile="$(deploy_profile)"
	echo "Deploy profile: ${profile}"
	echo "Waiting for k8s API internal availability..."
	ensure_k8s_api_stable 300 20 || return 1
	echo "Waiting for k8s API nodes..."
	if ! wait_for_node_ready 300; then
		kubectl cluster-info || true
		kubectl get nodes -o wide || true
		return 1
	fi
	if is_conservative_deploy; then
		echo "Conservative deploy: post-provision settle window (60s) before applying manifests..."
		sleep 60
		ensure_k8s_api_stable 300 20 || return 1
	fi

	cleanup_cluster_resources

	echo "Deleting immutable Jobs for fresh recreation..."
	for job in migrate-db seed-admin create-open-wearables-db reset-open-wearables-db; do
		kubectl_retry kubectl delete job "$job" -n "${PRODUCTION_NAMESPACE}" --ignore-not-found=true --wait=false --request-timeout=30s >/dev/null 2>&1 || true
	done

	if is_conservative_deploy; then
		echo "Conservative deploy: letting the cluster settle before applying manifests..."
		sleep 30
		ensure_k8s_api_stable 300 20 || return 1
	fi

	echo "Applying manifests idempotently..."
	(
		cd configs/k8s/overlays/production
		applied=false
		for attempt in 1 2 3 4 5; do
			ensure_k8s_api_stable 300 10 || true
			if kustomize build --load-restrictor=LoadRestrictionsNone . | kubectl apply --validate=false --request-timeout=180s -f -; then
				applied=true
				break
			fi
			echo "Apply attempt $attempt/5 failed; waiting for the API server to recover..." >&2
			ensure_k8s_api_stable 300 15 || true
			sleep $((attempt * 10))
		done
		if [[ "$applied" != true ]]; then
			echo "Failed to apply manifests" >&2
			kubectl get pods -A -o wide || true
			exit 1
		fi
	)
	echo "Production overlay applied successfully"

	if is_conservative_deploy; then
		echo "Conservative deploy: holding Open Wearables and observability until core services are healthy..."
		scale_open_wearables_deployments 0 || true
		disable_observability || true
		ensure_k8s_api_stable 300 10 || true
	fi

	echo "Waiting for ConfigMaps to propagate..."
	sleep 15
}

restart_app_deployments() {
	echo "Rolling restart of application deployments..."
	local profile
	profile="$(deploy_profile)"
	local waves=(
		"gateway user-service training-service"
		"biometric-service device-aggregator data-processor"
		"classifier ml-generator"
	)
	local wave deploy rollout_timeout
	for wave in "${waves[@]}"; do
		echo "-> Restart wave: ${wave}"
		ensure_k8s_api_stable 300 10 || return 1
		for deploy in $wave; do
			kubectl_retry kubectl rollout restart deployment/"$deploy" -n "${PRODUCTION_NAMESPACE}" --request-timeout=30s || true
		done
		for deploy in $wave; do
			rollout_timeout="300s"
			if [[ "$deploy" == "classifier" || "$deploy" == "ml-generator" ]]; then
				rollout_timeout="600s"
			fi
			echo "-> Waiting for rollout: $deploy (${rollout_timeout})"
			kubectl_retry kubectl rollout status "deployment/$deploy" -n "${PRODUCTION_NAMESPACE}" --timeout="$rollout_timeout" || {
				echo "::error::Deployment $deploy failed to roll out in wave (${wave})" >&2
				kubectl get pods -n "${PRODUCTION_NAMESPACE}" -l "app=$deploy" -o wide || true
				kubectl describe deployment "$deploy" -n "${PRODUCTION_NAMESPACE}" || true
				return 1
			}
		done
		if is_conservative_deploy; then
			echo "Conservative deploy: settling 20s between app waves..."
			sleep 20
		else
			sleep 5
		fi
	done
	echo "Application deployment restarts completed (profile: ${profile})"
}

restart_rabbitmq_pod() {
	echo '-> Refreshing RabbitMQ pod to pick up updated StatefulSet spec/volumes...'
	ensure_k8s_api_stable 300 10 || return 1
	if kubectl_retry kubectl get pod rabbitmq-0 -n "${PRODUCTION_NAMESPACE}" --ignore-not-found=true --request-timeout=20s >/dev/null 2>&1; then
		kubectl_retry kubectl delete pod rabbitmq-0 -n "${PRODUCTION_NAMESPACE}" --request-timeout=30s --wait=false >/dev/null 2>&1 || true
		sleep 15
		echo '-> RabbitMQ pod deleted; StatefulSet will recreate it with the current spec'
	else
		echo '-> RabbitMQ pod not present yet, skipping refresh'
	fi
}

wait_for_rabbitmq() {
	echo "Waiting for RabbitMQ pod to be scheduled..."
	ensure_k8s_api_stable 300 10 || return 1
	for i in {1..60}; do
		POD_NAME=$(kubectl get pods -l app=rabbitmq -n "${PRODUCTION_NAMESPACE}" --request-timeout=20s -o jsonpath='{.items[0].metadata.name}' 2>/dev/null || echo "")
		if [[ -n "$POD_NAME" ]]; then
			echo "RabbitMQ pod found: $POD_NAME"
			break
		fi
		echo "Attempt $i/60: waiting for RabbitMQ pod..."
		sleep 2
	done
	if [[ -z "$POD_NAME" ]]; then
		echo "::warning::RabbitMQ pod not scheduled. Checking events..."
		kubectl get events -n "${PRODUCTION_NAMESPACE}" --sort-by=.lastTimestamp | grep -i rabbitmq || true
		kubectl describe statefulset rabbitmq -n "${PRODUCTION_NAMESPACE}" || true
	fi
	echo "Waiting for RabbitMQ StatefulSet to be ready..."
	if kubectl_retry kubectl rollout status statefulset/rabbitmq -n "${PRODUCTION_NAMESPACE}" --timeout=300s; then
		echo "RabbitMQ is ready"
	else
		echo "::error::RabbitMQ is not ready. Every backend service depends on it" >&2
		kubectl get pods -n "${PRODUCTION_NAMESPACE}" -l app=rabbitmq -o wide >&2 || true
		kubectl describe statefulset rabbitmq -n "${PRODUCTION_NAMESPACE}" >&2 || true
		kubectl get events -n "${PRODUCTION_NAMESPACE}" --field-selector involvedObject.name=rabbitmq-0 --sort-by=.lastTimestamp 2>/dev/null | tail -20 >&2 || true
		return 1
	fi
}

verify_postgres() {
	echo "=== Checking resources in namespace ==="
	kubectl get all -n "${PRODUCTION_NAMESPACE}"
	echo "=== Checking StatefulSet specifically ==="
	if ! kubectl get statefulset postgres -n "${PRODUCTION_NAMESPACE}" >/dev/null 2>&1; then
		echo "::warning::StatefulSet 'postgres' not found. Re-applying manifests..."
		cd configs/k8s/overlays/production
		kustomize build --load-restrictor=LoadRestrictionsNone . | timeout 120 kubectl apply --validate=false --timeout=30s --force -f - || true
		echo "Waiting 30s for StatefulSet to appear..."
		sleep 30
	fi
	kubectl get statefulset postgres -n "${PRODUCTION_NAMESPACE}" -o wide || true
	kubectl describe statefulset postgres -n "${PRODUCTION_NAMESPACE}" || true
	echo "=== Checking pods ==="
	kubectl get pods -n "${PRODUCTION_NAMESPACE}" -o wide
}

run_migrations() {
	local namespace="$PRODUCTION_NAMESPACE"
	local job="migrate-db"
	local job_conditions job_query_error
	local outer_attempt

	for outer_attempt in {1..3}; do
		echo "Running database migrations (V1__full_schema.sql)... attempt ${outer_attempt}/3"
		ensure_k8s_api_stable 300 10 || return 1
		kubectl_retry kubectl delete job "$job" -n "$namespace" --ignore-not-found=true --wait=true --request-timeout=60s || true
		kubectl_retry kubectl apply -f configs/k8s/base/jobs/migrate-db.yaml -n "$namespace" --request-timeout=60s || return 1
		echo "Waiting for migrate-db job to complete or fail..."
		for attempt in {1..60}; do
			job_query_error=""
			if job_conditions=$(kubectl get job "$job" -n "$namespace" \
				--request-timeout=20s -o jsonpath='{range .status.conditions[*]}{.type}={.status}{"\n"}{end}' 2>&1); then
				if grep -q '^Complete=True$' <<<"$job_conditions"; then
					echo "Database migrations completed successfully"
					if ! kubectl logs "job/$job" -n "$namespace" --all-containers=true \
						--timestamps --tail=200 2>&1; then
						echo "::warning::Could not retrieve completed migration logs" >&2
					fi
					echo "Verifying tables were created..."
					kubectl exec -n "$namespace" postgres-0 -- \
						psql -U "${POSTGRES_USER:-fitness_admin}" -d "${POSTGRES_DB:-fitness}" -c "SELECT table_name FROM information_schema.tables WHERE table_schema='public' ORDER BY table_name;" || echo "::warning::table verification failed" >&2
					return 0
				fi
				if grep -q '^Failed=True$' <<<"$job_conditions"; then
					echo "::warning::migrate-db job failed on attempt ${outer_attempt}/3" >&2
					echo "=== migrate-db pod logs (current + previous) ==="
					for p in $(kubectl get pods -n "$namespace" -l "job-name=$job" -o name 2>/dev/null); do
						echo "--- $p (current) ---"
						kubectl logs "$p" -n "$namespace" --all-containers --tail=100 2>&1 || true
						echo "--- $p (previous) ---"
						kubectl logs "$p" -n "$namespace" --all-containers --previous --tail=100 2>&1 || true
					done
					diagnose_job "$namespace" "$job"
					break
				fi
			else
				job_query_error="$job_conditions"
				if is_transient_k8s_api_error "$job_query_error"; then
					echo "::warning::Transient API error while reading migrate-db status: $job_query_error" >&2
					ensure_k8s_api_stable 300 10 || true
				fi
			fi
			if ((attempt % 6 == 0)); then
				if [[ -n "$job_query_error" ]]; then
					echo "::warning::Unable to read migrate-db job status: $job_query_error" >&2
				else
					echo "  [$(date +%H:%M:%S)] Job still active after $((attempt * 5)) seconds"
				fi
			fi
			if [[ "$attempt" -eq 60 ]]; then
				echo "::warning::migrate-db job did not complete within 300 seconds on attempt ${outer_attempt}/3" >&2
				diagnose_job "$namespace" "$job"
				break
			fi
			sleep 5
		done
		echo "Retrying migrations in 10s..."
		sleep 10
	done

	echo "::error::migrate-db job failed after 3 attempts" >&2
	return 1
}

diagnose_job() {
	local namespace="$1"
	local job="$2"
	local pods pod containers restart_status container restart_count

	echo "=== Job diagnostics: $namespace/$job ==="
	kubectl describe job "$job" -n "$namespace" 2>&1 || true
	pods=$(kubectl get pods -n "$namespace" -l "job-name=$job" -o jsonpath='{range .items[*]}{.metadata.name}{"\n"}{end}' 2>/dev/null || true)
	if [[ -z "$pods" ]]; then
		echo "No pods found for job $job"
	else
		while IFS= read -r pod; do
			[[ -z "$pod" ]] && continue
			echo "--- Pod: $pod ---"
			kubectl describe pod "$pod" -n "$namespace" 2>&1 || true
			containers=$(kubectl get pod "$pod" -n "$namespace" -o jsonpath='{range .spec.initContainers[*]}{.name}{"\n"}{end}{range .spec.containers[*]}{.name}{"\n"}{end}' 2>/dev/null || true)
			restart_status=$(kubectl get pod "$pod" -n "$namespace" -o jsonpath='{range .status.initContainerStatuses[*]}{.name}={.restartCount}{"\n"}{end}{range .status.containerStatuses[*]}{.name}={.restartCount}{"\n"}{end}' 2>/dev/null || true)
			while IFS= read -r container; do
				[[ -z "$container" ]] && continue
				echo "--- Current logs: $container ---"
				kubectl logs "$pod" -n "$namespace" -c "$container" --timestamps --tail=200 2>&1 || true
				restart_count=$(printf '%s\n' "$restart_status" | awk -F= -v name="$container" '$1 == name {print $2; exit}')
				if [[ "$restart_count" =~ ^[0-9]+$ ]] && ((restart_count > 0)); then
					echo "--- Previous logs: $container (restart count: $restart_count) ---"
					kubectl logs "$pod" -n "$namespace" -c "$container" --previous --timestamps --tail=200 2>&1 || true
				fi
			done <<<"$containers"
			echo "--- Events for pod $pod ---"
			kubectl get events -n "$namespace" --field-selector "involvedObject.name=$pod" --sort-by=.lastTimestamp 2>&1 || true
		done <<<"$pods"
	fi
}

run_seed_admin() {
	local seed_check_script
	echo "=== Running seed-admin job ==="
	echo "Timestamp: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
	echo "-> Checking required secrets..."
	if [[ -z "${SEED_ADMIN_EMAIL:-}" ]]; then
		echo "SEED_ADMIN_EMAIL is empty!"
		exit 1
	fi
	if [[ -z "${SEED_ADMIN_PASSWORD:-}" ]]; then
		echo "SEED_ADMIN_PASSWORD is empty!"
		exit 1
	fi
	if [[ -n "${SEED_ADMIN2_EMAIL:-}" && -z "${SEED_ADMIN2_PASSWORD:-}" ]]; then
		echo "SEED_ADMIN2_PASSWORD is empty!"
		exit 1
	fi
	if [[ -n "${SEED_ADMIN2_PASSWORD:-}" && -z "${SEED_ADMIN2_EMAIL:-}" ]]; then
		echo "SEED_ADMIN2_EMAIL is empty!"
		exit 1
	fi
	echo "Secrets present (values hidden)"
	ensure_k8s_api_stable 300 10 || return 1
	echo "-> Cleaning up existing seed-admin job..."
	kubectl_retry kubectl delete job seed-admin -n "${PRODUCTION_NAMESPACE}" --ignore-not-found=true --wait=true --request-timeout=60s 2>&1 || true
	sleep 5
	echo "-> Applying seed-admin Job from YAML..."
	kubectl_retry kubectl apply -f configs/k8s/base/jobs/seed-admin.yaml -n "${PRODUCTION_NAMESPACE}" --request-timeout=60s 2>&1 || return 1
	echo "-> Monitoring pod status..."
	MONITOR_START=$(date +%s)
	JOB_COMPLETE=false
	for i in {1..30}; do
		JOB_CONDITIONS=$(kubectl get job seed-admin -n "${PRODUCTION_NAMESPACE}" --request-timeout=20s -o jsonpath='{range .status.conditions[*]}{.type}={.status}{"\n"}{end}' 2>/dev/null || echo "NotFound")
		if grep -q '^Complete=True$' <<<"$JOB_CONDITIONS"; then
			echo "Job completed successfully"
			JOB_COMPLETE=true
			break
		fi
		if grep -q '^Failed=True$' <<<"$JOB_CONDITIONS"; then
			echo "::error::seed-admin job failed before completion" >&2
			break
		fi
		if [[ "$JOB_CONDITIONS" == "NotFound" ]] && is_conservative_deploy; then
			echo "::warning::seed-admin job not found during polling; API may be unstable" >&2
			ensure_k8s_api_stable 300 10 || true
		fi
		POD_NAME=$(kubectl get pods -n "${PRODUCTION_NAMESPACE}" -l app=seed-admin --request-timeout=20s -o jsonpath='{.items[0].metadata.name}' 2>/dev/null || true)
		if [[ -n "$POD_NAME" ]]; then
			POD_STATE=$(kubectl get pod "$POD_NAME" -n "${PRODUCTION_NAMESPACE}" --request-timeout=20s -o jsonpath='{.status.phase}{" "}{range .status.containerStatuses[*]}{.state.waiting.reason}{.state.terminated.reason} restarts={.restartCount}{" "}{end}' 2>/dev/null || echo "Unknown")
			echo "  [$(date +%H:%M:%S)] Pod $POD_NAME: ${POD_STATE:-status pending}"
		else
			echo "  [$(date +%H:%M:%S)] Waiting for seed-admin pod..."
		fi
		if [[ "$(($(date +%s) - MONITOR_START))" -ge 300 ]]; then
			echo "::error::Timed out waiting for seed-admin job after 300 seconds" >&2
			break
		fi
		sleep 10
	done

	SEED_STATUS=0
	if [[ "$JOB_COMPLETE" == "true" ]]; then
		kubectl logs job/seed-admin -n "${PRODUCTION_NAMESPACE}" --all-containers --timestamps --tail=200 2>&1 || true
	else
		echo "::error::seed-admin job did not complete; collecting diagnostics before cleanup" >&2
		diagnose_job "${PRODUCTION_NAMESPACE}" seed-admin
		echo "-> Checking whether seeded admins exist using the encrypted-email hash..."
		seed_check_script=$(
			cat <<'REMOTE'
export PGPASSWORD="$(cat /etc/secrets/POSTGRES_PASSWORD)"
exec psql -U "$(cat /etc/secrets/POSTGRES_USER)" \
	-d "$(cat /etc/secrets/POSTGRES_DB)" \
	-v ON_ERROR_STOP=1 -v email="$1" -At
REMOTE
		)
		ADMIN_EMAILS=("$SEED_ADMIN_EMAIL")
		if [[ -n "${SEED_ADMIN2_EMAIL:-}" ]]; then
			ADMIN_EMAILS+=("$SEED_ADMIN2_EMAIL")
		fi
		for admin_email in "${ADMIN_EMAILS[@]}"; do
			if DB_CHECK=$(
				kubectl exec -i -n "${PRODUCTION_NAMESPACE}" postgres-0 -- \
					sh -c "$seed_check_script" sh "$admin_email" 2>&1 <<'SQL'
		SELECT EXISTS (
			SELECT 1 FROM users
			WHERE email_hash = encode(digest(lower(btrim(:'email')), 'sha256'), 'hex')
		);
SQL
			); then
				if [[ "$DB_CHECK" == "t" ]]; then
					echo "Admin user ${admin_email} exists in database (idempotent check passed)"
				else
					echo "::error::seed-admin job failed and admin user ${admin_email} was not found in database" >&2
					SEED_STATUS=1
				fi
			else
				echo "::error::Could not verify whether admin user ${admin_email} exists: $DB_CHECK" >&2
				SEED_STATUS=1
			fi
		done
	fi
	echo "-> Cleaning up completed job..."
	kubectl delete job seed-admin -n "${PRODUCTION_NAMESPACE}" --ignore-not-found=true 2>&1 || true
	echo "Seed-admin step completed"
	return "$SEED_STATUS"
}

k8s_api_ready() {
	kubectl get --raw=/readyz --request-timeout=10s >/dev/null 2>&1 ||
		kubectl get --raw=/healthz --request-timeout=10s >/dev/null 2>&1
}

wait_for_k8s_api() {
	local timeout="${1:-300}" waited=0
	while ((waited < timeout)); do
		if k8s_api_ready; then
			return 0
		fi
		sleep 5
		waited=$((waited + 5))
	done
	return 1
}

wait_for_node_ready() {
	local timeout="${1:-300}"
	echo "Waiting for Kubernetes node readiness..."
	kubectl_retry kubectl wait --for=condition=Ready --timeout="${timeout}s" nodes --all
}

restart_k3s_if_unreachable() {
	if [[ -z "${VPS_HOST:-}" || -z "${VPS_USER:-}" ]]; then
		echo "::warning::k3s API is unreachable and VPS_HOST/VPS_USER are unset; cannot restart k3s"
		return 0
	fi
	echo "API not available, restarting k3s..."
	if ! ./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "sudo systemctl restart k3s"; then
		echo "::warning::Failed to restart k3s over SSH"
	fi
	sleep 30
}

is_transient_k8s_api_error() {
	grep -Eqi 'ServiceUnavailable|apiserver not ready|unable to handle the request|the server is currently unable|connection refused|connect: connection refused|TLS handshake timeout|i/o timeout|unexpected EOF|client connection lost|etcdserver: request timed out|too many requests|context deadline exceeded|resource quota evaluation timed out|Internal error occurred|InternalError|the server has asked for the client to provide credentials|storage is (re)?initializing' <<<"${1:-}"
}

deploy_profile() {
	local profile="${DEPLOY_PROFILE:-}"
	if [[ -z "$profile" ]]; then
		if [[ "${RUN_MODE:-}" == "recreate-cluster" ]]; then
			profile="conservative"
		else
			profile="default"
		fi
	fi
	printf '%s\n' "$profile"
}

is_conservative_deploy() {
	[[ "$(deploy_profile)" == "conservative" ]]
}

wait_for_k8s_api_stable() {
	local timeout="${1:-300}" stable_for="${2:-20}" poll="${3:-5}"
	local waited=0 stable=0
	while ((waited < timeout)); do
		if k8s_api_ready && kubectl get --raw=/readyz --request-timeout=10s >/dev/null 2>&1; then
			stable=$((stable + poll))
			if ((stable >= stable_for)); then
				echo "Kubernetes API stable for ${stable_for}s"
				return 0
			fi
		else
			if ((stable > 0)); then
				echo "::warning::Kubernetes API became unstable again; resetting stability window" >&2
			fi
			stable=0
		fi
		sleep "$poll"
		waited=$((waited + poll))
	done
	echo "::warning::Kubernetes API did not stay stable for ${stable_for}s within ${timeout}s" >&2
	return 1
}

ensure_k8s_api_ready() {
	local timeout="${1:-300}"
	if ! wait_for_k8s_api "$timeout"; then
		echo "::error::Kubernetes API is not ready after ${timeout}s" >&2
		return 1
	fi
}

ensure_k8s_api_stable() {
	local timeout="${1:-300}" stable_for="${2:-20}"
	ensure_k8s_api_ready "$timeout" || return 1
	if wait_for_k8s_api_stable "$timeout" "$stable_for" 5; then
		return 0
	fi
	if is_conservative_deploy; then
		echo "::error::Kubernetes API did not stabilize in conservative deploy profile" >&2
		return 1
	fi
	echo "::warning::Continuing despite API stability window not being fully satisfied" >&2
	return 0
}

kubectl_retry() {
	local max_attempts="${KUBECTL_RETRY_MAX_ATTEMPTS:-12}"
	local delay="${KUBECTL_RETRY_DELAY_SECONDS:-5}"
	local max_delay="${KUBECTL_RETRY_MAX_DELAY_SECONDS:-30}"
	local attempt=1 output status
	while true; do
		ensure_k8s_api_ready 300 || return 1
		if output=$("$@" 2>&1); then
			printf '%s\n' "$output"
			return 0
		fi
		status=$?
		if ! is_transient_k8s_api_error "$output"; then
			printf '%s\n' "$output" >&2
			return "$status"
		fi
		if ((attempt >= max_attempts)); then
			printf '%s\n' "$output" >&2
			echo "::error::kubectl command failed after ${max_attempts} transient API attempts: $*" >&2
			return "$status"
		fi
		echo "::warning::Transient k8s API error (attempt ${attempt}/${max_attempts}) for: $*" >&2
		printf '%s\n' "$output" >&2
		sleep "$delay"
		if ((delay < max_delay)); then
			delay=$((delay * 2))
			if ((delay > max_delay)); then
				delay="$max_delay"
			fi
		fi
		attempt=$((attempt + 1))
	done
}

kubectl_retry_quiet() {
	local max_attempts="${KUBECTL_RETRY_MAX_ATTEMPTS:-12}"
	local delay="${KUBECTL_RETRY_DELAY_SECONDS:-5}"
	local max_delay="${KUBECTL_RETRY_MAX_DELAY_SECONDS:-30}"
	local attempt=1 status
	while true; do
		ensure_k8s_api_ready 300 || return 1
		if "$@" >/dev/null 2>&1; then
			return 0
		fi
		status=$?
		if ((attempt >= max_attempts)); then
			echo "::error::kubectl command failed after ${max_attempts} attempts: $*" >&2
			return "$status"
		fi
		echo "::warning::kubectl command failed (attempt ${attempt}/${max_attempts}), retrying: $*" >&2
		sleep "$delay"
		if ((delay < max_delay)); then
			delay=$((delay * 2))
			if ((delay > max_delay)); then
				delay="$max_delay"
			fi
		fi
		attempt=$((attempt + 1))
	done
}

check_rollout() {
	local kind="$1" name="$2" namespace="$3" timeout="$4" output
	if output=$(kubectl rollout status "$kind/$name" -n "$namespace" --timeout="$timeout" 2>&1); then
		printf '%s\n' "$output"
		return 0
	fi
	printf '%s\n' "$output" >&2
	if is_transient_k8s_api_error "$output"; then
		echo "::warning::Transient apiserver error while checking $kind/$name" >&2
		return 2
	fi
	return 1
}

verify_deployment() {
	local attempt deploy status
	local max_attempts=3
	local deployments=(
		user-service biometric-service training-service gateway classifier
		ml-generator device-aggregator data-processor open-wearables open-wearables-frontend
	)

	echo "Verifying deployment..."
	for attempt in $(seq 1 "$max_attempts"); do
		echo "-> Verification attempt $attempt/$max_attempts"
		if ! wait_for_k8s_api 300; then
			echo "::warning::k3s API still unavailable after 5 minutes (attempt $attempt/$max_attempts)" >&2
			restart_k3s_if_unreachable
			continue
		fi

		local retry=0
		echo "Waiting for all application deployments to be ready..."
		for deploy in "${deployments[@]}"; do
			status=0
			local rollout_timeout=180s
			if [[ "$deploy" == "open-wearables" ]]; then
				rollout_timeout=30m
			fi
			check_rollout deployment "$deploy" "${PRODUCTION_NAMESPACE}" "$rollout_timeout" || status=$?
			if ((status == 2)); then
				retry=1
				break
			fi
			if ((status != 0)); then
				echo "::error::Deployment $deploy did not become ready" >&2
				kubectl get pods -n "${PRODUCTION_NAMESPACE}" -l "app=$deploy" -o wide >&2 || true
				kubectl describe deployment "$deploy" -n "${PRODUCTION_NAMESPACE}" >&2 || true
				return 1
			fi
		done
		if ((retry)); then
			sleep 15
			continue
		fi

		echo "All application deployments are ready"
		return 0
	done
	echo "::error::Deployment verification failed after $max_attempts attempts" >&2
	return 1
}

diagnose_unready_pods() {
	local namespace="$1"
	local pods pod phase ready container_names restart_status container restart_count state_summary

	echo "=== Resource status in namespace $namespace ==="
	kubectl get deploy,statefulset,job,pods -n "$namespace" -o wide 2>&1 || true
	pods=$(kubectl get pods -n "$namespace" -o jsonpath='{range .items[*]}{.metadata.name}{"\n"}{end}' 2>/dev/null || true)

	while IFS= read -r pod; do
		[[ -z "$pod" ]] && continue
		phase=$(kubectl get pod "$pod" -n "$namespace" -o jsonpath='{.status.phase}' 2>/dev/null || echo "Unknown")
		[[ "$phase" == "Succeeded" ]] && continue
		ready=$(kubectl get pod "$pod" -n "$namespace" -o jsonpath='{.status.conditions[?(@.type=="Ready")].status}' 2>/dev/null || echo "Unknown")
		if [[ "$ready" == "True" && "$phase" != "Failed" ]]; then
			continue
		fi

		echo "=== Pod diagnostics: $namespace/$pod (phase=$phase, ready=$ready) ==="
		kubectl describe pod "$pod" -n "$namespace" 2>&1 || true
		container_names=$(kubectl get pod "$pod" -n "$namespace" -o jsonpath='{range .spec.initContainers[*]}{.name}{"\n"}{end}{range .spec.containers[*]}{.name}{"\n"}{end}' 2>/dev/null || true)
		restart_status=$(kubectl get pod "$pod" -n "$namespace" -o jsonpath='{range .status.initContainerStatuses[*]}{.name}={.restartCount}{"\n"}{end}{range .status.containerStatuses[*]}{.name}={.restartCount}{"\n"}{end}' 2>/dev/null || true)
		state_summary=$(kubectl get pod "$pod" -n "$namespace" -o jsonpath='{range .status.initContainerStatuses[*]}init/{.name}: waiting={.state.waiting.reason} terminated={.state.terminated.reason} last={.lastState.terminated.reason} exit={.lastState.terminated.exitCode} message={.lastState.terminated.message} restarts={.restartCount}{"\n"}{end}{range .status.containerStatuses[*]}{.name}: waiting={.state.waiting.reason} terminated={.state.terminated.reason} last={.lastState.terminated.reason} exit={.lastState.terminated.exitCode} message={.lastState.terminated.message} restarts={.restartCount}{"\n"}{end}' 2>/dev/null || true)
		echo "--- Container states ---"
		if [[ -n "$state_summary" ]]; then
			printf '%s\n' "$state_summary"
		else
			echo "No container status has been reported yet"
		fi
		while IFS= read -r container; do
			[[ -z "$container" ]] && continue
			echo "--- Current logs: $container ---"
			kubectl logs "$pod" -n "$namespace" -c "$container" --timestamps --tail=150 2>&1 || true
			restart_count=$(printf '%s\n' "$restart_status" | awk -F= -v name="$container" '$1 == name {print $2; exit}')
			if [[ "$restart_count" =~ ^[0-9]+$ ]] && ((restart_count > 0)); then
				echo "--- Previous logs: $container (restart count: $restart_count) ---"
				kubectl logs "$pod" -n "$namespace" -c "$container" --previous --timestamps --tail=150 2>&1 || true
			fi
		done <<<"$container_names"
		echo "--- Pod events ---"
		kubectl get events -n "$namespace" --field-selector "involvedObject.name=$pod" --sort-by=.lastTimestamp 2>&1 || true
	done <<<"$pods"

	echo "=== Recent events in namespace $namespace ==="
	kubectl get events -n "$namespace" --sort-by=.lastTimestamp 2>&1 | tail -50 || true
}

run_open_wearables_db_job() {
	local namespace="$PRODUCTION_NAMESPACE"
	local job="create-open-wearables-db"
	local manifest="configs/k8s/base/jobs/create-open-wearables-db.yaml"
	local attempt

	echo "Preparing Open Wearables database job..."
	ensure_k8s_api_stable 300 15 || return 1

	echo "Deleting previous Open Wearables DB job if present..."
	kubectl_retry kubectl delete job "$job" -n "$namespace" --ignore-not-found=true --wait=true --request-timeout=60s || true

	ensure_k8s_api_stable 300 10 || return 1
	echo "Applying Open Wearables DB job manifest..."
	kubectl_retry kubectl apply -f "$manifest" -n "$namespace" --request-timeout=60s || return 1

	echo "Waiting for Open Wearables database job object to be visible..."
	for attempt in {1..30}; do
		if kubectl get job "$job" -n "$namespace" --request-timeout=20s >/dev/null 2>&1; then
			break
		fi
		if ((attempt == 30)); then
			echo "::error::$job was not visible in API after apply" >&2
			return 1
		fi
		sleep 2
	done

	echo "Waiting for Open Wearables database job..."
	for attempt in {1..90}; do
		local job_conditions
		job_conditions=$(kubectl get job "$job" -n "$namespace" --request-timeout=20s -o jsonpath='{range .status.conditions[*]}{.type}={.status}{"\n"}{end}' 2>&1) || {
			if is_transient_k8s_api_error "$job_conditions"; then
				echo "::warning::Transient API error while polling $job: $job_conditions" >&2
				ensure_k8s_api_stable 300 10 || true
				sleep 5
				continue
			fi
			echo "::warning::Unable to read $job status: $job_conditions" >&2
			sleep 5
			continue
		}
		if grep -q '^Complete=True$' <<<"$job_conditions"; then
			echo "Open Wearables database job completed"
			kubectl logs "job/$job" -n "$namespace" --all-containers --timestamps --tail=100 2>&1 || true
			return 0
		fi
		if grep -q '^Failed=True$' <<<"$job_conditions"; then
			echo "::error::Open Wearables database job failed; collecting diagnostics" >&2
			diagnose_job "$namespace" "$job"
			return 1
		fi
		if ((attempt % 6 == 0)); then
			echo "  [$(date +%H:%M:%S)] $job still active after $((attempt * 5)) seconds"
		fi
		sleep 5
	done

	echo "::error::Timed out waiting for $job completion" >&2
	diagnose_job "$namespace" "$job"
	return 1
}

open_wearables_has_revision_drift() {
	local logs
	logs=$(kubectl logs -n "${PRODUCTION_NAMESPACE}" -l app=open-wearables --all-containers --tail=200 2>/dev/null || true)
	grep -q "Can't locate revision identified by" <<<"$logs"
}

reset_open_wearables_database() {
	ensure_k8s_api_stable 300 10 || return 1
	kubectl wait --for=condition=Ready pod -l app=postgres -n "${PRODUCTION_NAMESPACE}" --timeout=120s 2>/dev/null || true
	kubectl_retry kubectl delete job reset-open-wearables-db -n "${PRODUCTION_NAMESPACE}" --ignore-not-found=true --wait=true --request-timeout=60s || return 1
	kubectl_retry kubectl apply -f configs/k8s/base/jobs/reset-open-wearables-db.yaml -n "${PRODUCTION_NAMESPACE}" --request-timeout=60s || return 1
	if ! kubectl wait --for=condition=complete job/reset-open-wearables-db -n "${PRODUCTION_NAMESPACE}" --timeout=240s; then
		echo "::error::Failed to reset Open Wearables database; collecting diagnostics" >&2
		diagnose_job "${PRODUCTION_NAMESPACE}" reset-open-wearables-db
		return 1
	fi
	kubectl logs job/reset-open-wearables-db -n "${PRODUCTION_NAMESPACE}" --all-containers --timestamps --tail=100 2>&1 || true
	kubectl_retry kubectl delete job reset-open-wearables-db -n "${PRODUCTION_NAMESPACE}" --ignore-not-found=true --request-timeout=30s 2>&1 || true
}

heal_open_wearables_drift() {
	echo "::warning::Open Wearables database has an alembic revision unknown to the pinned image; recreating the database" >&2
	reset_open_wearables_database || return 1
	run_open_wearables_db_job || return 1
	kubectl_retry kubectl rollout restart deployment/open-wearables -n "${PRODUCTION_NAMESPACE}" --request-timeout=30s
	return 0
}

deploy_open_wearables() {
	echo "=== Deploying Open Wearables ==="
	ensure_k8s_api_stable 300 15 || return 1
	if is_conservative_deploy; then
		echo "Conservative deploy: bringing Open Wearables online after core services..."
		scale_open_wearables_deployments 1 || return 1
		sleep 10
	fi
	run_open_wearables_db_job || return 1
	echo "Waiting for Open Wearables deployments to be ready..."
	local healed=1 ready
	for _ in {1..12}; do
		ready=$(kubectl get deployment open-wearables -n "${PRODUCTION_NAMESPACE}" --request-timeout=20s -o jsonpath='{.status.readyReplicas}' 2>/dev/null || true)
		if [[ "${ready:-0}" -ge 1 ]]; then
			break
		fi
		if open_wearables_has_revision_drift; then
			if ! heal_open_wearables_drift; then
				diagnose_unready_pods "${PRODUCTION_NAMESPACE}"
				return 1
			fi
			healed=0
			break
		fi
		sleep 10
	done
	if ! kubectl_retry kubectl rollout status deployment/open-wearables -n "${PRODUCTION_NAMESPACE}" --timeout=30m; then
		if [[ "$healed" -ne 0 ]] && open_wearables_has_revision_drift && heal_open_wearables_drift; then
			if ! kubectl_retry kubectl rollout status deployment/open-wearables -n "${PRODUCTION_NAMESPACE}" --timeout=30m; then
				echo "::error::Open Wearables backend not ready after database reset; collecting pod diagnostics" >&2
				diagnose_unready_pods "${PRODUCTION_NAMESPACE}"
				return 1
			fi
		else
			echo "::error::Open Wearables backend not ready; collecting pod diagnostics" >&2
			diagnose_unready_pods "${PRODUCTION_NAMESPACE}"
			return 1
		fi
	fi
	if ! kubectl_retry kubectl rollout status deployment/open-wearables-frontend -n "${PRODUCTION_NAMESPACE}" --timeout=600s; then
		echo "::error::Open Wearables frontend not ready; collecting pod diagnostics" >&2
		diagnose_unready_pods "${PRODUCTION_NAMESPACE}"
		return 1
	fi
	echo "Open Wearables deployed"
}

collect_cluster_diagnostics() {
	local namespace="$PRODUCTION_NAMESPACE"
	local workload logs dns_errors

	echo "::group::Kubernetes nodes and CoreDNS"
	kubectl get nodes -o wide 2>&1 || true
	kubectl -n kube-system get pods -o wide 2>&1 || true
	kubectl -n kube-system get pods -l k8s-app=kube-dns -o wide 2>&1 || true
	kubectl -n kube-system describe pods -l k8s-app=kube-dns 2>&1 || true
	kubectl -n kube-system get service kube-dns -o yaml 2>&1 || true
	kubectl -n kube-system get endpointslices.discovery.k8s.io \
		-l kubernetes.io/service-name=kube-dns -o wide 2>&1 || true
	kubectl -n kube-system get configmap coredns -o yaml 2>&1 || true
	echo "--- CoreDNS current logs (last 30 minutes) ---"
	kubectl -n kube-system logs -l k8s-app=kube-dns --all-containers=true \
		--prefix --timestamps --since=30m --tail=200 2>&1 || true
	echo "--- CoreDNS previous-container logs ---"
	kubectl -n kube-system logs -l k8s-app=kube-dns --all-containers=true \
		--prefix --timestamps --previous --tail=200 2>&1 || true
	kubectl -n kube-system get events --field-selector=type=Warning \
		--sort-by=.metadata.creationTimestamp 2>&1 | tail -n 100 || true
	echo "$GH_GROUP_END"

	echo "::group::Postgres service DNS resolution"
	kubectl get endpointslice -n "$namespace" \
		-l kubernetes.io/service-name=postgres-service -o wide 2>&1 || true
	kubectl run dns-check-"$(date +%s)" --rm -i --restart=Never \
		-n "$namespace" --image=docker.io/rancher/mirrored-library-busybox:1.37.0 \
		--override-type=merge \
		--overrides='{"metadata":{"labels":{"app":"migrate-db"}},"spec":{"securityContext":{"runAsNonRoot":true,"runAsUser":65534,"runAsGroup":65534,"seccompProfile":{"type":"RuntimeDefault"}},"containers":[{"name":"dns-check","image":"docker.io/rancher/mirrored-library-busybox:1.37.0","command":["nslookup","postgres-service.'"$namespace"'.svc.cluster.local"],"securityContext":{"allowPrivilegeEscalation":false,"runAsNonRoot":true,"runAsUser":65534,"runAsGroup":65534,"capabilities":{"drop":["ALL"]},"seccompProfile":{"type":"RuntimeDefault"}}}]}}' \
		2>&1 || true
	echo "$GH_GROUP_END"

	echo "::group::cert-manager and ACME resources"
	kubectl -n cert-manager get pods,deployments,services -o wide 2>&1 || true
	kubectl -n cert-manager get endpointslice -o wide 2>&1 || true
	kubectl get certificates,certificaterequests,orders,challenges -A -o wide 2>&1 || true
	echo "--- cert-manager controller logs (last 30 minutes) ---"
	kubectl -n cert-manager logs deployment/cert-manager --all-containers=true \
		--prefix --timestamps --since=30m --tail=200 2>&1 || true
	kubectl -n cert-manager get events --field-selector=type=Warning \
		--sort-by=.metadata.creationTimestamp 2>&1 | tail -n 100 || true
	echo "$GH_GROUP_END"

	echo "::group::Recent application DNS errors"
	kubectl -n "$namespace" get pods -o wide 2>&1 || true
	for workload in user-service training-service biometric-service gateway device-aggregator classifier; do
		echo "--- DNS-related log lines: deployment/$workload (current, last 30 minutes) ---"
		logs=$(kubectl -n "$namespace" logs "deployment/$workload" \
			--all-containers=true --prefix --timestamps --since=30m --tail=500 2>&1 || true)
		dns_errors=$(printf '%s\n' "$logs" |
			grep -Ei '(^|[^[[:alpha:]]])(dns|lookup|no such host|connection refused|i/o timeout|temporary failure in name resolution)([^[[:alpha:]]]|$)|:53' ||
			true)
		if [[ -n "$dns_errors" ]]; then
			printf '%s\n' "$dns_errors"
		else
			echo "No DNS-related errors found in available current logs."
		fi

		echo "--- DNS-related log lines: deployment/$workload (previous container) ---"
		logs=$(kubectl -n "$namespace" logs "deployment/$workload" \
			--all-containers=true --prefix --timestamps --previous --tail=500 2>&1 || true)
		dns_errors=$(printf '%s\n' "$logs" |
			grep -Ei '(^|[^[[:alpha:]]])(dns|lookup|no such host|connection refused|i/o timeout|temporary failure in name resolution)([^[[:alpha:]]]|$)|:53' ||
			true)
		if [[ -n "$dns_errors" ]]; then
			printf '%s\n' "$dns_errors"
		else
			echo "No DNS-related errors found in available previous-container logs."
		fi
	done
	echo "$GH_GROUP_END"
}

collect_vps_diagnostics() {
	local remote_command

	if [[ -z "${VPS_HOST:-}" || -z "${VPS_USER:-}" ]]; then
		echo "::warning::Skipping VPS diagnostics because VPS_HOST or VPS_USER is unavailable"
		return 0
	fi

	remote_command=$(
		cat <<'REMOTE'
echo '=== k3s service state ==='
sudo systemctl show k3s --property=ActiveState,SubState,MainPID --no-pager 2>&1 || true
echo '=== k3s version ==='
sudo k3s --version 2>&1 || true
echo '=== k3s restart and OOM evidence ==='
sudo systemctl show k3s --property=NRestarts,ExecMainStartTimestamp,MemoryCurrent,MemoryMax --no-pager 2>&1 || true
sudo journalctl -u k3s --since '6 hours ago' -n 20000 --no-pager 2>&1 |
	grep -Ei 'killed process|out of memory|oom|panic|restarting' | tail -n 30 || true
echo '=== ACTUAL apiserver panic cause (not the WithPanicRecovery handler) ==='
sudo journalctl -u k3s --since '6 hours ago' -n 20000 --no-pager 2>&1 |
	grep -Ei -B15 -A2 'WithPanicRecovery|panic serving|http: panic|runtime error:|fatal error:|concurrent map|nil pointer|invalid memory|apiserver.*(killed|crash|fatal)' |
	grep -v 'WithPanicRecovery' | tail -n 60 || true
echo '=== Raw panic/fatal lines (user-requested) ==='
sudo journalctl -u k3s --since '30 min ago' -n 10000 --no-pager 2>&1 |
	grep -i 'panic\|fatal\|runtime error' | head -n 20 || true
echo '=== Node memory pressure ==='
free -h 2>&1 || true
cat /proc/pressure/memory 2>&1 || true
dmesg 2>/dev/null | grep -Ei 'killed process|out of memory|oom' | tail -n 20 || true
echo '=== VPS resolver configuration ==='
cat /etc/resolv.conf 2>&1 || true
echo '=== K3s pod resolver configuration ==='
cat /etc/rancher/k3s/resolv.conf 2>&1 || true
echo '=== DNS lookups from the VPS ==='
for domain in ghcr.io registry-1.docker.io acme-v02.api.letsencrypt.org; do
	echo "--- $domain ---"
	getent ahostsv4 "$domain" 2>&1 | head -n 5 || true
done
echo '=== Recent k3s networking and DNS messages ==='
sudo journalctl -u k3s --since '30 minutes ago' --no-pager -n 500 2>&1 |
	grep -Ei 'coredns|dns|cni|flannel|kube-proxy|iptables|nft|network|no route|refused|timeout' |
	tail -n 200 || true
REMOTE
	)

	echo "::group::VPS k3s, resolver, and containerd diagnostics"
	local diag_file diag_status=0
	diag_file=$(mktemp)
	if ! SSH_RETRY_MAX_ATTEMPTS=2 SSH_RETRY_TIMEOUT=180 SSH_RETRY_DELAY_SECONDS=5 \
		bash scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "$remote_command" >"$diag_file" 2>&1; then
		diag_status=1
	fi
	cat "$diag_file"
	if [[ "$diag_status" -ne 0 ]]; then
		if grep -q '^===' "$diag_file"; then
			echo "VPS diagnostics collected partially (SSH command timed out or was interrupted)"
		else
			echo "::warning::Could not collect VPS diagnostics over SSH"
		fi
	fi
	rm -f "$diag_file"
	echo "$GH_GROUP_END"
}

debug_pod_status() {
	if ! wait_for_k8s_api 150; then
		restart_k3s_if_unreachable
		wait_for_k8s_api 120 || true
	fi
	diagnose_unready_pods "${PRODUCTION_NAMESPACE}"
	collect_cluster_diagnostics
	collect_vps_diagnostics
}

unhealthy_monitoring_pods() {
	local ns="$1"
	local pods_json
	if ! pods_json=$(kubectl get pods -n "$ns" -o json 2>/dev/null); then
		echo "Unable to list pods in $ns"
		return 0
	fi
	printf '%s' "$pods_json" | jq -r '
		.items[]
		| select((.metadata.ownerReferences[0].kind // "") != "Job")
		| select(.status.phase != "Succeeded")
		| select(
			.status.phase != "Running"
			or ((.status.containerStatuses // []) | length == 0)
			or ([(.status.containerStatuses // [])[] | select(.ready != true)] | length > 0)
		)
		| .metadata.name + " phase=" + (.status.phase // "Unknown")
			+ " ready=" + ([ (.status.containerStatuses // [])[] | (if .ready then "true" else "false" end) ] | join(","))
			+ " job=" + (.metadata.ownerReferences[0].kind // "None")
	' || true
}

check_logs() {
	echo "Waiting for pods to stabilize..."
	if ! wait_for_k8s_api 120; then
		echo "::warning::k3s API unavailable; skipping readiness assertions" >&2
		return 0
	fi
	sleep 30
	echo "Checking pod status..."
	kubectl get pods -n "${PRODUCTION_NAMESPACE}" -o wide
	echo "Checking logs for critical errors..." >&2
	ERROR_FOUND=0
	UNREADY_FOUND=0
	for dep in user-service training-service rabbitmq gateway; do
		echo "=== Logs for $dep ==="
		if [[ "$dep" == "rabbitmq" ]]; then
			LOGS=$(kubectl logs statefulset/rabbitmq -n "${PRODUCTION_NAMESPACE}" --tail=50 2>&1 || echo "Failed to get logs") >&2
		else
			LOGS=$(kubectl logs deployment/$dep -n "${PRODUCTION_NAMESPACE}" --tail=50 2>&1 || echo "Failed to get logs") >&2
		fi
		echo "$LOGS"
		if grep -qE "too many colons|deprecated environment variables|RABBITMQ_DEFAULT_PASS_FILE|RABBITMQ_DEFAULT_USER_FILE|RABBITMQ_VM_MEMORY_HIGH_WATERMARK|Failed to listen" <<<"$LOGS"; then
			echo "::warning::Found critical error in $dep logs" >&2
			ERROR_FOUND=1
		fi
	done
	for app in user-service training-service biometric-service gateway device-aggregator classifier valkey ml-generator open-wearables open-wearables-frontend; do
		READY_PODS=$(kubectl get pods -l "app=$app" -n "${PRODUCTION_NAMESPACE}" -o jsonpath='{range .items[*]}{.status.conditions[?(@.type=="Ready")].status}{"\n"}{end}' 2>/dev/null | grep -c '^True$' || true)
		if [[ "$READY_PODS" -eq 0 ]]; then
			echo "::warning::No Ready pod found for $app"
			ERROR_FOUND=1
			UNREADY_FOUND=1
		fi
	done
	if [[ $ERROR_FOUND -eq 1 ]]; then
		echo "::warning::Critical errors detected during readiness checks" >&2
	else
		echo "No critical errors found, all services are healthy" >&2
	fi
	local ns="monitoring"
	local bad_pods="" waited=0
	while true; do
		bad_pods=$(unhealthy_monitoring_pods "$ns")
		if [[ -z "$bad_pods" || "$waited" -ge 120 ]]; then
			break
		fi
		echo "Waiting for monitoring pods to become ready (${waited}s/120s)..." >&2
		sleep 10
		waited=$((waited + 10))
	done
	if [[ -n "$bad_pods" ]]; then
		echo "::warning::Unhealthy pods in $ns:" >&2
		echo "$bad_pods" >&2
		ERROR_FOUND=1
	fi
	if [[ "$UNREADY_FOUND" -eq 1 ]]; then
		echo "::error::Production services are not Ready; stopping deployment before external tests" >&2
		return 1
	fi
}

disable_observability() {
	log_info "Disabling observability stack during conservative deploy"
	ensure_k8s_api_ready 300 || return 0
	local -a deployments=(prometheus grafana opentelemetry-collector alertmanager jaeger oncall-bot loki)
	local attempt dep failed
	for attempt in 1 2 3; do
		failed=0
		for dep in "${deployments[@]}"; do
			if ! kubectl -n monitoring scale deployment/"$dep" --replicas=0 --request-timeout=30s; then
				echo "::warning::Failed to scale down deployment/$dep (attempt $attempt/3)" >&2
				failed=1
			fi
		done
		if [[ "$failed" -eq 0 ]]; then
			echo "Observability stack scaled down (non-fatal)"
			return 0
		fi
		echo "Observability scale-down attempt $attempt/3 failed, retrying..." >&2
		sleep 5
	done
	echo "::warning::Could not scale down observability stack" >&2
}

enable_observability() {
	if [[ "${ENABLE_OBSERVABILITY:-true}" == "false" ]]; then
		log_info "Observability disabled by ENABLE_OBSERVABILITY=false"
		return 0
	fi
	log_info "Enabling observability stack"
	ensure_k8s_api_ready 300 || return 0
	local -a deployments=(prometheus grafana opentelemetry-collector alertmanager jaeger oncall-bot loki)
	local attempt dep failed
	for attempt in 1 2 3; do
		failed=0
		for dep in "${deployments[@]}"; do
			if ! kubectl -n monitoring scale deployment/"$dep" --replicas=1 --request-timeout=30s; then
				echo "::warning::Failed to scale up deployment/$dep (attempt $attempt/3)" >&2
				failed=1
			fi
		done
		if [[ "$failed" -eq 0 ]]; then
			break
		fi
		echo "Observability scale attempt $attempt/3 failed, retrying..." >&2
		sleep 5
	done
	if [[ "$failed" -ne 0 ]]; then
		echo "::warning::Could not scale up observability stack" >&2
	fi
	for dep in prometheus alertmanager opentelemetry-collector grafana loki oncall-bot; do
		kubectl -n monitoring rollout restart deployment/"$dep" ||
			echo "::warning::rollout restart failed for deployment/$dep" >&2
	done
	kubectl -n monitoring rollout restart daemonset/promtail ||
		echo "::warning::rollout restart failed for daemonset/promtail" >&2
	local -a rollout_deployments=(loki opentelemetry-collector prometheus alertmanager grafana oncall-bot jaeger)
	for dep in "${rollout_deployments[@]}"; do
		local rollout_timeout=180
		if [[ "$dep" == "grafana" ]]; then
			rollout_timeout=300
		fi
		kubectl -n monitoring rollout status deployment/"$dep" --timeout="${rollout_timeout}s" ||
			echo "::warning::${dep} rollout status inconclusive" >&2
	done
	kubectl -n monitoring rollout status daemonset/promtail --timeout=180s ||
		echo "::warning::promtail rollout status inconclusive" >&2
	echo "Observability stack scaled up (non-fatal)"
}

restart_postgres() {
	local namespace="$PRODUCTION_NAMESPACE"
	local ssh_target="${VPS_USER}@${VPS_HOST}"
	local ssh_opts=(-p "${VPS_PORT:-22}" -o BatchMode=yes -o ConnectTimeout=30 -o ServerAliveInterval=15 -o ServerAliveCountMax=8)

	ensure_k8s_api_stable 300 10 || return 1
	echo "Restarting PostgreSQL StatefulSet to apply new ConfigMap..."
	printf 'sudo k3s kubectl -n %q rollout restart statefulset postgres\n' "$namespace" |
		ssh "${ssh_opts[@]}" "$ssh_target" 'bash -s'

	echo "Waiting for PostgreSQL to be ready..."
	if ! printf 'sudo k3s kubectl -n %q rollout status statefulset postgres --timeout=600s\n' "$namespace" |
		ssh "${ssh_opts[@]}" "$ssh_target" 'bash -s'; then
		echo "::error::Postgres rollout did not complete within 600s" >&2
		printf 'sudo k3s kubectl -n %q get pods -o wide\nsudo k3s kubectl -n %q describe pod postgres-0\nsudo k3s kubectl -n %q logs postgres-0 --tail=100\nsudo k3s kubectl -n %q get events --sort-by=.lastTimestamp | tail -30\n' \
			"$namespace" "$namespace" "$namespace" "$namespace" |
			ssh "${ssh_opts[@]}" "$ssh_target" 'bash -s' || true
		return 1
	fi

	echo "Waiting for PostgreSQL to be ready!"
}
