#!/bin/bash
echo "-> Checking GitHub Actions references are SHA-pinned..."

shopt -s nullglob
workflow_files=(.github/workflows/*.yml)

FAIL=0
declare -A warned_actions

for wf in "${workflow_files[[@]]}"; do
  echo "  Scanning $wf..."

  if grep -nE 'uses:\s+.+@(v\d|latest|master|main|develop)\b' "$wf" > /tmp/mutable_refs.txt 2>/dev/null; then
    echo "❌ FAIL: Found mutable tag references in $wf:"
    sed 's/^/    /' /tmp/mutable_refs.txt
    FAIL=1
  fi

  while IFS= read -r line; do
    if [[ $line =~ uses:\ ([[^@]]+)@([[0-9a-f]]{40}) ]]; then
      repo="${BASH_REMATCH[[1]]}"
      sha="${BASH_REMATCH[[2]]}"
      key="${repo}@${sha}"

      if [[ -z "${warned_actions[[$key]]+x}" ]]; then
        warned_actions[[$key]]=1

        tag_version=$(echo "$line" | grep -oP '# originally: \K.+' | head -1)

        if [[ -n "$tag_version" ]]; then
          tag_sha=$(git ls-remote --tags "https://github.com/$repo.git" "refs/tags/$tag_version" 2>/dev/null | grep -v '\^{}' | head -1 | awk '{print $1}')

          if [[ -n "$tag_sha" ]] && [[ "$sha" != "$tag_sha" ]]; then
            echo "⚠️  WARNING: $wf uses $repo@$sha but tag $tag_version HEAD is now $tag_sha"
            echo "    The pinned SHA no longer matches the tag. The tag may have been moved (supply-chain risk). Update the SHA if this is a legitimate new release."
          fi
        fi
      fi
    fi
  done < <(grep -E 'uses:\ .+@[[0-9a-f]]{40}' "$wf")
done

if [[ "$FAIL" -eq 1 ]]; then
  echo ""
  echo "❌ FAIL: GitHub Actions are not fully SHA-pinned."
  echo "   Pin each 'uses:' reference to a full 40-character commit SHA."
  exit 1
fi

echo "✅ All GitHub Actions are SHA-pinned and consistent"
