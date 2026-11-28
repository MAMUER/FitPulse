#!/bin/bash
run: |
  readonly YAML_GLOB="*.yaml" JSON_GLOB="*.json" DOCKERFILE="Dockerfile" DATASETS="datasets"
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

