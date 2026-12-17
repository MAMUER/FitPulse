#!/bin/bash
echo "-> Checking PostgreSQL version consistency across docs and code..."
DOC_PG=$(grep -oP 'postgres:\K[[0-9]]+' docs/ARCHITECTURE.md configs/k8s/base/deployments/postgres.yaml cmd/data-processor/data_processor_integration_test.go internal/testcontainers/containers.go 2>/dev/null | sort -u | head -1)
CODE_PG=$(grep -oP 'postgres:\K[[0-9]]+' configs/k8s/base/deployments/postgres.yaml cmd/data-processor/data_processor_integration_test.go internal/testcontainers/containers.go 2>/dev/null | sort -u | head -1)
if [[ -n "$DOC_PG" ]] && [[ -n "$CODE_PG" ]] && [[ "$DOC_PG" != "$CODE_PG" ]]; then
	echo "❌ PostgreSQL version mismatch: docs=$DOC_PG, code=$CODE_PG"
	exit 1
fi
echo "✅ PostgreSQL versions are consistent"

echo "-> Checking Valkey version consistency across docs and code..."
DOC_VALKEY=$(grep -oP 'valkey/valkey:\K[[0-9]]+' docs/ARCHITECTURE.md configs/k8s/base/deployments/valkey.yaml internal/testcontainers/containers.go docs/adr/0002-valkey-migration.md 2>/dev/null | sort -u | head -1)
CODE_VALKEY=$(grep -oP 'valkey/valkey:\K[[0-9]]+' configs/k8s/base/deployments/valkey.yaml internal/testcontainers/containers.go 2>/dev/null | sort -u | head -1)
if [[ -n "$DOC_VALKEY" ]] && [[ -n "$CODE_VALKEY" ]] && [[ "$DOC_VALKEY" != "$CODE_VALKEY" ]]; then
	echo "❌ Valkey version mismatch: docs=$DOC_VALKEY, code=$CODE_VALKEY"
	exit 1
fi
echo "✅ Valkey versions are consistent"

echo "-> Checking RabbitMQ version consistency across docs and code..."
DOC_RABBIT=$(grep -oP 'rabbitmq:\K[[0-9.]]+' docs/ARCHITECTURE.md configs/k8s/base/deployments/rabbitmq-statefulset.yaml cmd/data-processor/data_processor_integration_test.go internal/testcontainers/containers.go 2>/dev/null | sort -u | head -1)
CODE_RABBIT=$(grep -oP 'rabbitmq:\K[[0-9.]]+' configs/k8s/base/deployments/rabbitmq-statefulset.yaml cmd/data-processor/data_processor_integration_test.go internal/testcontainers/containers.go 2>/dev/null | sort -u | head -1)
if [[ -n "$DOC_RABBIT" ]] && [[ -n "$CODE_RABBIT" ]] && [[ "$DOC_RABBIT" != "$CODE_RABBIT" ]]; then
	echo "❌ RabbitMQ version mismatch: docs=$DOC_RABBIT, code=$CODE_RABBIT"
	exit 1
fi
echo "✅ RabbitMQ versions are consistent"

echo "-> Checking monitoring image version consistency (images.sh <-> manifests)..."
check_monitoring_image() {
	local name="$1" image_sh_var="$2" manifest_file="$3" manifest_pattern="$4"
	local image_sh_version manifest_version
	image_sh_version=$(grep -oP "${image_sh_var}=\"[^\"]*:\K[^\"]+" scripts/ci/lib/images.sh | head -1)
	manifest_version=$(grep -oP "$manifest_pattern" "$manifest_file" | head -1)
	if [[ -z "$image_sh_version" ]]; then
		echo "❌ ${name} version not found in scripts/ci/lib/images.sh (${image_sh_var})"
		exit 1
	fi
	if [[ -z "$manifest_version" ]]; then
		echo "❌ ${name} version not found in ${manifest_file}"
		exit 1
	fi
	if [[ "$image_sh_version" != "$manifest_version" ]]; then
		echo "❌ ${name} version mismatch: images.sh=$image_sh_version, manifest=$manifest_version ($manifest_file)"
		exit 1
	fi
	echo "✅ ${name} versions are consistent ($image_sh_version)"
}

check_monitoring_image "OTel Collector" "OTEL_COLLECTOR_IMAGE" "configs/k8s/base/monitoring/opentelemetry-collector.yaml" 'image:\s*(?:docker\.io/)?otel/opentelemetry-collector:\Kv?[0-9][0-9A-Za-z._-]+'
check_monitoring_image "Loki" "LOKI_IMAGE" "configs/k8s/base/monitoring/loki-deployment.yaml" 'image:\s*(?:docker\.io/)?grafana/loki:\Kv?[0-9][0-9A-Za-z._-]+'
check_monitoring_image "Promtail" "PROMTAIL_IMAGE" "configs/k8s/base/monitoring/promtail-daemonset.yaml" 'image:\s*(?:docker\.io/)?grafana/promtail:\Kv?[0-9][0-9A-Za-z._-]+'
check_monitoring_image "Grafana" "GRAFANA_IMAGE" "configs/k8s/base/monitoring/grafana-deployment.yaml" 'image:\s*(?:docker\.io/)?grafana/grafana:\Kv?[0-9][0-9A-Za-z._-]+'
check_monitoring_image "Prometheus" "PROMETHEUS_IMAGE" "configs/k8s/base/monitoring/prometheus-deployment.yaml" 'image:\s*(?:docker\.io/)?prom/prometheus:\Kv?[0-9][0-9A-Za-z._-]+'
check_monitoring_image "Alertmanager" "ALERTMANAGER_IMAGE" "configs/k8s/base/monitoring/alertmanager-deployment.yaml" 'image:\s*(?:docker\.io/)?prom/alertmanager:\Kv?[0-9][0-9A-Za-z._-]+'
check_monitoring_image "Jaeger" "JAEGER_IMAGE" "configs/k8s/base/monitoring/jaeger-deployment.yaml" 'image:\s*(?:docker\.io/)?jaegertracing/all-in-one:\Kv?[0-9][0-9A-Za-z._-]+'
