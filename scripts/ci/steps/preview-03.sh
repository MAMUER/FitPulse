#!/bin/bash
NAMESPACE="fitness-platform-preview-${PR_NUMBER}"
kubectl create namespace "${NAMESPACE}" --dry-run=client -o yaml | kubectl apply --validate=false -f -
kubectl create secret docker-registry ghcr-pull-secret \
  --docker-server=ghcr.io \
  --docker-username="$GH_ACTOR" \
  --docker-password="$DOCKER_PASSWORD" \
  -n "${NAMESPACE}" \
  --dry-run=client -o yaml | kubectl apply --validate=false -f -
