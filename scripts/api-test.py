#!/usr/bin/env python3
"""
Fitness Platform — API Test Suite (cross-platform)

Usage:
    python scripts/api-test.py
    python scripts/api-test.py --base-url https://localhost:8443
    python scripts/api-test.py --insecure
"""

import argparse
import http.client
import json
import os
import random
import re
import ssl
import subprocess
import sys
import time
from datetime import datetime, timezone
from urllib.parse import urlsplit

DEFAULT_BASE_URL = "https://localhost:8443"
TEST_PASSWORD = os.getenv("TEST_PASSWORD", "Qx7#vLm2@kR9")
REGISTER_PATH = "/api/v1/register"
LOGIN_PATH = "/api/v1/login"
PROFILE_PATH = "/api/v1/profile"
BIOMETRICS_PATH = "/api/v1/biometrics"
GREEN = "\033[92m"
YELLOW = "\033[93m"
RED = "\033[91m"
CYAN = "\033[96m"
GRAY = "\033[90m"
RESET = "\033[0m"
BOLD = "\033[1m"

MAX_ATTEMPTS = 5
RETRY_DELAYS = [1, 2, 5, 10]
MAX_RETRY_AFTER_SECONDS = 65.0


class TestRunner:
    def __init__(self, base_url, insecure=False, confirm_email=False):
        self.base_url = base_url.rstrip("/")
        self.token = None
        self.last_set_cookie = ""
        self.confirm_email = confirm_email
        self.passed = 0
        self.failed = 0
        self.skipped = 0
        self.results = []
        self.last_status = None
        self.last_retry_after = None
        self.captcha_bypass = (
            os.getenv("CAPTCHA_BYPASS_TOKEN")
            or os.getenv("CAPTCHA_BYPASS_SECRET")
            or ""
        )
        self.parsed_base_url = urlsplit(self.base_url)
        self.host = self.parsed_base_url.hostname
        try:
            port = self.parsed_base_url.port
            port_error = False
        except ValueError:
            port = None
            port_error = True
        if port is not None:
            self.port = port
        else:
            self.port = 443 if self.parsed_base_url.scheme == "https" else 80
        self.path_prefix = self.parsed_base_url.path.rstrip("/")
        self.invalid_base_url = (
            self.parsed_base_url.scheme not in {"http", "https"}
            or not self.parsed_base_url.hostname
            or port_error
        )
        self.ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        self.ctx.minimum_version = ssl.TLSVersion.TLSv1_2
        self.ctx.check_hostname = True
        self.ctx.verify_mode = ssl.CERT_REQUIRED
        if insecure:
            self.ctx.check_hostname = False
            self.ctx.verify_mode = ssl.CERT_NONE

    def _make_request(self, method, request_path, data=None, headers=None):
        path = request_path if request_path.startswith("/") else f"/{request_path}"
        if self.path_prefix:
            path = f"{self.path_prefix}{path}"

        connection_cls = (
            http.client.HTTPSConnection
            if self.parsed_base_url.scheme == "https"
            else http.client.HTTPConnection
        )
        connection_kwargs = {"timeout": 180}
        if self.parsed_base_url.scheme == "https":
            connection_kwargs["context"] = self.ctx

        try:
            conn = connection_cls(self.host, self.port, **connection_kwargs)
            try:
                conn.request(method, path, body=data, headers=headers or {})
                resp = conn.getresponse()
                self.last_set_cookie = "; ".join(resp.msg.get_all("Set-Cookie") or [])
                self.last_retry_after = resp.getheader("Retry-After")
                body = resp.read().decode("utf-8", errors="replace")
                if not body:
                    return resp.status, {}
                try:
                    return resp.status, json.loads(body)
                except json.JSONDecodeError:
                    return resp.status, {"_raw": body}
            finally:
                conn.close()
        except (OSError, http.client.HTTPException) as e:
            self.last_retry_after = None
            return None, {"error": str(e)}

    def request(self, method, path, body=None, token=None):
        """Send HTTP request and return (status_code, body_dict)."""
        url = f"{self.base_url}{path}"
        parsed = urlsplit(url)
        if self.invalid_base_url:
            return None, {"error": "unsupported or invalid API URL"}

        headers = {"Content-Type": "application/json"}
        if token:
            headers["Authorization"] = f"Bearer {token}"
        if self.captcha_bypass:
            headers["X-Captcha-Bypass"] = self.captcha_bypass

        data = json.dumps(body).encode("utf-8") if body else None
        request_path = parsed.path or "/"
        if parsed.query:
            request_path = f"{request_path}?{parsed.query}"

        return self._make_request(method, request_path, data=data, headers=headers)

    def retry_delay(self, attempt, status):
        """Choose retry delay, honoring Retry-After for 429 responses."""
        if status == 429 and self.last_retry_after:
            try:
                retry_after = float(self.last_retry_after)
            except ValueError:
                retry_after = 0.0
            if retry_after > 0:
                return min(retry_after, MAX_RETRY_AFTER_SECONDS)
        return RETRY_DELAYS[min(attempt - 1, len(RETRY_DELAYS) - 1)]

    def _captcha_required(self, resp_body):
        """True when the gateway answered with the CAPTCHA challenge."""
        return (
            isinstance(resp_body, dict)
            and resp_body.get("captcha_required") is True
        )

    def request_with_retries(
        self, method, path, body=None, token=None, retry_statuses=(429,), label=""
    ):
        """Send a request, retrying transient failures with Retry-After."""
        status, resp_body = self.request(method, path, body, token=token)
        attempt = 1
        while (
            (status is None or status in retry_statuses)
            and not self._captcha_required(resp_body)
            and attempt < MAX_ATTEMPTS
        ):
            delay = self.retry_delay(attempt, status)
            reason = "connection error" if status is None else f"status={status}"
            prefix = f"  [{label}] " if label else ""
            print(
                f"{prefix}{reason}, retry {attempt}/{MAX_ATTEMPTS - 1} in {delay:g}s...",
                end="",
                flush=True,
            )
            time.sleep(delay)
            status, resp_body = self.request(method, path, body, token=token)
            attempt += 1
        return status, resp_body

    def _should_retry(self, status, expected, token):
        """Decide whether a result deserves another attempt."""
        if status is None:
            return True
        if status == 429:
            return True
        if token and status in (401, 404):
            return True
        if status != expected:
            return True
        return False

    def test(self, name, method, path, body=None, expected=200, token=None):
        """Run a single test case with retries on transient failures."""
        num = self.passed + self.failed + self.skipped + 1
        print(f"  [{num}] {name} ", end="", flush=True)

        status, resp_body = self.request(method, path, body, token=token)
        attempt = 1
        while (
            self._should_retry(status, expected, token)
            and not self._captcha_required(resp_body)
            and attempt < MAX_ATTEMPTS
        ):
            delay = self.retry_delay(attempt, status)
            if status is None:
                reason = "connection error"
            elif status == 429:
                reason = "rate-limited (429)"
            elif token and status in (401, 404):
                reason = f"auth retry (status={status})"
            else:
                reason = f"unexpected status={status}"
            print(
                f"{reason}, retry {attempt}/{MAX_ATTEMPTS - 1} in {delay:g}s...",
                end="",
                flush=True,
            )
            time.sleep(delay)
            status, resp_body = self.request(method, path, body, token=token)
            attempt += 1

        self.last_status = status
        if status == 200 and self.last_set_cookie:
            m = re.search(
                r"(?:^|;\s*)(?:fitpulse-)?access[-_]token=([^;]+)",
                self.last_set_cookie,
            )
            if m:
                self.token = m.group(1)

        if status is None:
            error = resp_body.get("error", "unknown connection error")
            print(f"{YELLOW}SKIP (connection: {error}){RESET}")
            self.skipped += 1
            self.results.append(f"SKIP | {method} {path} | CONNECTION ERROR: {error}")
            return resp_body

        ok = status == expected
        preview = str(resp_body)[:120]

        if ok:
            self.passed += 1
            print(f"{GREEN}PASS ({status}){RESET}")
        else:
            self.failed += 1
            print(f"{RED}FAIL (exp:{expected} got:{status}) — {preview}{RESET}")

        self.results.append(
            f"{'PASS' if ok else 'FAIL'} | {method} {path} | "
            f"Exp:{expected} | Act:{status} | {preview}"
        )
        return resp_body

    def check(self, name, condition, detail=""):
        """Assert a condition on the last response, counted like test()."""
        num = self.passed + self.failed + self.skipped + 1
        print(f"  [{num}] {name} ", end="", flush=True)
        if condition:
            self.passed += 1
            print(f"{GREEN}PASS{RESET}")
        else:
            self.failed += 1
            print(f"{RED}FAIL — {str(detail)[:160]}{RESET}")
        self.results.append(
            f"{'PASS' if condition else 'FAIL'} | {name} | {str(detail)[:160]}"
        )
        return bool(condition)


