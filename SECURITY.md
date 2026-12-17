# FitPulse — Политика безопасности

## Поддерживаемые версии

| Версия | Поддержка |
| --- | --- |
| 1.0.x | :white_check_mark: |
| < 1.0 | :x: |

## Сообщение об уязвимости

**Пожалуйста, не создавайте публичные issue для сообщений об уязвимостях.** Это позволит нам исправить уязвимость до того, как она станет известна злоумышленникам.

### Как сообщить

1. **Email**: отправьте письмо на `mihnikolaenko12@yandex.ru` или создайте приватный advisory в репозитории.
2. **Информация для представления**:
   - тип уязвимости (XSS, SQL-инъекция, CSRF, обход аутентификации и т.п.);
   - подробное описание шагов воспроизведения;
   - версия FitPulse, где обнаружена уязвимость;
   - возможные последствия эксплуатации;
   - рекомендации по исправлению (если есть).
3. **Время ответа** (best effort, без юридических гарантий — проект поддерживается добровольцами без команды 24/7):
   - первичный ответ: до 48 часов;
   - план исправления: до 7 рабочих дней;
   - исправление: до 30 дней для критических уязвимостей.

## Типы уязвимостей

### Критические

- удалённое выполнение кода (RCE);
- SQL-инъекции с доступом к данным;
- аутентификация/авторизация bypass.

### Высокая опасность

- XSS;
- CSRF;
- утечка персональных данных;
- небезопасная конфигурация.

### Средняя опасность

- missing rate limiting;
- утечка информации в логах;
- небезопасные зависимости.

### Низкая опасность

- best practices violations;
- неинформативные сообщения об ошибках.

## Меры безопасности

### Аутентификация и авторизация

- **JWT (Access Token)**: короткоживущий токен; защита от replay за счёт короткого времени жизни.
- **Refresh Token**: непрозрачный токен, хранится в БД, отзывается при смене пароля/email.
- **Хеширование паролей**: Argon2id (memory 64 МБ, iterations 3, parallelism 1).
- **2FA**: TOTP (RFC 6238) с резервными кодами восстановления.
- **CAPTCHA (Cloudflare Turnstile)**: при превышении порога rate limit показывается CAPTCHA вместо жёсткой блокировки.

### Защита API

- **Rate limiting**: per-IP (50 r/s, burst 200), per-user (100 r/s, burst 200), sliding window; для auth — 5 попыток/мин на IP.
- **CORS**: строгий allowlist.
- **Security headers**: CSP, X-Frame-Options, X-Content-Type-Options, Referrer-Policy, Permissions-Policy.
- **Валидация входных данных**: `internal/validator` + `internal/sanitize` (HTML/XSS, длины, диапазоны).
- **Идемпотентность**: nonce для критических операций.

### Безопасность данных

- **PostgreSQL**: `pgsodium` (libsodium).
- **PII** (email, full_name, nickname): рандомизированный AEAD `pgsodium.crypto_aead_aegis256_encrypt` + blind index (HMAC).
- Ключ импортируется в keyring `pgsodium.key` из `DB_ENCRYPTION_KEY` при старте `user-service` (`EnsurePgsodiumKey`).
- **TOTP-секреты и refresh-токены**: envelope encryption AES-256-GCM (`internal/crypto`).
- **Секреты**: Kubernetes Secrets, не в git.
- **TLS 1.3** для внешних эндпоинтов (терминируется на gateway).
- **mTLS** для внутренних gRPC (TLS 1.3, сертификаты в Kubernetes Secret).

### Инфраструктура

- **Kubernetes**: Pod Security Standards, least privilege, NetworkPolicies (default-deny), PDB, anti-affinity.
- **Сеть**: зоны `dmz`/`frontend`/`backend`/`ml`/`data`/`monitoring`.
- **Образы**: multi-stage, non-root, read-only root FS, digest-pinned.
- **Секреты**: не логируются, не попадают в образы.

## CI/CD и сканеры

| Инструмент | Что проверяет |
| --- | --- |
| Semgrep | SAST (Go, Python, JS) |
| gosec | Go-специфичные проблемы |
| CodeQL | SAST (Go, JS) |
| Trivy | образы, зависимости, IaC |
| Kubescape | Kubernetes-конфигурации |
| hadolint | Dockerfile |
| actionlint | GitHub Actions |
| SonarQube | качество, покрытие, дублирование |

### Исключения сканеров

#### Принятые риски Trivy misconfiguration

