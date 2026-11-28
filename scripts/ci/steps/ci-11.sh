#!/bin/bash
kubectl -n fitness-platform-production rollout status deployment/classifier --timeout=120s
kubectl -n fitness-platform-production rollout status deployment/ml-generator --timeout=300s
