#!/bin/bash
gh pr merge --auto --squash "$PR_URL" ||
  echo "::warning::Auto-merge is not enabled for this repository (enablePullRequestAutoMerge); skipping"