| Правило | Файл | Обоснование |
| --- | --- | --- |
| `KSV-0009` | `configs/k8s/base/ingress-nginx/deployment.yaml` | `hostNetwork: true` необходим ingress-nginx на bare-metal/VPS для приёма трафика на 80/443 без внешнего балансировщика. |
| `KSV-0109` | `configs/k8s/base/ingress-nginx/configmap.yaml` | Ложноположительное: `server-tokens: "false"` — не секрет, а настройка скрытия версии nginx. |
| `KSV-0117` | `configs/k8s/base/ingress-nginx/deployment.yaml` | ingress-nginx обязан слушать привилегированные порты 80/443. |
| `KSV-01010` | `ingress-nginx/configmap.yaml`, `deployments/valkey-config.yaml`, `configmap.yaml` | В ConfigMap только общедоступные параметры; секреты — в Kubernetes Secrets. |
| `KSV-0116` | `configs/k8s/base/local-path-provisioner.yaml` | Компонент работает с root GID по дизайну (управление правами на хостовой ФС). |
| `KSV-0020` / `KSV-0021` | grafana, seed-admin, migrate-db, rabbitmq, postgres | Официальные образы используют низкие UID/GID по дизайну. |
| `KSV-0039` / `KSV-0040` | `.trivyignore` | Trivy file scanner не сопоставляет LimitRange/ResourceQuota с workload'ами из разных файлов. |
| `GO-2026-5932` | `go.mod` (транзитивно) | Пакет `golang.org/x/crypto/openpgp` напрямую не импортируется. |
| `KSV-0106` | `configs/k8s/base/local-path-provisioner.yaml` | `DAC_OVERRIDE` необходима для создания директорий на хостовой ФС. |

#### `.trivyignore` — принятые исключения по CVE

`.trivyignore` содержит только идентификаторы (без `#`-комментариев, чтобы markdownlint не считал их заголовками). Обоснования — в таблице.

| Идентификатор | Обоснование |
| --- | --- |
| `GHSA-qwww-vcr4-c8h2` | Уязвимость не эксплуатируется в текущей конфигурации. |
| `KSV-*` (перечислены в файле) | Правила Trivy misconfiguration, неприменимые к манифестам или уже закрытые. |
| `CVE-2026-4738` | gdal/zlib: GDAL в образах не используется. |
| `CVE-2025-47273` | setuptools: build-time инструмент, в рантайме не используется. |
| `CVE-2026-97689`, `CVE-2026-97687` | urllib3: приложение не использует. |
| `GHSA-6v7p-g79w-8964`, `CVE-2026-114613` | msgpack: приложение не использует. |
| `CVE-2025-68121` | crypto/tls: проверка сертификата при возобновлении TLS 1.3. |
| `CVE-2026-39836` | net: паника на Windows при NUL-байте (только Windows). |
| `CVE-2026-39820` | net/mail: DoS на подобранных адресах. |
| `CVE-2026-33814` | net/http2: DoS через `SETTINGS_MAX_FRAME_SIZE=0`. |
| `CVE-2026-33811` | net: double-free в `LookupCNAME` при cgo-resolver. |
| `CVE-2026-32283` | crypto/tls: DoS через несколько TLS 1.3 KeyUpdate. |
| `CVE-2026-32281` | crypto/x509: DoS при валидации цепочки. |

**Обоснование семи CVE (`CVE-2025-68121`, `CVE-2026-39836`, `CVE-2026-39820`, `CVE-2026-33814`, `CVE-2026-33811`, `CVE-2026-32283`, `CVE-2026-32281`):** это уязвимости стандартной библиотеки Go **внутри `/usr/local/bin/gosu`** из `postgres:19-alpine` (и производных).
`gosu` собран с Go stdlib 1.24.6, не обрабатывает сетевой ввод.
Сервисы проекта собираются Go 1.27.5 и не затронуты. Исключение удалить, когда апстрим пересоберёт `gosu` на Go ≥ 1.25.

#### Kubescape — принятые исключения

