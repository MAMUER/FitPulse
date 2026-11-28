#!/bin/bash
set -euo pipefail
for deploy in user-service biometric-service training-service gateway \
              ml-generator open-wearables open-wearables-frontend; do
  kubectl -n fitness-platform-production rollout status "deployment/$deploy" --timeout=240s
done
