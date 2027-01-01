# FitPulse — Интеллектуальная платформа персонализированных тренировок

[![Build Status](https://github.com/MAMUER/FitPulse/actions/workflows/ci.yml/badge.svg)](https://github.com/MAMUER/FitPulse/actions/workflows/ci.yml)
[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=fitness-platform&metric=alert_status)](https://sonarcloud.io/project/overview?id=fitness-platform)
[![Coverage](https://sonarcloud.io/api/project_badges/measure?project=fitness-platform&metric=coverage)](https://sonarcloud.io/project/overview?id=fitness-platform)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-1.37+-326CE5.svg)](https://kubernetes.io/)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8.svg)](https://go.dev/)
[![Node Version](https://img.shields.io/badge/Node-26+-339933.svg)](https://nodejs.org/)
[![React Version](https://img.shields.io/badge/React-19.3+-61DAFB.svg)](https://react.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**FitPulse** — микросервисная веб-платформа для персональных тренировок, учёта здоровья и питания, ML-анализа биометрии и интеграции с носимыми устройствами через Open Wearables.

**Автор:** ЭФМО-02-25 Николаенко Михаил Григорьевич

| Ресурс | Ссылка |
| --- | --- |
| Production | <https://fittpulse.ru> |
| SonarCloud (качество и покрытие) | <https://sonarcloud.io/project/overview?id=fitness-platform> |
| Репозиторий | <https://github.com/MAMUER/FitPulse> |

---

## Документация

| Документ | Содержание |
| --- | --- |
| [Техническое задание](docs/TECHNICAL_SPECIFICATION.md) | Требования, архитектура, ограничения и этапы развития |
| [Архитектура](docs/ARCHITECTURE.md) | Компоненты, потоки данных, инфраструктура, CI/CD и границы Phase 1 / Phase 2 |
| [API](docs/API.md) | Актуальные REST-маршруты gateway, gRPC-сервисы и Admin CLI |
| [ML-спецификация](docs/ML_SPECIFICATION.md) | Классификатор состояния, GAN-генератор планов, признаки и дельта-адаптация |
| [База данных](docs/DB_NORMALIZATION.md) | Нормализация и фактическая схема из 37 таблиц |
| [Развёртывание](docs/DEPLOYMENT.md) | Локальный стенд, production-развёртывание, бэкапы и диагностика |
| [Бесплатный стек](docs/FREE_STACK.md) | Фактически используемые open-source компоненты и backlog Phase 2 |
| [UI-спецификация](docs/UI_SPECIFICATION.md) | Экраны, маршруты и состояние React SPA |
| [Доступность](docs/A11Y.md) | Реализованные меры доступности и известные ограничения |
| [Возможности](docs/FEATURES.md) | Функциональность платформы и сервисов |
| [Критерии приёмки](docs/ACCEPTANCE_CRITERIA.md) | Фактический статус критериев и незавершённые пункты |
| [SLO/SLI](docs/slo-sli.md) | Реальные метрики, цели и пробелы наблюдаемости |
| [Политика безопасности](SECURITY.md) | Меры защиты, процесс раскрытия уязвимостей и принятые исключения сканеров |
| [Область Bug Bounty](BUG_BOUNTY_SCOPE.md) | Область и правила ответственного раскрытия |
| [ADR](docs/adr/) | Архитектурные решения и их актуальное состояние |
| [Runbooks](docs/runbooks/) | Эксплуатация, инциденты и пересмотр доступов |
| [Compliance](docs/compliance/) | Политики и шаблоны по обработке ПДн (требуют юридического подтверждения) |
| [План Phase 2](docs/phase2-roadmap.md) | План развития инфраструктуры и продукта |
| [Вклад в проект](CONTRIBUTING.md) | Локальная разработка, стандарты кода, тесты и PR-процесс |
| [Кодекс поведения](CODE_OF_CONDUCT.md) | Правила общения и модерации сообщества |
| [Лицензия](LICENSE) | MIT и информационный перевод |

---

## Возможности

**Для пользователей:**

- регистрация по invite-коду или обычная регистрация с подтверждением email, вход через Yandex ID и TOTP 2FA;
- опрос онбординга: цели, ограничения здоровья, аллергии, тип питания, бюджет, инвентарь, дни и время тренировок;
- генерация персональных тренировочных планов: ML-генератор на Conditional GAN с резервными шаблонами планировщика;
- недельный и месячный календарь тренировок, отметка выполненных занятий, прогресс и достижения;
- дневник питания, слоты приёмов пищи, блюда, вода, микронутриенты и рецепты;
- учёт состава тела, менструальных циклов и медицинских ограничений;
- биометрия и синхронизация с носимыми устройствами через Open Wearables;
- ML-классификация текущего состояния по 7 классам (rule-based с ONNX/tree fallback);
- социальные функции: друзья, заявки, рейтинг, поиск пользователей, жалобы;
- экспорт данных профиля и удаление аккаунта.

**Для администраторов:**

- управление invite-кодами и пользователями через `admin-cli` (gRPC-клиент `user-service`);
- мониторинг состояния кластера и сервисов через Prometheus, Grafana, Alertmanager, Loki и Jaeger.

Подробные таблицы: [Возможности](docs/FEATURES.md) • [API](docs/API.md) • [ML-логика](docs/ML_SPECIFICATION.md).

---

## Архитектура и стек

- **Backend:** Go 1.27.5, gRPC + Protobuf, REST gateway на `chi`, gRPC- и HTTP-сервисы.
- **Frontend:** React 19.3, Vite 8, React Router 7, Vitest 5, Playwright 1.66, Biome 2.6 (mobile-first SPA).
- **Данные:** PostgreSQL 19 с расширениями `pgsodium`, `pgcrypto`, `uuid-ossp`; Valkey 9; RabbitMQ 4.4.1.
- **ML:** Go-классификатор (rule-based + ONNX/tree fallback) и Python-генератор планов (Conditional GAN, 19-мерный вектор, шаблонный fallback).
- **Интеграции:** Open Wearables (backend и frontend), Yandex ID, SMTP, Cloudflare Turnstile/hCaptcha.
- **Инфраструктура:** single-node k3s (v1.37.3+k3s1) в WSL2 Ubuntu 26.04.1 LTS, Kustomize, GHCR, GitHub Actions, Cloudflare Tunnel, cert-manager, local-path provisioner, Silo (S3-совместимое хранилище).
- **Наблюдаемость:** Prometheus, Grafana, Alertmanager, Loki, Promtail, OpenTelemetry Collector, Jaeger, oncall-bot.
- **ML-инфраструктура:** MLflow (`ghcr.io/mlflow/mlflow:v2.20.2`).

Подробно: [Архитектура](docs/ARCHITECTURE.md) • [Развёртывание](docs/DEPLOYMENT.md).

---

## Безопасность

Реализованные меры:

- JWT ES256 (короткоживущий access token) и refresh token rotation с reuse detection;
- HttpOnly/Secure/SameSite=Strict cookies (`fitpulse-access-token`, `fitpulse-refresh-token`), Bearer fallback;
- Argon2id для паролей (memory 64 МБ, iterations 3, parallelism 1);
- TOTP 2FA (RFC 6238); резервные коды в текущей версии не реализованы;
- CAPTCHA (Cloudflare Turnstile / hCaptcha / none) с bypass только для CI и нагрузочных тестов;
- rate limiting: per-IP 50 r/s burst 200, per-user 100 r/s burst 200, auth 5/60 с;
- CSP с nonce, security headers, строгий CORS allowlist, проверка входных данных и санитизация;
- шифрование PII в PostgreSQL через `pgsodium`, TOTP-секретов и refresh-токенов через AES-256-GCM;
- mTLS для внутренних gRPC-вызовов (self-signed сертификаты cert-manager), TLS для RabbitMQ;
- Kubernetes NetworkPolicies с default-deny, RBAC, non-root securityContext, read-only root filesystem, digest-pinned образы;
- секреты создаются при деплое `scripts/ci/lib/secrets.sh` из GitHub Secrets и не хранятся в git.

**Важно:** наличие технических и документарных мер не означает автоматического юридического подтверждения полного соответствия 152-ФЗ или GDPR. Vault, External Secrets Operator, WAF, Ingress NGINX, ELK и PGP/WKD не развёрнуты и отнесены к Phase 2.

Подробно: [Политика безопасности](SECURITY.md) • [ADR-0024](docs/adr/0024-cookie-based-auth.md) • [Compliance](docs/compliance/README.md).

---

## API: краткий обзор

Полная и синхронизированная с кодом спецификация — в [docs/API.md](docs/API.md).

**Публичные маршруты gateway:**

| Метод | Путь | Назначение |
| --- | --- | --- |
| POST | `/api/v1/register` | Регистрация |
| POST | `/api/v1/register/invite` | Регистрация по invite-коду |
| POST | `/api/v1/invite/validate` | Проверка invite-кода |
| POST | `/api/v1/login` | Вход |
| POST | `/api/v1/auth/confirm` | Подтверждение email |
| GET | `/confirm` | HTML-страница подтверждения email |
| GET | `/api/v1/auth/yandex` | Начало входа через Yandex ID |
| GET | `/api/v1/auth/yandex/callback` | Callback Yandex ID |
| POST | `/api/v1/auth/forgot-password` | Запрос сброса пароля |
| POST | `/api/v1/auth/reset` | Сброс пароля по коду |
| POST | `/api/v1/auth/2fa/verify` | Проверка TOTP после входа |
| POST | `/api/v1/auth/refresh` | Ротация refresh token |
| POST | `/api/v1/captcha/verify` | Проверка CAPTCHA (если включена) |
| POST | `/api/v1/integrations/open-wearables/webhook` | Webhook Open Wearables |
| GET | `/health` | Health check |
| GET | `/metrics` | Prometheus-метрики |
| GET | `/.well-known/jwks.json` | Публичный ключ ES256 (JWKS) |
| POST | `/api/security/csp-report` | Приём CSP-отчётов |

**Защищённые группы** (JWT в HttpOnly cookie или Bearer): профиль и аккаунт (`/profile`, `/account`, `/profile/export`, `/auth/change-password`, `/auth/email`), опрос (`/survey`), здоровье (`/health/conditions`, `/health/body-composition`, `/health/menstrual-cycles`), 2FA (`/auth/2fa/*`, `/auth/critical-session`), биометрия (`/biometrics`), тренировки и достижения (`/training/*`, `/achievements`), друзья/рейтинг/поиск/жалобы (`/friends*`, `/leaderboard*`, `/users/search`, `/report`), план (`/plan/status`, `/plan/update`), питание и календарь (`/nutrition/*`, `/calendar/events*`, `/dishes`, `/videos`), ML-обратная связь (`/ml/feedback`), интеграции (`/integrations/providers`, `/integrations/{source}/disconnect`), выход (`/logout`).

REST-маршрутов `/api/v1/admin/*` и `/api/v1/devices/*` нет: администрирование выполняется через `admin-cli`, а работа с устройствами — через Open Wearables.

---

## Инфраструктура

### Production

- **Публичный URL:** <https://fittpulse.ru> (CORS также разрешает `https://www.fittpulse.ru` и `https://fitpulse.tail6f5dca.ts.net`).
- **Трафик:** Cloudflare DNS/TLS → Cloudflare Tunnel (`cloudflared` на Windows-хосте) → Windows portproxy `localhost:30081` → NodePort `30081` → `gateway-service` → gateway `:8080`. Ingress NGINX и WAF не используются.
- **Хост:** один Windows-компьютер с WSL2 Ubuntu 26.04.1 LTS и single-node k3s v1.37.3+k3s1. Ёмкость: 6 CPU, ~8.1 GiB RAM, ~1.08 TB диска; allocatable: `5700m` CPU, ~6.5 GiB RAM. Это не отдельный VPS с KVM.
- **Namespace `fitness-platform-production`:** 11 deployments (`gateway`, `user-service`, `training-service`, `biometric-service`, `classifier`, `data-processor`, `device-aggregator`, `ml-generator`, `open-wearables`, `open-wearables-frontend`, `valkey`), 2 statefulsets (`postgres`, `rabbitmq`), CronJobs бэкапов и WAL-архивации.
- **Хранилище:** local-path PVC: PostgreSQL 2Gi, WAL-архив 1Gi, бэкапы 5Gi, RabbitMQ 256Mi.
- **Мониторинг (`monitoring`):** Prometheus, Grafana (NodePort `30300`), Alertmanager, Loki, Promtail, OpenTelemetry Collector, Jaeger, oncall-bot.
- **Прочее:** Silo (S3-совместимое хранилище) в namespace `minio`, cert-manager (self-signed сертификаты для gRPC и RabbitMQ), MLflow (`mlflow:5000`, PVC 5Gi).

### Секреты

Секреты создаются декларативно при деплое скриптом `scripts/ci/lib/secrets.sh` из GitHub Secrets: `app-secrets`, `captcha-secrets`, `<svc>-db-credentials` для сервисов, `rabbitmq-secret`, `rabbitmq-cert`, `db-migrations`, `minio-credentials`, `grafana-credentials`, `oncall-bot-credentials`, `monitoring-secrets` и другие. Манифесты Vault и External Secrets Operator удалены как неиспользуемые и не входят в kustomization.

### Бэкапы

- `postgres-backup` (ежедневно в 02:00 UTC): `pg_dump --format=custom`, шифрование AES-256-CBC (`openssl enc -salt -pbkdf2`), SHA-256, загрузка в Silo bucket `postgres-backups`.
- `postgres-wal-archive-to-minio` (каждые 5 минут): архивирование WAL и загрузка в bucket `postgres-wal-archive`.
- После успешного выполнения пишется `backup_success{type="full|wal",job="backup-db"} 1`; при ошибке скрипт завершается до записи метрики. Восстановление описано в [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) и [runbooks](docs/runbooks/); регулярность и успешность recovery drill требуют подтверждения эксплуатацией.

### Локальная разработка

Для локального стенда используется Docker Compose:

```bash
docker compose up --build
```

Основные порты локального стенда:

- Gateway: <http://localhost:8080>, frontend: <http://localhost:5173>
- gRPC: user-service `50051`, biometric-service `50052`, training-service `50053`
- HTTP/ML: classifier `8001` (метрики `9091`), device-aggregator `8083`, gan-service `8004` (метрики `9094`), data-processor (метрики `9092`)
- Jaeger UI: <http://localhost:16686>, OTLP `4317`/`4318`
- PostgreSQL `5432`, Valkey `6379`, RabbitMQ `5672` (UI <http://localhost:15672>)

Docker Compose — локальный стенд; production-конфигурация находится в `configs/k8s/` и разворачивается через GitHub Actions. Переменные окружения и особенности локального запуска описаны в [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md) и [CONTRIBUTING.md](CONTRIBUTING.md).

### Проверки

```bash
make test             # go test -short -v -timeout 5m ./...
make lint             # golangci-lint v2.16.0
make coverage         # отчёт покрытия Go в bin/coverage.out
make coverage-check   # порог 80% (исключён api/gen/)
make check            # tidy, fmt, vet, lint, test, frontend-install, frontend-build
```

Frontend: `cd web && npm run lint`, `npm run test`, `npm run build`; E2E: `npm run test:e2e` (Playwright). Нагрузочный тест: `k6 run load-test.k6` (требует `SEED_ADMIN_EMAIL`, `SEED_ADMIN_PASSWORD`, при необходимости `CAPTCHA_BYPASS_TOKEN`). Порог покрытия в `scripts/ci/test/coverage-check.sh` — 80% по statements (кроме `api/gen/`); в CI/Sonar возможен report-only режим.

---

## Участие в разработке

См. [CONTRIBUTING.md](CONTRIBUTING.md): ветвление, стандарты кода, тесты, покрытие и процесс Pull Request. Кодекс поведения — [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

---

## Лицензия

Проект распространяется под лицензией **MIT**. Оригинальный юридически значимый текст — в [LICENSE](LICENSE); русское информационное примечание добавлено в конец файла.
