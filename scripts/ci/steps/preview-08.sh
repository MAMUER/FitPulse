#!/bin/bash
NAMESPACE="fitness-platform-preview-${PR_NUMBER}"
kubectl delete namespace "${NAMESPACE}" --ignore-not-found=true --timeout=60s || true
