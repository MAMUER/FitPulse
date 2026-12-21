#!/bin/bash
set -euo pipefail

EMAIL="${CI_TEST_EMAIL:-apitest-$(shuf -i 1000-9999 -n 1)@example.com}"

confirm_test_email_sql() {
	local email="$1"
	# shellcheck disable=SC2016
	# $1 expands inside the remote sh invoked by kubectl exec,
	# not in the local shell that quotes the script.
	kubectl exec -i -n fitness-platform-production postgres-0 -- sh -c '
export PGPASSWORD="$(cat /etc/secrets/POSTGRES_PASSWORD)"
U="$(cat /etc/secrets/POSTGRES_USER)"
D="$(cat /etc/secrets/POSTGRES_DB)"
exec psql -U "$U" -d "$D" -v ON_ERROR_STOP=1 -v email="$1" -qAt
+' sh "$email" <<'EOSQL'
UPDATE users SET email_confirmed = TRUE, updated_at = NOW()
WHERE email_hash = encode(digest(lower(:'email'), 'sha256'), 'hex')
RETURNING 1;
EOSQL
}

confirm_test_email_sql "$EMAIL" || true
python scripts/api-test.py --base-url "$BASE_URL" --insecure --confirm-email --email "$EMAIL"
confirm_test_email_sql "$EMAIL" || true
