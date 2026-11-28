#!/bin/bash
SHA=$(git rev-parse --short HEAD)
IMAGE_TAG="pr-${PR_NUMBER}-${SHA}"

for service in gateway user-service biometric-service training-service classifier device-aggregator data-processor; do
  docker build -t "ghcr.io/mamuer/project/${service}:${IMAGE_TAG}" \
    --build-arg SERVICE_NAME=${service} \
    -f "cmd/${service}/Dockerfile" .
  docker push "ghcr.io/mamuer/project/${service}:${IMAGE_TAG}"
done
