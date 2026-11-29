#!/bin/bash
set -euo pipefail
if docker manifest inspect "${MATRIX_IMAGE_REF}" >/dev/null 2>&1; then
	echo "available=true" >>"$GITHUB_OUTPUT"
else
	echo "available=false" >>"$GITHUB_OUTPUT"
	echo "::warning::Образ ${MATRIX_IMAGE_REF} не опубликован — Trivy-скан пропущен"
fi
