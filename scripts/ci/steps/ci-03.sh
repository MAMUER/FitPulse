#!/bin/bash
set -euo pipefail
images=$(bash scripts/ci/build/build-push.sh list_deploy_images \
  | jq -R -s -c 'split("\n")
      | map(select(length > 0))
      | map({name: (split(":")[[0]] | split("/") | last), ref: .})')
echo "images=$images" >> "$GITHUB_OUTPUT"
echo "$images" | jq '.'
