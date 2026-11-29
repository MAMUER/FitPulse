#!/bin/bash
PREVIEW_URL="https://pr-${PR_NUMBER}-fitpulse.tail6f5dca.ts.net"
gh pr comment "$PR_NUMBER_REF" --repo "$REPO" --body "🚀 Preview environment deployed: ${PREVIEW_URL}"
