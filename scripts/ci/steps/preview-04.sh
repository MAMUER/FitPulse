#!/bin/bash
source "$(dirname "${BASH_SOURCE[0]}")/../lib/utils.sh"

SHA=$(short_sha)
IMAGE_TAG="pr-${PR_NUMBER}-${SHA}"
NAMESPACE="fitness-platform-preview-${PR_NUMBER}"

cd configs/k8s/base || exit 1
for svc in gateway user-service biometric-service training-service classifier device-aggregator data-processor; do
	kustomize edit set image "ghcr.io/mamuer/project/$svc=ghcr.io/mamuer/project/$svc:${IMAGE_TAG}" || true
done

kustomize build . >/tmp/preview-manifests.yaml
sed "s/namespace: fitness-platform-production/namespace: ${NAMESPACE}/g" /tmp/preview-manifests.yaml | kubectl apply --validate=false -f -