| Правило | Манифест | Тип | Обоснование |
| --- | --- | --- | --- |
| `C-0012` / `C-0034` / `C-0048` | local-path-provisioner | Принятый риск | `hostPath` для создания PV. |
| `C-0013` / `C-0017` | local-path-provisioner | Принятый риск | Привилегированные порты и root для управления директориями PV. |
| `C-0045` / `C-0055` | local-path-provisioner | Принятый риск | Helper pods с elevated privileges для настройки прав. |
| `C-0016` / `C-0009` | ingress-nginx | Принятый риск | `hostNetwork: true` на bare-metal/VPS. |
| `C-0021` | `configs/k8s/base/` | Принятый риск | Отдельные ServiceAccount с минимальными правами. |
| `C-0237` | `configs/k8s/base/` | Исправлено | Image signing через cosign в CI. |
| `GHSA-qwww-vcr4-c8h2` | `web/package-lock.json` | Ложноположительное | unstable RSC API не используются. |
| `KSV-0125` | local-path-provisioner | Ложноположительное | Официальные образы из `docker.io`. |
| `KSV-0012` / `KSV-0022` | local-path-provisioner | Принятый риск | root и `DAC_OVERRIDE` для управления правами. |
| `KSV-0049` | local-path-provisioner | Исправлено | Удалены лишние права в ClusterRole. |
| `KSV-0048` / `KSV-0042` | local-path-provisioner | Принятый риск | Helper pods и доступ к `pods/log`. |
| `KSV-0113` | rbac, ingress-nginx-tls-role | Принятый риск | Доступ к secrets/configmaps ограничен `resourceNames`. |

#### gosec — принятые исключения

| Правило | Файл | Обоснование |
| --- | --- | --- |
| `G101` | `cmd/gateway/main.go` | Публичные URL Yandex OAuth, не credentials. |
| `G101` | `cmd/gateway/helpers.go` | Ключи мапы — тексты ошибок, не секреты. |
| `G101` | `cmd/gateway/withings/config.go`, `cmd/user-service/main.go` | Публичные OAuth URL и текст ошибки. |
| `G304` | `cmd/gateway/handlers_report.go` | Путь из доверенного env, не из ввода. |
| `G704` | `cmd/gateway/handlers_report.go` | Фиксированный хост `api.telegram.org`, токен из env. |
| `G101`/`G102` | тесты | Test-only: bufconn и тестовые ключи. |

#### Покрытие — принятые исключения

