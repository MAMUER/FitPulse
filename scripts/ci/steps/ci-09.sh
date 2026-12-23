#!/bin/bash
set -euo pipefail

EMAIL="${CI_TEST_EMAIL:-apitest-$(shuf -i 1000-9999 -n 1)@example.com}"

confirm_test_email_sql() {
	local email="$1"
	local pguser="${PGUSER:-fitness_admin}"
	local pgdb="${PGDATABASE:-fitness}"
	local pgpass="${PGPASSWORD:-fitpulse}"
	local pghost="${PGHOST:-localhost}"

	kubectl exec -i -n fitness-platform-production postgres-0 -- env \
		PGPASSWORD="$pgpass" \
		PGUSER="$pguser" \
		PGDATABASE="$pgdb" \
		PGHOST="$pghost" \
		psql -U "$pguser" -h "$pghost" -d "$pgdb" -v ON_ERROR_STOP=1 -v email="$email" -qAt <<'EOSQL'
UPDATE users SET email_confirmed = TRUE, updated_at = NOW()
WHERE email_hash = encode(digest(lower(:'email'), 'sha256'), 'hex')
RETURNING 1;
EOSQL
}

confirm_test_email_sql "$EMAIL" || true

if [[ -n "${BASE_URL:-}" ]]; then
    python scripts/api-test.py --base-url "$BASE_URL" --insecure --confirm-email --email "$EMAIL"
fi

confirm_test_email_sql "$EMAIL" || true
