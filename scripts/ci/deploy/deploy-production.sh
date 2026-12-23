#!/usr/bin/env bash
set -euo pipefail

if [[ -n "${VPS_HOST:-}" ]]; then
	bash scripts/ci/lib/ci-helpers.sh add_vps_to_known_hosts
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
source "$SCRIPT_DIR/../lib/utils.sh"
source "$SCRIPT_DIR/../lib/secrets.sh"
source "$SCRIPT_DIR/../lib/images.sh"
source "$SCRIPT_DIR/../lib/k8s.sh"
source "$SCRIPT_DIR/../lib/network.sh"

deploy_all() {
	log_info "Starting production deployment (profile: $(deploy_profile))"
	ensure_service_account
	create_image_pull_secret
	create_secrets
	import_problem_images
	pre_pull_images
	setup_local_path_provisioner 2>/dev/null || true
	cleanup_traefik 2>/dev/null || true
	apply_manifests
	if ! is_conservative_deploy; then
		enable_observability
	fi
	restart_rabbitmq_pod
	wait_for_rabbitmq
	verify_postgres
	run_migrations
	run_seed_admin
	restart_app_deployments
	deploy_open_wearables
	verify_deployment
	log_info "Enabling observability after core verification"
	enable_observability
	check_logs 2>/dev/null || true
	log_info "Deployment completed successfully"
}

drop_fitness_db() {
	log_info "Dropping fitness database (recreate-cluster mode)..."
	local namespace="${PRODUCTION_NAMESPACE:-fitness-platform-production}"
	kubectl_retry kubectl exec -n "$namespace" postgres-0 -- \
		psql -U "${POSTGRES_USER:-fitness_admin}" -d postgres -c "DROP DATABASE IF EXISTS fitness;" ||
		{
			log_error "Failed to drop fitness database"
			return 1
		}
	log_info "Fitness database dropped"
}

main() {
	local cmd="${1:-all}"
	case "$cmd" in
	all) deploy_all ;;
	secrets) create_secrets ;;
	create_secrets) create_secrets ;;
	cleanup_disk) cleanup_disk ;;
	images) import_problem_images ;;
	import_problem_images) import_problem_images ;;
	update_image_tags) update_image_tags ;;
	pre_pull_images) pre_pull_images ;;
	pre_pull_public_images) pre_pull_public_images ;;
	manifests) apply_manifests ;;
	apply_manifests) apply_manifests ;;
	cleanup_cluster) cleanup_cluster_resources ;;
	migrations) run_migrations ;;
	run_migrations) run_migrations ;;
	drop_fitness_db) drop_fitness_db ;;
	verify) verify_deployment ;;
	verify_deployment) verify_deployment ;;
	ensure_service_account) ensure_service_account ;;
	create_image_pull_secret) create_image_pull_secret ;;
	wait_for_rabbitmq) wait_for_rabbitmq ;;
	verify_postgres) verify_postgres ;;
	restart_postgres) restart_postgres ;;
	enable_observability) enable_observability ;;
	run_seed_admin) run_seed_admin ;;
	restart_app_deployments) restart_app_deployments ;;
	check_logs) check_logs ;;
	debug_pod_status) debug_pod_status ;;
	deploy_open_wearables) deploy_open_wearables ;;
	*)
		log_error "Unknown command: $cmd"
		exit 1
		;;
	esac
}

main "$@"
