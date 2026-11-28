#!/bin/bash
echo "-> Checking ADR files..."
ADR_COUNT=$(find docs/adr -name "*.md" | wc -l)
echo "Found $ADR_COUNT ADR files"
for adr in docs/adr/*.md; do
  if [[ -f "$adr" ]]; then
    BASENAME=$(basename "$adr")
    if [[ ! "$BASENAME" =~ ^[[0-9]]{4}- ]]; then
      echo "⚠️  ADR file missing numeric prefix: $adr"
    fi
  fi
done
echo "✅ ADR consistency check complete"
