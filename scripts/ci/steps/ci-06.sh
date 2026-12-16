#!/bin/bash
kubectl -n monitoring rollout restart deployment/oncall-bot || true
kubectl -n monitoring rollout restart deployment/opentelemetry-collector || true
