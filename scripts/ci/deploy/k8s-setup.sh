#!/bin/bash
set -euo pipefail
setup_local_path_provisioner() {
	./scripts/ssh-retry.sh scp configs/k8s/base/local-path-provisioner.yaml "${VPS_USER}@${VPS_HOST}:/tmp/local-path-provisioner.yaml"
	./scripts/ssh-retry.sh scp configs/k8s/scripts/fix-local-path.sh "${VPS_USER}@${VPS_HOST}:/tmp/fix-local-path.sh"
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" <<'EOF'
set -euo pipefail
echo 'Applying local-path-provisioner manifest and running strict smoke test...'
sudo chmod +x /tmp/fix-local-path.sh
sudo /tmp/fix-local-path.sh
echo '✅ local-path-provisioner is ready and PVC provisioning works'
EOF
}
fix_local_path_rbac() {
	./scripts/ssh-retry.sh scp configs/k8s/scripts/fix-local-path.sh "${VPS_USER}@${VPS_HOST}:/tmp/fix-local-path.sh"
	./scripts/ssh-retry.sh scp configs/k8s/base/local-path-provisioner.yaml "${VPS_USER}@${VPS_HOST}:/tmp/local-path-provisioner.yaml"
	./scripts/ssh-retry.sh scp configs/k8s/base/local-path-provisioner/smoke-test.yaml "${VPS_USER}@${VPS_HOST}:/tmp/smoke-test.yaml"
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "sudo chmod +x /tmp/fix-local-path.sh && sudo /tmp/fix-local-path.sh"
}
install_cert_manager() {
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" "mkdir -p /tmp/cert-manager"
	./scripts/ssh-retry.sh scp \
		configs/k8s/base/cert-manager/grpc-selfsigned-ca.yaml \
		configs/k8s/base/cert-manager/rabbitmq-cert.yaml \
		"${VPS_USER}@${VPS_HOST}:/tmp/cert-manager/"
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" <<'EOF'
set -euo pipefail
echo '-> Installing cert-manager CRDs and controller...'
curl -fsSL https://github.com/cert-manager/cert-manager/releases/download/v1.14.4/cert-manager.yaml | sudo k3s kubectl apply -f -
echo '-> Waiting for cert-manager pods to be ready...'
sudo k3s kubectl wait --namespace cert-manager --for=condition=ready pod -l app.kubernetes.io/instance=cert-manager --timeout=120s

echo '-> Waiting for cert-manager deployments to roll out...'
sudo k3s kubectl -n cert-manager rollout status deploy/cert-manager --timeout=120s
sudo k3s kubectl -n cert-manager rollout status deploy/cert-manager-cainjector --timeout=120s
sudo k3s kubectl -n cert-manager rollout status deploy/cert-manager-webhook --timeout=120s

echo '-> Waiting for cert-manager-webhook service endpoints...'
for i in $(seq 1 30); do
	endpoints=$(sudo k3s kubectl get endpoints cert-manager-webhook -n cert-manager \
		-o jsonpath='{.subsets[0].addresses}' 2>/dev/null || true)
	if [[ -n "$endpoints" ]]; then
		echo "✅ cert-manager-webhook endpoints ready"
		break
	fi
	[[ "$i" -eq 30 ]] && {
		echo "❌ cert-manager-webhook endpoints not ready after 60s"
		exit 1
	}
	sleep 2
done

echo '✅ cert-manager installed successfully'
echo '-> Creating Let'\''s Encrypt ClusterIssuers...'
sudo k3s kubectl apply -f /tmp/cert-manager/grpc-selfsigned-ca.yaml
sudo k3s kubectl apply -f /tmp/cert-manager/rabbitmq-cert.yaml
echo '✅ ClusterIssuers created'
echo '✅ Certificate configuration complete'
EOF
}

cleanup_traefik() {
	./scripts/ssh-retry.sh ssh "${VPS_USER}@${VPS_HOST}" <<'EOF'
set -euo pipefail
echo '-> Cleaning up Traefik from kube-system...'
sudo k3s kubectl -n kube-system delete deployment traefik --ignore-not-found=true || true
sudo k3s kubectl -n kube-system delete svc traefik --ignore-not-found=true || true
sudo k3s kubectl -n kube-system get pods,svc,deploy | grep -i traefik || echo 'Traefik already removed or not found'
echo '-> Removing stale DuckDNS Helm release + APIService (no longer used)...'
sudo k3s kubectl delete apiservice v1alpha1.acme.duckdns.org --ignore-not-found=true || true
sudo /usr/local/bin/helm uninstall cert-manager-webhook-duckdns -n cert-manager 2>/dev/null || true
echo '✅ Traefik + stale DuckDNS cleanup complete (non-fatal)'
EOF
}
main() {
	local cmd="${1:-all}"
	case "$cmd" in
	all)
		setup_local_path_provisioner
		fix_local_path_rbac
		install_cert_manager
		cleanup_traefik
		;;
	setup_local_path_provisioner) setup_local_path_provisioner ;;
	fix_local_path_rbac) fix_local_path_rbac ;;
	install_cert_manager) install_cert_manager ;;
	cleanup_traefik) cleanup_traefik ;;
	*)
		echo "Unknown function: $cmd"
		exit 1
		;;
	esac
}
main "$@"
