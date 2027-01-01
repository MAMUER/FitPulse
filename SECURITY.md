# FitPulse — Политика безопасности

## Поддерживаемые версии

Проект находится в активной разработке. Исправления безопасности выпускаются для ветки `main` и последнего состояния production-развёртывания; отдельные ветки релизов и LTS-версии не поддерживаются.

| Версия | Поддержка |
| --- | --- |
| `main` и текущий production | :white_check_mark: |
| Старые снимки и форки | :x: |

## Сообщение об уязвимости

**Пожалуйста, не создавайте публичные issue для сообщений об уязвимостях.** Это позволит исправить уязвимость до того, как она станет известна злоумышленникам.

### Как сообщить

1. **GitHub Security Advisory (предпочтительно):** приватный отчёт через [Security Advisories репозитория `MAMUER/FitPulse`](https://github.com/MAMUER/FitPulse/security/advisories/new).
2. **Email:** `mihnikolaenko12@yandex.ru`.
3. **Что указать в отчёте:**
   - тип уязвимости (XSS, SQL-инъекция, CSRF, обход аутентификации, утечка секретов и т.п.);
   - подробные шаги воспроизведения и ожидаемое/фактическое поведение;
   - затронутый компонент, URL или версию/коммит;
   - возможные последствия эксплуатации;
   - рекомендации по исправлению (если есть).

4. **Время ответа** (best effort, без юридических гарантий — проект поддерживается добровольцами без команды 24/7):
   - первичный ответ: до 48 часов;
   - оценка и план исправления: до 7 рабочих дней;
   - исправление критических уязвимостей: до 30 рабочих дней.

Публичный PGP-ключ и WKD для домена не опубликованы. Для конфиденциальной передачи используйте GitHub Security Advisory; не отправляйте секреты и персональные данные в открытых каналах.

## Классификация уязвимостей

### Критические

- удалённое выполнение кода (RCE);
- SQL-инъекции с доступом к данным;
- обход аутентификации или авторизации, подделка JWT/2FA;
- утечка токенов, секретов или персональных данных.

### Высокая опасность

- XSS, CSRF;
- недостатки контроля доступа и небезопасная десериализация;
- обход rate limiting или middleware аутентификации;
- небезопасная конфигурация инфраструктуры.

### Средняя опасность

- отсутствие rate limiting на отдельных маршрутах;
- утечка чувствительной информации в логах или ответах;
- уязвимости в зависимостях, достижимые из кода приложения.

### Низкая опасность

- незначительные отклонения от security best practices;
- недостающие заголовки безопасности;
- избыточно подробные сообщения об ошибках без чувствительных данных.

## Реализованные меры безопасности

### Аутентификация и авторизация

- **Access Token:** JWT с алгоритмом ES256, короткое время жизни (15 минут); поддерживается передача через HttpOnly cookie и Bearer-заголовок.
- **Refresh Token:** непрозрачный токен, хранится в БД в зашифрованном виде (AES-256-GCM), используется ротация и обнаружение повторного использования; отзывается при смене пароля/email и выходе из аккаунта.
- **Cookie:** `fitpulse-access-token` и `fitpulse-refresh-token` с `HttpOnly`, `Secure`, `SameSite=Strict`.
- **Хеширование паролей:** Argon2id (memory 64 МБ, iterations 3, parallelism 1).
- **2FA:** TOTP по RFC 6238 (setup/confirm/verify/disable/status, критическая сессия). Резервные коды восстановления в текущей версии **не реализованы** (в таблице `users` остались неиспользуемые legacy-колонки).
- **OAuth:** вход через Yandex ID (`/api/v1/auth/yandex` и callback).
- **CAPTCHA:** Cloudflare Turnstile, hCaptcha или отключённый режим (конфигурируется). Для CI и нагрузочных тестов возможен bypass через заголовок `X-Captcha-Bypass`, только если на gateway задан `CAPTCHA_BYPASS_SECRET`.
- **Подтверждение email, сброс пароля, смена пароля/email, экспорт профиля и удаление аккаунта** реализованы в gateway и user-service. Администрирование пользователей и invite-кодов выполняется через `admin-cli` (gRPC-клиент `user-service` с `ADMIN_CLI_JWT`).

### Защита API

- **Rate limiting** (token bucket, in-memory в процессе gateway):
  - per-IP: 50 запросов/с, burst 200 (`/health` и `/api/v1/auth/refresh` исключены);
  - per-user (по JWT `sub`): 100 запросов/с, burst 200;
  - auth: 5 запросов за 60 с, burst 5 отдельно для `/api/v1/login` и `/api/v1/register` по IP; при превышении возвращается `429`, `Retry-After` и заголовок `X-Captcha-Required: true`, запрос может быть пропущен после проверки CAPTCHA.
- **CORS:** строгий allowlist: `https://fittpulse.ru`, `https://www.fittpulse.ru`, `https://fitpulse.tail6f5dca.ts.net`.
- **Security headers:** CSP с nonce, `X-Frame-Options`, `X-Content-Type-Options`, `Referrer-Policy`, `Permissions-Policy`, скрытие заголовка `Server`; HSTS выставляется gateway при работе за TLS.
- **Валидация и санитизация входных данных:** `internal/validator` и `internal/sanitize` (проверка длин, диапазонов, HTML/XSS, безопасное логирование).
- **Обработка ошибок:** страницы ошибок без трассировок стека и внутренних деталей, correlation ID для логов.
- **CSP-отчёты:** приём через `POST /api/security/csp-report`.

### Безопасность данных

- **PostgreSQL 19** с расширениями `pgsodium`, `pgcrypto`, `uuid-ossp`.
- **PII** (`email`, `full_name`, `nickname`): шифрование AEAD через `pgsodium` (AEGIS-256) и blind index (HMAC) для поиска.
- Ключ импортируется в keyring `pgsodium.key` из `DB_ENCRYPTION_KEY` при старте `user-service`.
- **TOTP-секреты и refresh-токены:** AES-256-GCM (`internal/crypto`).
- **Секреты:** Kubernetes Secrets, создаются при деплое скриптом `scripts/ci/lib/secrets.sh` из GitHub Secrets и не хранятся в git.
- **Внешний TLS:** терминируется на Cloudflare; до gateway трафик доставляется через Cloudflare Tunnel (`cloudflared` на Windows-хосте) и локальный portproxy/NodePort `30081`. Gateway внутри кластера слушает HTTP `:8080`.
- **Внутренний транспорт:** mTLS для gRPC (сертификаты cert-manager, self-signed CA, Secret `grpc-server-tls`), TLS для RabbitMQ (Secret `rabbitmq-tls`).
- **Внутрикластерные подключения к PostgreSQL** работают с `DB_SSLMODE=disable` и защищены сетевой изоляцией (NetworkPolicies), а не TLS.

### Инфраструктура

- **Kubernetes:** single-node k3s (v1.37.3+k3s1) в WSL2 Ubuntu 26.04.1 LTS на одном Windows-хосте. Namespace `fitness-platform-production` использует Pod Security Standards `restricted` (enforce/audit/warn).
- **Изоляция:** NetworkPolicies с default-deny по зонам (frontend/backend/ml/data/monitoring), RBAC с минимальными правами, отдельные ServiceAccount.
- **Контейнеры:** multi-stage сборка, non-root `runAsNonRoot`, `readOnlyRootFilesystem`, `allowPrivilegeEscalation: false`, сброс capabilities, `seccompProfile: RuntimeDefault`, self-signed сертификаты для внутренних сервисов.
- **Образы:** приложение и инфраструктурные образы публикуются/используются с фиксированными тегами; в CI образы подписываются cosign и проверяются (`cosign-verify`). Production overlay обновляет теги приложений на `latest` при деплое из CI.
- **Ресурсы:** ResourceQuota, LimitRange, PDB; фактическая ёмкость ограничена одним хостом (6 CPU, ~8.1 GiB RAM, allocatable `5700m` CPU / ~6.5 GiB RAM).
- **Резервное копирование:** `pg_dump --format=custom` шифруется AES-256-CBC (`openssl enc -salt -pbkdf2`) и выгружается в S3-совместимое хранилище Silo; WAL-архив выгружается каждые 5 минут. Метрика `backup_success` пишется только после успешного завершения. Скрипты восстановления: `scripts/restore-db.sh`, `scripts/restore-to-clone.sh`.
- **Не развёрнуто (Phase 2 backlog):** Vault, External Secrets Operator, Ingress NGINX, WAF/ModSecurity, ELK, ArgoCD, Istio/Service Mesh, Tailscale Funnel. Наличие технических мер не означает автоматического юридического подтверждения соответствия 152-ФЗ или GDPR.

## CI/CD и сканеры

| Инструмент / job | Что проверяет |
| --- | --- |
| Semgrep | SAST (Go, Python, JS) |
| gosec | Go-специфичные проблемы |
| CodeQL | SAST (Go, JS/TS) |
| govulncheck | Уязвимости Go-зависимостей |
| Trivy (FS и образы) | зависимости, конфигурации, образы |
| OSV-Scanner | Go- и Python-зависимости |
| Gitleaks, TruffleHog | утечки секретов |
| Checkov | IaC |
| Kubescape, kube-bench, kube-hunter | Kubernetes-конфигурации и кластер |
| hadolint | Dockerfile |
| Super Linter / actionlint | смешанные файлы и GitHub Actions |
| Syft | SBOM |
| Cosign | подпись и проверка образов |
| SonarCloud | качество, покрытие, дублирование |
| Dependency Review | новые зависимости в PR |

### Принятые исключения сканеров

#### Trivy misconfiguration

| Правило | Файл | Обоснование |
| --- | --- | --- |
| `KSV-0116` | `configs/k8s/base/local-path-provisioner.yaml` | Компонент работает с root GID по дизайну (управление правами на хостовой ФС). |
| `KSV-0020` / `KSV-0021` | grafana, seed-admin, migrate-db, rabbitmq, postgres | Официальные образы используют низкие UID/GID по дизайну. |
| `KSV-0039` / `KSV-0040` | `.trivyignore` | Trivy file scanner не сопоставляет LimitRange/ResourceQuota с workload'ами из разных файлов. |
| `KSV-0106` | `configs/k8s/base/local-path-provisioner.yaml` | `DAC_OVERRIDE` необходима для создания директорий на хостовой ФС. |
| `GO-2026-5932` | `go.mod` (транзитивно) | Пакет `golang.org/x/crypto/openpgp` напрямую не импортируется. |
| `CVE-2025-68121`, `CVE-2026-39836`, `CVE-2026-39820`, `CVE-2026-33814`, `CVE-2026-33811`, `CVE-2026-32283`, `CVE-2026-32281` | `postgres:19-alpine` и производные образы | Уязвимости стандартной библиотеки Go внутри `/usr/local/bin/gosu`; `gosu` собран с Go stdlib 1.24.6 и не обрабатывает сетевой ввод. Сервисы проекта собираются Go 1.27.5 и не затронуты. Исключение удалить после пересборки `gosu` на Go ≥ 1.25. |
| `CVE-2026-4738` | gdal/zlib | GDAL в образах не используется. |
| `CVE-2025-47273` | setuptools | build-time инструмент, в рантайме не используется. |
| `CVE-2026-97689`, `CVE-2026-97687` | urllib3 | приложение не использует. |
| `GHSA-6v7p-g79w-8964`, `CVE-2026-114613` | msgpack | приложение не использует. |
| `GHSA-qwww-vcr4-c8h2` | `web/package-lock.json` | Принятый риск: unstable RSC API не используются. |

Остальные `KSV-*` в `.trivyignore` — правила Trivy misconfiguration, неприменимые к манифестам или уже закрытые; список поддерживается вместе с манифестами.

#### Kubescape

| Правило | Манифест | Обоснование |
| --- | --- | --- |
| `C-0012` / `C-0034` / `C-0048` | local-path-provisioner | Принятый риск: `hostPath` для создания PV. |
| `C-0013` / `C-0017` | local-path-provisioner | Принятый риск: привилегированные порты и root для управления директориями PV. |
| `C-0045` / `C-0055` | local-path-provisioner | Принятый риск: helper pods с elevated privileges для настройки прав. |
| `C-0021` | `configs/k8s/base/` | Принятый риск: отдельные ServiceAccount с минимальными правами. |
| `C-0237` | `configs/k8s/base/` | Закрыто: подпись образов через cosign в CI. |
| `GHSA-qwww-vcr4-c8h2` | `web/package-lock.json` | Ложноположительное: unstable RSC API не используются. |
| `KSV-0125` | local-path-provisioner | Ложноположительное: официальные образы из `docker.io`. |
| `KSV-0012` / `KSV-0022` | local-path-provisioner | Принятый риск: root и `DAC_OVERRIDE` для управления правами. |
| `KSV-0049` | local-path-provisioner | Закрыто: лишние права в ClusterRole удалены. |
| `KSV-0048` / `KSV-0042` | local-path-provisioner | Принятый риск: helper pods и доступ к `pods/log`. |

#### gosec

| Правило | Файл | Обоснование |
| --- | --- | --- |
| `G101` | `cmd/gateway/main.go` | Публичные URL Yandex OAuth, не credentials. |
| `G101` | `cmd/gateway/helpers.go` | Ключи мапы — тексты ошибок, не секреты. |
| `G101` | `cmd/gateway/withings/config.go`, `cmd/user-service/main.go` | Публичные OAuth URL и текст ошибки. |
| `G304` | `cmd/gateway/handlers_report.go` | Путь из доверенного env, не из ввода. |
| `G704` | `cmd/gateway/handlers_report.go` | Фиксированный хост `api.telegram.org`, токен из env. |
| `G101`/`G102` | тесты | Test-only: bufconn и тестовые ключи. |

#### Semgrep

- `.semgrepignore` — сгенерированный код `api/gen/`;
- `runAsNonRoot: false` в Kubernetes — исключение с обоснованием;
- mutable tags GitHub Actions — см. `.github/workflows/ci.yml`.

### Подключение Tailscale в CI

Все шаги `tailscale/github-action` в `.github/workflows/ci.yml` выполняются через локальное composite-действие `.github/actions/tailscale-connect`:

- если задан `TAILSCALE_OAUTH_CLIENT_SECRET`, используется OAuth-клиент (`TAILSCALE_OAUTH_CLIENT_ID`, `TAILSCALE_OAUTH_CLIENT_SECRET`) со scope `auth_keys` и тегом узла `tag:ci`;
- если OAuth-секреты не заданы, действие откатывается на `TAILSCALE_AUTH_KEY`.

Tailscale используется только для доступа CI к узлу (SSH/kubectl/деплой), а не для публикации приложения.

## Тестирование и покрытие

- **Go:** unit-тесты (`make test`, `go test -short`), интеграционные тесты с `testcontainers-go` (`-tags=integration`), 2 fuzz-теста (`internal/crypto`, `internal/sanitize`), smoke и contract-тесты в CI.
- **Frontend:** Vitest + React Testing Library (jsdom), E2E Playwright (Chromium, Firefox, WebKit), линтер/форматтер Biome.
- **Python / API:** `scripts/api-test.py`, `scripts/ml-e2e.py`.
- **Нагрузочные:** `load-test.k6` (k6; падает при превышении порогов p95, error rate и отсутствии обязательных тестовых данных).
- **Порог покрытия Go:** `scripts/ci/test/coverage-check.sh` — 80% по statements, исключается сгенерированный `api/gen/`. В CI и SonarCloud покрытие также отображается в отчётах; актуальные непокрытые строки получают скриптом `scripts/get-uncovered-lines.ps1` по данным SonarCloud, а осознанные исключения фиксируются в ревью.

## Процесс исправления

1. Воспроизведение и подтверждение проблемы.
2. Разработка исправления и регрессионного теста.
3. Релиз/деплой и уведомление репортёра.
4. Публикация GitHub Security Advisory (при необходимости) с указанием исследователя.

## Контакты

- Email: `mihnikolaenko12@yandex.ru`
- Приватный advisory: [GitHub Security Advisories `MAMUER/FitPulse`](https://github.com/MAMUER/FitPulse/security/advisories/new)
- Область ответственного раскрытия: [BUG_BOUNTY_SCOPE.md](BUG_BOUNTY_SCOPE.md)
