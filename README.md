# FitPulse — Интеллектуальная платформа персонализированных тренировок

[![Build Status](https://github.com/MAMUER/fitpulse/actions/workflows/ci.yml/badge.svg)](https://github.com/MAMUER/fitpulse/actions)
[![Quality Gate Status](https://sonarcloud.io/api/project_badges/measure?project=fitness-platform&metric=alert_status)](https://sonarcloud.io/project/overview?id=fitness-platform)
[![Coverage](https://sonarcloud.io/api/project_badges/measure?project=fitness-platform&metric=coverage)](https://sonarcloud.io/project/overview?id=fitness-platform)
[![Kubernetes](https://img.shields.io/badge/Kubernetes-1.37+-326CE5.svg)](https://kubernetes.io/)
[![Security](https://img.shields.io/badge/Security-Hardened-green.svg)](SECURITY.md)
[![Go Version](https://img.shields.io/badge/Go-1.27+-00ADD8.svg)](https://go.dev/)
[![Node Version](https://img.shields.io/badge/Node-26+-339933.svg)](https://nodejs.org/)
[![React Version](https://img.shields.io/badge/React-19.2+-61DAFB.svg)](https://react.dev/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

**FitPulse** — микросервисная платформа для персонализированных тренировок, ML-анализа биометрии и интеграции с носимыми устройствами.

| Ресурс | Ссылка |
| --- | --- |
| Production | <https://fitpulse.tail6f5dca.ts.net/> |
| SonarCloud (качество и покрытие) | <https://sonarcloud.io/project/overview?id=fitness-platform> |

---

## Документация

Полная документация разделена по назначению:

| Документ | Описание |
| ---------- | ---------- |
| [Техническое задание](docs/TECHNICAL_SPECIFICATION.md) | Полное ТЗ с требованиями, стадиями разработки и критериями приемки |
| [Архитектура](docs/ARCHITECTURE.md) | Инфраструктура, наблюдаемость, безопасность, релизный процесс |
| [API Reference](docs/API.md) | Полная спецификация REST/gRPC endpoints |
| [ML Specification](docs/ML_SPECIFICATION.md) | Архитектура классификатора, правила, ML модель, порог переключения |
| [Security Policy](SECURITY.md) | Меры безопасности, compliance, аудит |
| [Architecture Decision Records](docs/adr/) | Обоснование архитектурных решений |
| [UI Specification](docs/UI_SPECIFICATION.md) | Спецификация мобильного веб-интерфейса |
| [Accessibility (a11y)](docs/A11Y.md) | Доступность интерфейса (WCAG 2.1 AA) |
| [Runbooks](docs/runbooks/) | Операционные инструкции и response playbooks |
| [Phase 2 Roadmap](docs/phase2-roadmap.md) | Бэклог инфраструктуры (план на Phase 2) |
| [Bug Bounty Scope](BUG_BOUNTY_SCOPE.md) | Условия программы Bug Bounty, scope, severity tiers |
| [Contributing Guide](CONTRIBUTING.md) | Как внести вклад, стандарты кода, тестирование |

---

## Возможности платформы

**Для пользователей:**

- Расширенный опрос онбординга (аллергии 14, ограничения здоровья 12, цель, тип диеты, бюджет, место занятий, инвентарь, дни/часы тренировок, закаливание, утренняя зарядка)
- Персонализированные тренировочные планы (условная ГАН + резервные шаблоны)
- Интерактивное меню планировщика (неделя / месяц / диета / закаливание / зарядка) без чат-бота
- Генерация программы с записью в календарь по дням; отмена отдельного дня тренировки
- Рекомендация весов по упражнениям с учётом инвентаря и ограничений
- Бюджет-aware диета с учётом аллергий и предпочтений
- Ежедневные процедуры: закаливание с progresсией и утренняя зарядка, адаптируются к пропущенным дням
- Интеграция с носимыми устройствами
- ML-классификация состояния (7 классов)
- Мониторинг биометрии в реальном времени
- Открытый исходный код и развёртывание на своём сервере (self-hosted)

**Для администраторов:**

- Регистрация через invite-коды
- Управление пользователями
- Мониторинг и аудит

**Подробные таблицы**: [Возможности](docs/FEATURES.md) • [API Endpoints](docs/API.md) • [ML логика](docs/ML_SPECIFICATION.md)

---

## Безопасность

FitPulse реализует комплексные меры безопасности:

- JWT (ES256) + Refresh Token rotation
- Argon2id хеширование паролей (memory 64 MB, iterations 3, parallelism 1)
- Content Security Policy (nonce-based)
- Rate limiting (token bucket)
- Сетевая сегментация (Kubernetes Network Policies)
- mTLS для внутренних коммуникаций (TLS 1.3, mutual auth через Kubernetes Secret)
- Соответствие 152-ФЗ

**Полный список мер**: [Security Policy](SECURITY.md) • [ADR-0006](docs/adr/0006-security-deployment.md)

---

## Конечные точки API

### Публичные (без аутентификации)

| Метод | Путь | Описание |
| ------- | ------ | ---------- |
| POST | `/api/v1/register` | Регистрация пользователя |
| POST | `/api/v1/register/invite` | Регистрация через invite-код |
| POST | `/api/v1/invite/validate` | Проверка invite-кода |
| POST | `/api/v1/login` | Вход |
| POST | `/api/v1/auth/confirm` | Подтверждение email |
| GET | `/api/v1/auth/verify-status` | Проверка статуса подтверждения email |
| GET | `/api/v1/auth/yandex` | Yandex ID логин |
| GET | `/api/v1/auth/yandex/callback` | Yandex ID callback |
| POST | `/api/v1/auth/2fa/verify` | Проверка TOTP после логина |
| POST | `/api/v1/auth/refresh` | Ротация refresh token |
| GET | `/.well-known/jwks.json` | JWKS endpoint для JWT публичного ключа |
| GET | `/health` | Health check |
| GET | `/confirm` | Страница подтверждения email |

### Защищённые (требуется JWT)

| Метод | Путь | Описание |
| ------- | ------ | ---------- |
| POST | `/api/v1/logout` | Выход с инвалидацией сессии |
| POST | `/api/v1/auth/critical-session` | Получить critical session token для защищённых действий |
| POST | `/api/v1/auth/2fa/setup` | Настройка TOTP |
| POST | `/api/v1/auth/2fa/confirm` | Подтверждение TOTP |
| GET | `/api/v1/auth/2fa/status` | Статус TOTP |
| POST | `/api/v1/auth/2fa/disable` | Отключение TOTP |
| GET | `/api/v1/profile` | Получить профиль |
| PUT | `/api/v1/profile` | Обновить профиль |
| DELETE | `/api/v1/profile` | Удалить профиль |
| POST | `/api/v1/biometrics` | Добавить биометрию |
| GET | `/api/v1/biometrics` | Получить биометрию |
| GET | `/api/v1/health/conditions` | Список заболеваний |
| POST | `/api/v1/health/conditions` | Добавить заболевание |
| DELETE | `/api/v1/health/conditions/{condition_id}` | Удалить заболевание |
| GET | `/api/v1/health/body-composition` | Состав тела |
| POST | `/api/v1/health/body-composition` | Добавить запись состава тела |
| GET | `/api/v1/health/menstrual-cycles` | Менструальные циклы |
| POST | `/api/v1/health/menstrual-cycles` | Добавить цикл |
| PUT | `/api/v1/health/menstrual-cycles/{cycle_id}` | Обновить цикл |
| DELETE | `/api/v1/health/menstrual-cycles/{cycle_id}` | Удалить цикл |
| GET | `/api/v1/training/plans` | Список планов |
| GET | `/api/v1/training/plans/{plan_id}` | Получить план по ID |
| POST | `/api/v1/training/generate` | Сгенерировать план |
| POST | `/api/v1/training/complete` | Завершить тренировку |
| GET | `/api/v1/training/progress` | Прогресс |
| POST | `/api/v1/chat` | FAQ/чат (rule-based) |
| POST | `/api/v1/devices/register` | Регистрация устройства |
| POST | `/api/v1/devices/{device_id}/ingest` | Приём данных с устройства |
| GET | `/api/v1/devices` | Список устройств |
| GET | `/api/v1/devices/providers` | Список провайдеров устройств |
| GET | `/metrics` | Prometheus метрики |
| POST | `/api/v1/ml/feedback` | Обратная связь ML (дельта пользователя) |
| GET | `/api/v1/integrations/providers` | Провайдеры устройств |
| POST | `/api/v1/integrations/open-wearables/webhook` | Веб-хук OpenWearables (HMAC) |

### Админ (JWT + role=admin)

| Метод | Путь | Описание |
| ------- | ------ | ---------- |
| GET | `/api/v1/admin/users` | Список пользователей |
| GET | `/api/v1/admin/invites` | Список invite-кодов |
| POST | `/api/v1/admin/invites` | Создать invite-код |
| POST | `/api/v1/admin/invites/{code}/revoke` | Отозвать invite-код |

**Полная спецификация**: [docs/API.md](docs/API.md)

**Подробная инструкция**: [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md)

---

## Инфраструктура

### Секреты

Секреты приложения создаются декларативно при деплое скриптом `scripts/ci/lib/secrets.sh` (обычные `kubectl create secret`) из GitHub Secrets репозитория: `app-secrets` (PostgreSQL, JWT, SMTP, Yandex ID, Valkey, RabbitMQ), `captcha-secrets`, `rabbitmq-secret`, `minio-credentials`.

Манифесты Vault и External Secrets Operator удалены как неиспользуемые: в кластере они не разворачивались, а секреты создавал `secrets.sh`. Если вернётесь к динамическим credentials с ротацией — это отдельная задача с восстановлением манифестов.

### Текущий сервер

| Параметр | Значение |
| --- | --- |
| CPU | 2 vCPU |
| RAM | 9 ГБ |
| Storage | 60 ГБ SSD |
| Виртуализация | KVM |
| ОС | Ubuntu 26.04 LTS |

### Локальная разработка

Для запуска всего стека локально используйте Docker Compose:

```bash
docker compose up --build
```

Сервисы:

- **Gateway**: <http://localhost:8080>
- **Frontend**: <http://localhost:5173>
- **User Service**: gRPC `localhost:50051`
- **Biometric Service**: gRPC `localhost:50052`, HTTP `localhost:8085`
- **Training Service**: gRPC `localhost:50053`
- **Classifier**: <http://localhost:8001>
- **Device Aggregator**: <http://localhost:8083>
- **Data Processor**: <http://localhost:8084>
- **PostgreSQL**: localhost:5432
- **Valkey**: localhost:6379
- **RabbitMQ**: localhost:5672 (AMQP), Management UI: <http://localhost:15672>
- **Jaeger**: UI <http://localhost:16686>, OTLP `localhost:4317` / `localhost:4318`

Production домен: <https://fitpulse.tail6f5dca.ts.net>

Переменные окружения для локального запуска описаны в `docker-compose.yml`.

### Стек фронтенда

- **Framework**: React 19.3+ with Vite 8
- **Routing**: React Router v7
- **Styling**: Plain CSS with CSS Variables
- **State**: React Context API
- **Testing**: Vitest + React Testing Library + Playwright
- **Linting/formatting**: Biome

Подробнее: [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)

---

## Как внести вклад

См. [CONTRIBUTING.md](CONTRIBUTING.md) — ветвление, код-стайл, тесты, PR процесс.

---

## Лицензия

MIT