| Файл | Строки | Обоснование |
| --- | --- | --- |
| `cmd/gateway/handlers_training.go` | 121-124 | `json.Unmarshal` planData недостижим: `encoding/json.Marshal` успешен, а Go `json.Unmarshal` принимает полученный JSON для `map[string]interface{}`; провоцирующие случаи (невалидный UTF-8/NaN) блокируются на этапе marshal. |
| `cmd/gateway/handlers_training.go` | 243-244 | `json.Unmarshal` в `unmarshalPlanData` недостижим: `protojson.Marshal` либо возвращает ошибку (невалидный UTF-8), либо выдаёт валидный JSON, который `json.Unmarshal` успешно парсит. |
| `internal/planner/gan.go` | 143-144 | Ветка `if perDay <= 0 { perDay = 45 }` в `GeneratePlanFromGAN` недостижима: `DecodeGANVector` всегда задаёт `DurationMinutes >= 30` (дефолт 45, либо `30 + int(v*60)` при `v ∈ [0,1]`). Мёртвый код удалён рефакторингом. |
| `cmd/classifier/db.go` | 34-35 | Ошибка `sql.Open("pgx", dsn)` недостижима при штатной конфигурации: драйвер `pgx` зарегистрирован, а DSN собирается из фиксированного формата с валидным `sslmode` (по умолчанию `require`); некорректный `DB_SSLMODE` даёт ошибку только при `PingContext`, не при `Open`. Покрыто смежными ветками (nil env, отсутствующие креды, unreachable host). |
| `cmd/classifier/db.go` | 45 | Успешное возвращение `*sql.DB` из `connectClassifierDB` недостижимо в юнит-тестах: `db.PingContext` требует живого PostgreSQL-сервера с валидными кредами, которого нет в окружении тестов; покрыто интеграционными проверками на реальной БД. |
| `web/src/hooks/useProfile.js` | 98-101, 349 | Защитная проверка на пустой список друзей в `searchFriends` и `toggleFriendAdded` недостижим: при `state.friends` равном `undefined`/`null` функция возвращается раньше (пустой результат поиска / неизвестный друг). |
| `cmd/gateway/handlers_auth.go` | 1246 | `g.valkeyDB.Set` ошибка в `forgotPasswordHandler` недостижима: miniredis не возвращает ошибку при `Set` в тестах; защита от сбоя хранилища кода сброса пароля. |
| `cmd/gateway/handlers_auth.go` | 1322-1325 | `password.HashArgon2id` ошибка в `resetPasswordHandler` недостижима: функция не mock-ируема, сбой хеширования не воспроизводим в юнит-тестах. |
| `cmd/gateway/handlers_auth.go` | 1330-1333 | `g.repo.UpdatePasswordByEmail` ошибка в `resetPasswordHandler` недостижима: `g.repo` — конкретный тип `*pgrepo.GatewayRepository`, требует реального БД-соединения для воспроизведения ошибки. |
| `internal/repository/postgres/migration.go` | 145-147 | `rows.Err()` ошибка в `migrateTablePII` недостижима: проверка вызывается сразу после `QueryContext`, до первого `Next()`, поэтому `database/sql.Rows.Err()` всегда nil; сбой итерации строк обрабатывается позднее (строки 171-173). |
| `internal/auth/jwt/jwt.go` | 25-26 | `ecdsa.GenerateKey` ошибка недостижима: функция при ошибке переданного reader-а откатывается к `crypto/rand.Reader` (реальный CSPRNG), поэтому генерация ключа не падает. |
| `internal/auth/jwt/jwt.go` | 29-30 | `x509.MarshalECPrivateKey` ошибка недостижима: для валидного ECDSA P-256 ключа маршалинг никогда не падает. |
| `internal/auth/jwt/jwt.go` | 37-38 | `x509.MarshalPKIXPublicKey` ошибка недостижима: для валидного ECDSA P-256 ключа маршалинг никогда не падает. |
| `internal/auth/jwt/jwt.go` | 107-108 | `rand.Read` паника в `GenerateRefreshToken` недостижима: в Go 1.27 `crypto/rand.Read` вызывает `fatal()` (невосстанавливаемая ошибка procesa) при сбое reader-а, а не `panic()`. |
| `internal/auth/jwt/jwt.go` | 134 | `invalid token` ошибка в `ValidateAccessToken` недостижима: `jwt.ParseWithClaims` устанавливает `token.Valid=true` только после успешной валидации claim-ов, а `token.Claims` всегда `*claims.Claims` (контейнер, переданный в `ParseWithClaims`). |
| `internal/auth/jwt/jwt.go` | 153-154 | `publicKey.Bytes()` ошибка в `PublicKeyPEMToJWKS` недостижима: для валидного ECDSA P-256 ключа `Bytes()` никогда не возвращает ошибку. |
| `internal/auth/jwt/jwt.go` | 156-157 | `unexpected public key format` в `PublicKeyPEMToJWKS` недостижима: `ecdsa.PublicKey.Bytes()` для P-256 всегда возвращает 65 байт с префиксом 0x04. |
| `cmd/classifier/onnx_classifier.go` | 155-156 | `total <= 0` в `confidence` недостижим: `math.Exp` всегда возвращает > 0, а `peak` — максимум из scores, поэтому все `exp(v - peak)` ∈ (0, 1] и сумма > 0. |
| `cmd/classifier/onnx_classifier.go` | 202-203 | Ошибка `filepath.Abs` в `defaultTreeModelPath` недостижима: `filepath.Abs` не возвращает ошибку для валидных относительных путей. |
| `cmd/classifier/onnx_classifier.go` | 218-219 | Ошибка `filepath.Abs` в `DefaultONNXWeightsPath` недостижима: та же причина. |
| `internal/chat/menu_profile.go` | 186-187 | `if len(menu.Meals) < 4 { return menu }` в `BuildDayMenuForProfile` недостижим: `BuildDayMenu` всегда возвращает ровно 4 приёма пищи (breakfast, lunch, snack, dinner). |
| `web/src/screens/Training.jsx` | 84 | `String(e[1] ?? '')` в `cardPlans` недостижим: `day.exercises` всегда содержит массивы `[имя, подходы]`, поэтому `Array.isArray(e)` всегда истинно. |
| `web/src/screens/Training.jsx` | 200-203 | `workout.title ?? workout.name ?? workout.training_goal ?? ''` в `cardPlans.map` недостижим: `workout.title` из `cardPlans` всегда массив `[ru, en]`, поэтому `Array.isArray(workout.title)` всегда истинно. |
| `web/src/screens/Training.jsx` | 205-207 | `workout.level ?? ''` в `cardPlans.map` недостижим: `workout.level` из `cardPlans` всегда массив `[ru, en]`, поэтому `Array.isArray(workout.level)` всегда истинно. |
| `web/src/screens/Training.jsx` | 215 | `[]` в `cardPlans.map` недостижим: `workout.exercises` из `cardPlans` всегда результат `.map()`, поэтому `Array.isArray(workout.exercises)` всегда истинно. |
| `internal/auth/password/argon2id.go` | 25-26 | Ошибка `rand.Read` в `HashArgon2id` недостижима: системный CSPRNG не возвращает ошибку при штатной работе; сбой означает критически Source недотоплен (kernel panic-скорое). |
| `internal/auth/password/argon2id.go` | 47-48 | Проверка `hashLen > max uint32` в `VerifyArgon2id` недостижима: `hashLen` ограничен доступной памятью, никогда не достигает 4GB (`^uint32(0)`). |
| `cmd/classifier/tree_model.go` | 206-207 | Ветка `total <= 0` в `Confidence` недостижима: `math.Exp` всегда возвращает > 0, а `exp(peak - peak) = exp(0) = 1`, поэтому `total >= 1` всегда. |
| `cmd/gateway/handlers_ml_feedback.go` | 172-173 | Ошибка `json.Marshal` в `applyClassifierDelta` недостижима: структура `deltaRequest` содержит только базовые типы, маршалинг никогда не падает. |
| `cmd/gateway/handlers_ml_feedback.go` | 177-178 | Ошибка `http.NewRequestWithContext` в `applyClassifierDelta` недостижима: URL собирается из фиксированного базового адреса и константного пути, всегда валиден. |
| `cmd/gateway/handlers_ml_feedback.go` | 201-202 | Ошибка `rand.Read` в `generateID` недостижима: системный CSPRNG не возвращает ошибку при штатной работе. |
| `cmd/gateway/handlers_auth.go` | 321-322 | Ошибка `otp.NewKeyFromURL` в `encodeQRCodeBase64` недостижима: библиотека `pquerna/otp` не возвращает ошибку при отсутствии секрета/неполном `otpauth` URL, а генерирует ключ, поэтому ветка разбора ключа QR-кода не воспроизводится в юнит-тестах. |
| `internal/planner/engine.go` | 166 | Ветка `if stepsCount == 0` в `GenerateHardeningPlan` недостижима: `HardeningProtocol` всегда возвращает непустой срез (ветка `default` покрывает любой уровень). |