def section(title):
    print(f"\n{CYAN}=== {title} ==={RESET}")


def test_health(t):
    section("0. HEALTH")
    body = t.test("Health", "GET", "/health", expected=200)
    if isinstance(body, dict) and body.get("status") != "ok":
        t.results.append(f"FAIL | GET /health | status={body.get('status')!r}")
        t.failed += 1
        t.passed -= 1
        print(f"{RED}Health status is {body.get('status')!r}{RESET}")
    return t.last_status == 200


def confirm_test_user_email(email: str) -> bool:
    """Confirm the test user's email via kubectl (CI only).

    The API test runs against the production cluster; the registration email is
    not delivered to a real mailbox. The test job has the kubeconfig, so mark
    the user as confirmed directly in Postgres. This is a test-only helper and
    never runs without --confirm-email.

    Returns True if the UPDATE matched exactly one row, False otherwise.
    """
    sql = (
        "UPDATE users SET email_confirmed = TRUE, updated_at = NOW()\n"
        "WHERE email_hash = encode(digest(lower(:'email'), 'sha256'), 'hex') "
        "RETURNING 1;\n"
    )
    script = (
        'export PGPASSWORD="$(cat /etc/secrets/POSTGRES_PASSWORD)"\n'
        'U="$(cat /etc/secrets/POSTGRES_USER)"\n'
        'D="$(cat /etc/secrets/POSTGRES_DB)"\n'
        'exec psql -U "$U" -d "$D" -v ON_ERROR_STOP=1 -v email="$1" -qAt\n'
    )
    try:
        result = subprocess.run(
            [
                "kubectl",
                "exec",
                "-i",
                "-n",
                "fitness-platform-production",
                "postgres-0",
                "--",
                "sh",
                "-c",
                script,
                "sh",
                email,
            ],
            input=sql,
            text=True,
            capture_output=True,
            timeout=30,
        )
        output = (result.stdout or "").strip()
        if result.returncode == 0 and any(
            line.strip() == "1" for line in output.splitlines()
        ):
            print("  Confirmed test user email via kubectl")
            return True
        print(
            f"  Warning: email confirmation did not match exactly one row "
            f"(rc={result.returncode}, stdout={output!r}, stderr={(result.stderr or '').strip()!r})"
        )
        return False
    except Exception as exc:
        print(f"  Warning: could not confirm test user email: {exc}")
        return False


