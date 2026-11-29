#!/bin/bash
NAMESPACE="fitness-platform-preview-${PR_NUMBER}"
kubectl wait --for=condition=ready pod -l app=gateway -n "${NAMESPACE}" --timeout=180s || true
kubectl get pods -n "${NAMESPACE}"
