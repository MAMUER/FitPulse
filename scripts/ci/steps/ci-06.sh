#!/bin/bash
kubectl -n elk rollout restart statefulset/elasticsearch || true
kubectl -n elk rollout restart deployment/logstash || true
kubectl -n elk rollout restart deployment/kibana || true
kubectl -n monitoring rollout restart deployment/oncall-bot || true
kubectl -n monitoring rollout restart deployment/opentelemetry-collector || true
kubectl -n elk rollout restart daemonset/fluent-bit || true