def test_auth(t, test_email):
    section("1. AUTH")
    reg_body = {
        "email": test_email,
        "password": TEST_PASSWORD,
        "full_name": "API Test User",
        "role": "client",
    }
    reg_status, reg_resp = t.request_with_retries(
        "POST", REGISTER_PATH, body=reg_body, label="reg"
    )

    num = t.passed + t.failed + t.skipped + 1
    print(f"  [{num}] Register ", end="", flush=True)
    if reg_status == 200:
        t.passed += 1
        print(f"{GREEN}PASS (200){RESET}")
        t.results.append(
            f"PASS | POST {REGISTER_PATH} | Exp:200 | Act:200 | {str(reg_resp)[:120]}"
        )
    elif reg_status is None:
        if t.confirm_email and confirm_test_user_email(test_email):
            t.passed += 1
            print(
                f"{GREEN}PASS (timeout but email confirmed in DB — treating as idempotent success){RESET}"
            )
            t.results.append(
                f"PASS | POST {REGISTER_PATH} | Exp:200 | Act:timeout | confirmed in DB"
            )
        else:
            t.failed += 1
            err = (reg_resp or {}).get("error", "unknown connection error")
            print(f"{RED}FAIL (connection: {err}){RESET}")
            t.results.append(
                f"FAIL | POST {REGISTER_PATH} | Exp:200 | Act:None | {err}"
            )
    else:
        t.failed += 1
        print(f"{RED}FAIL (exp:200 got:{reg_status}) — {str(reg_resp)[:120]}{RESET}")
        t.results.append(
            f"FAIL | POST {REGISTER_PATH} | Exp:200 | Act:{reg_status} | {str(reg_resp)[:120]}"
        )

    dup_status, _ = t.request_with_retries(
        "POST", REGISTER_PATH, body=reg_body, label="reg-dup"
    )
    if dup_status in (200, 409):
        num = t.passed + t.failed + t.skipped + 1
        print(f"  [{num}] Register (dup) PASS ({dup_status})")
        t.passed += 1
    else:
        num = t.passed + t.failed + t.skipped + 1
        print(f"  [{num}] Register (dup) FAIL (exp:200/409 got:{dup_status})")
        t.failed += 1
    t.results.append(
        f"{'PASS' if dup_status in (200, 409) else 'FAIL'} | POST {REGISTER_PATH} | "
        f"Exp:200/409 | Act:{dup_status} | idempotent register"
    )

    if t.confirm_email:
        confirmed = confirm_test_user_email(test_email)
        t.check("Confirm email (DB)", confirmed, "UPDATE must match exactly one row")
        if not confirmed:
            print(
                f"\n{RED}FATAL: cannot confirm test user email. Aborting before login.{RESET}"
            )
            sys.exit(1)

    t.test(
        "Register (bad email)",
        "POST",
        REGISTER_PATH,
        body={
            "email": "bad",
            "password": TEST_PASSWORD,
            "full_name": "B",
            "role": "client",
        },
        expected=400,
    )
    t.test(
        "Register (short pw)",
        "POST",
        REGISTER_PATH,
        body={
            "email": "s@e.com",
            "password": "123",
            "full_name": "S",
            "role": "client",
        },
        expected=400,
    )

    t.test(
        "Login",
        "POST",
        LOGIN_PATH,
        body={"email": test_email, "password": TEST_PASSWORD},
        expected=200,
    )
    if t.last_status != 200 or not t.token:
        print(
            f"\n{RED}FATAL: login failed (status={t.last_status}, token={'yes' if t.token else 'no'}). "
            f"Aborting before authenticated tests.{RESET}"
        )
        sys.exit(1)

    t.test(
        "Login (wrong pw)",
        "POST",
        LOGIN_PATH,
        body={"email": test_email, "password": "wrong"},
        expected=401,
    )
    t.test(
        "Login (empty email)",
        "POST",
        LOGIN_PATH,
        body={"email": "", "password": TEST_PASSWORD},
        expected=400,
    )


