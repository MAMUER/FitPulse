#!/bin/bash
echo "-> Checking for broken markdown links..."
BROKEN_LINKS=$(find docs -name "*.md" -exec grep -Hn "\[[.*\]](" {} \; 2>/dev/null \
  | grep -v "http" \
  | grep -v "mailto:" \
  | grep -vE '\./|\.\./' \
  | head -20 || true)
if [[ -n "$BROKEN_LINKS" ]]; then
  echo "⚠️  Found suspicious markdown links (verify manually):"
  echo "$BROKEN_LINKS"
else
  echo "✅ No obvious broken relative markdown links found"
fi
