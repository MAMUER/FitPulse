#!/bin/bash
set -euo pipefail

EMAIL="${CI_TEST_EMAIL:-apitest-$(shuf -i 1000-9999 -n 1)@example.com}"

confirm_test_email_sql() {
	local email="$1"
	local pguser="${PGUSER:-postgres}"
	local pgdb="${PGDATABASE:-postgres}"
	local pgpass="${PGPASSWORD:-postgres}"

	kubectl exec -i -n fitness-platform-production postgres-0 -- env \
		PGPASSWORD="$pgpass" \
		PGUSER="$pguser" \
		PGDATABASE="$pgdb" \
		psql -U "$pguser" -d "$pgdb" -v ON_ERROR_STOP=1 -v email="$email" -qAt <<'EOSQL'
UPDATE users SET email_confirmed = TRUE, updated_at = NOW()
WHERE email_hash = encode(digest(lower(:'email'), 'sha256'), 'hex')
RETURNING 1;
EOSQL
}

confirm_test_email_sql "$EMAIL" || true
python scripts/api-test.py --base-url "$BASE_URL" --insecure --confirm-email --email "$EMAIL"
confirm_test_email_sql "$EMAIL" || true