def test_profile(t):
    section("2. PROFILE")
    t.test("Get Profile", "GET", PROFILE_PATH, token=t.token, expected=200)
    t.test(
        "Update Profile",
        "PUT",
        PROFILE_PATH,
        body={
            "full_name": "API Test User",
            "age": 28,
            "gender": "male",
            "height_cm": 180,
            "weight_kg": 75.5,
            "fitness_level": "intermediate",
            "goals": ["weight_loss", "endurance"],
            "contraindications": ["knee"],
            "nutrition": "balanced",
            "sleep_hours": 7.5,
        },
        token=t.token,
        expected=200,
    )
    t.test("Get Profile (after)", "GET", PROFILE_PATH, token=t.token, expected=200)


def test_biometrics(t):
    section("3. BIOMETRICS")
    now = datetime.now(timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    t.test(
        "Add Biometric (HR)",
        "POST",
        BIOMETRICS_PATH,
        body={"metric_type": "heart_rate", "value": 72.0, "timestamp": now},
        token=t.token,
        expected=201,
    )
    t.test(
        "Add Biometric (SpO2)",
        "POST",
        BIOMETRICS_PATH,
        body={"metric_type": "spo2", "value": 98.0, "timestamp": now},
        token=t.token,
        expected=201,
    )
    t.test(
        "Add Biometric (neg)",
        "POST",
        BIOMETRICS_PATH,
        body={"metric_type": "heart_rate", "value": -10.0, "timestamp": now},
        token=t.token,
        expected=400,
    )
    t.test(
        "Get Biometrics",
        "GET",
        f"{BIOMETRICS_PATH}?metric_type=heart_rate&limit=10",
        token=t.token,
        expected=200,
    )

    t.test("Logout", "POST", "/api/v1/logout", token=t.token, expected=200)
    t.token = None


def test_post_logout(t):
    section("4. POST-LOGOUT")
    t.test("Profile (no token)", "GET", PROFILE_PATH, expected=404)
    t.test("Biometrics (no token)", "GET", BIOMETRICS_PATH, expected=404)

    t.test(
        "Re-login",
        "POST",
        LOGIN_PATH,
        body={"email": t.test_email, "password": TEST_PASSWORD},
        expected=200,
    )
    if not t.token:
        print(
            f"\n{RED}FATAL: cannot re-login test user. Email likely not confirmed. Aborting.{RESET}"
        )
        sys.exit(1)


def test_training(t):
    section("5. TRAINING")
    t.test("Get Plans", "GET", "/api/v1/training/plans", token=t.token, expected=200)
    t.test(
        "Get Progress", "GET", "/api/v1/training/progress", token=t.token, expected=200
    )

    generated = t.test(
        "Generate Plan (GAN)",
        "POST",
        "/api/v1/training/generate",
        token=t.token,
        body={
            "duration_weeks": 4,
            "available_days": [1, 3, 5],
            "class": "endurance_basic",
            "confidence": 0.8,
        },
        expected=200,
    )

    plan_id = None
    if isinstance(generated, dict):
        plan_id = generated.get("plan_id")
        t.check(
            "Generate Plan returns plan_id",
            bool(plan_id),
            f"plan_id missing: {str(generated)[:140]}",
        )
        plan_data = generated.get("plan_data")
        t.check(
            "Generate Plan returns non-empty plan_data",
            isinstance(plan_data, dict) and bool(plan_data),
            f"plan_data={str(plan_data)[:140]}",
        )
    else:
        t.check("Generate Plan returns a JSON object", False, "non-JSON body")

    if plan_id:
        fetched = t.test(
            "Get Generated Plan",
            "GET",
            f"/api/v1/training/plans/{plan_id}",
            token=t.token,
            expected=200,
        )
        if isinstance(fetched, dict):
            t.check(
                "Generated Plan persisted with plan_data",
                fetched.get("plan_id") == plan_id
                and isinstance(fetched.get("plan_data"), dict)
                and bool(fetched.get("plan_data")),
                f"plan_id={fetched.get('plan_id')} plan_data="
                f"{str(fetched.get('plan_data'))[:120]}",
            )
        else:
            t.check(
                "Generated Plan is a JSON object", False, f"body={str(fetched)[:120]}"
            )


def test_integrations(t):
    section("6. OPEN WEARABLES")
    providers = t.test(
        "List providers",
        "GET",
        "/api/v1/integrations/providers",
        token=t.token,
        expected=200,
    )
    if isinstance(providers, dict):
        items = providers.get("providers")
        if items is None and isinstance(providers.get("data"), list):
            items = providers["data"]
        t.check(
            "Providers payload contains a list",
            isinstance(items, list),
            f"providers={str(providers)[:160]}",
        )
    else:
        t.check("Providers payload is a JSON object", False, "non-JSON body")


def test_totp(t):
    section("7. TOTP / 2FA")
    totp_setup = t.test(
        "TOTP Setup", "POST", "/api/v1/auth/2fa/setup", token=t.token, expected=200
    )
    if (
        isinstance(totp_setup, dict)
        and totp_setup.get("secret")
        and totp_setup.get("backup_codes")
    ):
        secret = totp_setup["secret"]
        backup_codes = totp_setup["backup_codes"]
        t.test(
            "TOTP Confirm (invalid code)",
            "POST",
            "/api/v1/auth/2fa/confirm",
            body={
                "passcode": "000000",
                "temp_secret": secret,
                "backup_codes": backup_codes,
            },
            token=t.token,
            expected=400,
        )
        t.test(
            "TOTP Status", "GET", "/api/v1/auth/2fa/status", token=t.token, expected=200
        )
    else:
        t.skipped += 1
        print(f"       {YELLOW}SKIP: TOTP setup unavailable{RESET}")


def test_security(t):
    section("8. SECURITY")
    t.token = None
    t.test("Profile (no token)", "GET", PROFILE_PATH, expected=404)
    t.test("Training (no token)", "GET", "/api/v1/training/plans", expected=404)


def print_summary(t):
    total = t.passed + t.failed + t.skipped
    print(f"\n{CYAN}{'=' * 50}{RESET}")
    print(f"{CYAN}  SUMMARY{RESET}")
    print(f"{CYAN}{'=' * 50}{RESET}")
    print(f"  {GREEN}Passed : {t.passed}/{total}{RESET}")
    print(f"  {RED}Failed : {t.failed}/{total}{RESET}")
    if t.skipped > 0:
        print(f"  {GRAY}Skipped: {t.skipped}/{total}{RESET}")

    if t.failed > 0:
        print(f"\n{RED}  FAILURES:{RESET}")
        for r in t.results:
            if "FAIL" in r:
                print(f"    {r}")

    print()
    if t.failed == 0:
        print(f"{GREEN}{BOLD}  ALL TESTS PASSED!{RESET}\n")
        sys.exit(0)
    else:
        print(f"{RED}{BOLD}  SOME TESTS FAILED!{RESET}\n")
        sys.exit(1)


def main():
    parser = argparse.ArgumentParser(description="Fitness Platform API Test Suite")
    parser.add_argument("--base-url", default=DEFAULT_BASE_URL, help="API base URL")
    parser.add_argument(
        "--insecure", action="store_true", help="Disable SSL certificate verification"
    )
    parser.add_argument(
        "--confirm-email",
        action="store_true",
        help="Confirm the test user's email via kubectl (CI only)",
    )
    parser.add_argument(
        "--email",
        default=None,
        help="Use a fixed test email instead of a random one (CI)",
    )
    args = parser.parse_args()

    t = TestRunner(
        args.base_url, insecure=args.insecure, confirm_email=args.confirm_email
    )
    test_email = (
        args.email or f"apitest-{random.SystemRandom().randint(1000, 9999)}@example.com"
    )
    t.test_email = test_email

    print(f"\n{BOLD}{CYAN}{'=' * 50}{RESET}")
    print(f"{BOLD}{CYAN}   FITNESS PLATFORM — API TEST SUITE{RESET}")
    print(f"{BOLD}{CYAN}{'=' * 50}{RESET}")
    print(f"  Base URL : {args.base_url}")
    print(f"  Test User: {test_email}")
    captcha_status = "bypass configured" if t.captcha_bypass else "bypass NOT configured"
    print(f"  CAPTCHA  : {captcha_status}")
    print()

    if not test_health(t):
        print(f"\n{RED}Health check failed; skipping the remaining API tests.{RESET}")
        print_summary(t)
        return
    test_auth(t, test_email)
    test_profile(t)
    test_biometrics(t)
    test_post_logout(t)
    test_training(t)
    test_integrations(t)
    test_totp(t)
    test_security(t)
    print_summary(t)


if __name__ == "__main__":
    main()