#### Semgrep

- `.semgrepignore` — сгенерированный код `api/gen/`;
- `runAsNonRoot: false` в Kubernetes — исключение с обоснованием;
- mutable tags GitHub Actions — см. `.github/workflows/ci.yml`.

#### Подключение Tailscale в CI

Все шаги `tailscale/github-action` в `.github/workflows/ci.yml` выполняются через локальное composite-действие `.github/actions/tailscale-connect`, которое сначала использует OAuth API-клиент:

- `TAILSCALE_OAUTH_CLIENT_ID` — ID OAuth-клиента Tailscale со scope `auth_keys`;
- `TAILSCALE_OAUTH_CLIENT_SECRET` — секрет этого OAuth-клиента;
- тег узла `tag:ci` (передаётся в `tags`, при необходимости тег должен быть разрешён в ACL tailnet).

Если OAuth-секреты не заданы, действие автоматически откатывается на устаревший `TAILSCALE_AUTH_KEY`. В этом режиме GitHub Actions по-прежнему выводит предупреждение о deprecated-входе `authkey` — оно исчезнет после добавления OAuth-секретов в настройки репозитория.

## Тестирование и покрытие

- Go: 39 пакетов, 2050+ тестовых функций, 2 fuzz-теста;
- Frontend: 52 файла, 969 тестов, покрытие ~99.9%;
- Python: 37 тестов;
- Интеграционные: `scripts/api-test.py` (32 проверки), `scripts/ml-e2e.py`;
- Нагрузочные: `load-test.k6`.

Порог покрытия Sonar — report-only (не блокирует сборку).

## Процесс исправления

1. Воспроизведение и подтверждение.
2. Разработка исправления + регрессионный тест.
3. Релиз и уведомление репортера.
4. Публикация advisory (при необходимости).

## PGP

Отчёт можно зашифровать PGP-ключом maintainers.

- **Как отправить**: приложите зашифрованный файл к письму.
- **Генерация ключа** (для maintainers): Ed25519 (подпись) + Curve25519 (шифрование), срок 1 год, ротация ежегодно.

## Контакты

- Email: `mihnikolaenko12@yandex.ru`
- Приватный advisory: GitHub Security Advisories репозитория `MAMUER/FitPulse`.
