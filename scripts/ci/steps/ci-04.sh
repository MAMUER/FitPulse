#!/bin/bash
set -euo pipefail
if docker manifest inspect "${{ matrix.image.ref }}" >/dev/null 2>&1; then
  echo "available=true" >> "$GITHUB_OUTPUT"
else
  echo "available=false" >> "$GITHUB_OUTPUT"
  echo "::warning::Образ ${{ matrix.image.ref }} не опубликован — Trivy-скан пропущен"
fi
