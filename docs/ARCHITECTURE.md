# FitPulse — архитектура проекта

Этот документ содержит полное описание архитектуры платформы FitPulse: структуру репозитория, назначение каждого каталога и каждого файла, стек технологий, диаграммы C4, поток данных и инфраструктурное развёртывание.

---

## 1. Контекстная диаграмма (C4, уровень 1)

```mermaid
graph LR
    U[Пользователь] --> W[Web SPA]
    W --> G[Gateway]
    D[Носимое устройство] --> OW[OpenWearables]
    OW --> G
    G --> S[Сервисы]
    S --> DB[(PostgreSQL)]
    S --> MQ[RabbitMQ]
    G --> ML[Classifier / GAN]
```

---

## 2. Контейнерная диаграмма (C4, уровень 2)

```mermaid
graph TB
    W[web: React SPA] --> G[gateway: Go]
    G --> U[user-service]
    G --> B[biometric-service]
    G --> T[training-service]
    G --> C[classifier]
    G --> GN[gan-service]
    B --> DB[(PostgreSQL)]
    U --> DB
    T --> DB
    C --> DB
    GN --> DB
    B --> MQ[RabbitMQ]
    MQ --> DP[data-processor]
    DP --> DB
    G --> OW[open-wearables]
    OW --> DB
```

---

## 3. Диаграмма развёртывания

```mermaid
graph TB
    U["Пользователь (браузер)"] -->|HTTPS, домен| CF["Cloudflare (DNS/TLS)"]
    CF -->|Cloudflare Tunnel| CFT["cloudflared (Windows)"]
    CFT -->|localhost:30081| PP["portproxy (Windows)"]
    PP -->|NodePort 30081| GW["gateway (k3s)"]

    DEV["Разработчик (Windows)"] -->|git push| GH["GitHub Actions"]
    GH -->|Tailscale tailnet| TS["SSH / kubectl API"]
    TS --> WSL["WSL2 (Ubuntu) / k3s"]
    WSL --> GW
    GW --> PG[(postgres StatefulSet)]
    GW --> RM[rabbitmq StatefulSet]
    GW --> VK[valkey]
```

Публичный доступ: браузер → домен в Cloudflare → Cloudflare Tunnel (`cloudflared` на Windows) → `localhost:30081` (portproxy Windows) → NodePort `30081` в k3s внутри WSL2 → `gateway`. CI/CD: разработчик на Windows делает push в GitHub → GitHub Actions подключается к узлу по Tailscale → выполняет SSH/kubectl-деплой в k3s (WSL2).

---

## 4. Поток данных

```mermaid
sequenceDiagram
    participant U as Пользователь
    participant GW as Gateway
    participant C as Classifier
    participant G as GAN
    participant P as Planner
    participant DB as PostgreSQL
    U->>GW: POST /training/generate
    GW->>C: /classify (биометрия)
    C-->>GW: класс состояния
    GW->>G: generate(class, profile)
    G-->>GW: 19-мерный вектор
    GW->>P: DecodeGANVector + Π
    P-->>GW: план
    GW->>DB: сохранение плана
    GW-->>U: plan_data
```

---

## 5. Структура репозитория и описание файлов

```text
.
├── .checkov.yaml                      # исключения Checkov (IaC сканирование)
├── .dockerignore                      # исключения при сборке Docker-образов
├── .gci.yaml                          # конфигурация gci (импорты Go)
├── .github/
│   ├── CODEOWNERS                     # владельцы частей репозитория
│   ├── ISSUE_TEMPLATE/
│   │   ├── bug_report.yml
│   │   ├── config.yml
│   │   ├── feature_request.yml
│   │   ├── question.yml
│   │   └── security_vulnerability.yml
│   ├── PULL_REQUEST_TEMPLATE.md
│   ├── SLA.md
│   ├── actions/
│   │   ├── common-setup/
│   │   │   └── action.yml
│   │   ├── go-setup/
│   │   │   └── action.yml
│   │   ├── kubeconfig-setup/
│   │   │   └── action.yml
│   │   ├── node-setup/
│   │   │   └── action.yml
│   │   ├── sonar-setup/
│   │   │   └── action.yml
│   │   └── ssh-setup/
│   │       └── action.yml
│   ├── codeql-config.yml              # конфигурация CodeQL сканирования
│   ├── dependabot.yml                 # автоматические обновления зависимостей
│   ├── linters/
│   │   ├── .flake8                    # правила линтера Python
│   │   └── pyproject.toml             # конфигурация Python-инструментов
│   ├── super-linter.env               # переменные окружения для Super-Linter
│   └── workflows/
│       ├── ci.yml                     # основной CI-конвейер (тесты, линтинг, деплой)
│       ├── docs-check.yml             # проверка документации
│       └── preview-environments.yml   # окружения предварительного просмотра (PR)
├── .gitleaks.toml                     # исключения Gitleaks (сканирование секретов)
├── .golangci.yml                      # конфигурация golangci-lint
├── .hadolint.yaml                     # исключения Hadolint (Dockerfile линтер)
├── .markdownlintignore                # исключения MarkdownLint
├── .mypy_cache/                       # кэш mypy (проверка типов Python)
├── .nvmrc                             # версия Node.js
├── .osv-scanner.toml                  # исключения OSV (уязвимости зависимостей)
├── .pytest_cache/                     # кэш pytest
├── .semgrepignore                     # исключения Semgrep (статический анализ кода)
├── .sonarlint/
│   └── connectedMode.json
├── .trivyignore                       # исключения Trivy (сканирование образов)
├── .vscode/
│   └── settings.json                  # настройки редактора VS Code
├── BUG_BOUNTY_SCOPE.md                # область Bug Bounty программы
├── CODE_OF_CONDUCT.md                 # кодекс поведения
├── CONTRIBUTING.md                    # руководство по внесению вклада
├── Dockerfile.service                 # универсальный образ Go-сервиса (многоэтапная сборка)
├── LICENSE                            # лицензия MIT
├── Makefile                           # команды сборки и тестирования
├── README.md                          # описание проекта (главный файл)
├── SECURITY.md                        # политика безопасности
├── api/
│   ├── gen/                           # сгенерированный Go-код из protobuf
│   │   ├── biometric/
│   │   │   ├── biometric.pb.go        # сгенерированный protobuf код
│   │   │   └── biometric_grpc.pb.go   # сгенерированный gRPC код
│   │   ├── training/
│   │   │   ├── training.pb.go         # сгенерированный protobuf код
│   │   │   └── training_grpc.pb.go    # сгенерированный gRPC код
│   │   └── user/
│   │       ├── user.pb.go             # сгенерированный protobuf код
│   │       └── user_grpc.pb.go        # сгенерированный gRPC код
│   ├── proto/                         # исходники protobuf
│   │   ├── biometric/
│   │   │   └── biometric.proto
│   │   ├── buf.gen.yaml               # плагины protobuf
│   │   ├── buf.yaml                   # конфигурация buf
│   │   ├── training/
│   │   │   └── training.proto
│   │   └── user/
│   │       └── user.proto
│   └── rest/
│       └── swagger.yaml               # спецификация OpenAPI (Swagger)
├── cmd/                               # точки входа (точки запуска сервисов)
│   ├── admin-cli/
│   │   └── main.go                    # CLI для администрирования
│   ├── biometric-service/
│   │   ├── biometric_service_coverage_test.go
│   │   ├── biometric_service_integration_test.go
│   │   ├── biometric_service_test.go
│   │   ├── biometric_service_unit_test.go
│   │   ├── main.go                    # точка входа биометрического сервиса
│   │   └── main_helpers_test.go
│   ├── classifier/
│   │   ├── Dockerfile                 # образ классификатора
│   │   ├── classifier_integration_test.go
│   │   ├── classifier_test.go
│   │   ├── classifier_unit_test.go
│   │   ├── dataset_dump.go            # выгрузка датасета классификатора
│   │   ├── dataset_dump_extra_test.go
│   │   ├── dataset_dump_test.go
│   │   ├── db.go                      # работа с БД классификатора
│   │   ├── db_test.go
│   │   ├── main.go                    # точка входа классификатора
│   │   ├── model_quality_test.go      # тесты качества модели
│   │   ├── onnx_classifier.go         # реализация классификатора ONNX
│   │   ├── onnx_classifier_test.go
│   │   ├── personal_delta.go          # логика персональной дельты Δ_u
│   │   ├── personal_delta_test.go
│   │   ├── temperature_test.go
│   │   └── tree_model.go              # модель дерева решений
│   ├── data-processor/
│   │   ├── data_processor_integration_test.go
│   │   ├── data_processor_test.go
│   │   ├── data_processor_unit_test.go
│   │   └── main.go                    # точка входа обработчика данных
│   ├── device-aggregator/
│   │   ├── Dockerfile                 # образ агрегатора устройств
│   │   ├── main.go                    # точка входа агрегатора
│   │   ├── webhooks.go                # обработка веб-хуков устройств
│   │   └── webhooks_test.go
│   ├── gan-service/
│   │   ├── Dockerfile                 # образ GAN-сервиса
│   │   ├── main.go                    # точка входа GAN-сервиса
│   │   └── requirements.txt           # зависимости Python
│   ├── gateway/
│   │   ├── Dockerfile                 # образ шлюза (Gateway)
│   │   ├── captcha.go                 # логика CAPTCHA
│   │   ├── captcha_test.go
│   │   ├── email_confirm_test.go
│   │   ├── gateway_integration_test.go
│   │   ├── gateway_test.go
│   │   ├── gateway_unit_test.go
│   │   ├── handlers_account.go        # обработчики аккаунта
│   │   ├── handlers_account_test.go
│   │   ├── handlers_auth.go           # обработчики аутентификации
│   │   ├── handlers_auth_test.go
│   │   ├── handlers_biometric.go      # обработчики биометрии
│   │   ├── handlers_biometric_test.go
│   │   ├── handlers_catalog_test.go
│   │   ├── handlers_chat.go           # обработчики чата
│   │   ├── handlers_chat_test.go
│   │   ├── handlers_csp_report.go     # отчёты CSP (Content Security Policy)
│   │   ├── handlers_csp_report_test.go
│   │   ├── handlers_dishes.go         # обработчики блюд/питания
│   │   ├── handlers_friends.go        # обработчики друзей
│   │   ├── handlers_health.go         # обработчики состояния здоровья
│   │   ├── handlers_health_features.go
│   │   ├── handlers_health_features_test.go
│   │   ├── handlers_health_test.go
│   │   ├── handlers_ml_feedback.go    # обработчик обратной связи ML
│   │   ├── handlers_ml_feedback_test.go
│   │   ├── handlers_ml_test.go
│   │   ├── handlers_password.go       # обработчики паролей
│   │   ├── handlers_password_test.go
│   │   ├── handlers_profile.go        # обработчики профиля
│   │   ├── handlers_profile_test.go
│   │   ├── handlers_report.go         # обработчики отчётов
│   │   ├── handlers_report_test.go
│   │   ├── handlers_simple.go
│   │   ├── handlers_simple_db_test.go
│   │   ├── handlers_simple_store_test.go
│   │   ├── handlers_simple_test.go
│   │   ├── handlers_social.go         # обработчики социальных функций
│   │   ├── handlers_social_test.go
│   │   ├── handlers_survey.go         # обработчики опроса
│   │   ├── handlers_survey_test.go
│   │   ├── handlers_test.go
│   │   ├── handlers_training.go       # обработчики тренировок
│   │   ├── handlers_training_test.go
│   │   ├── helpers.go                 # вспомогательные функции Gateway
│   │   ├── helpers_test.go
│   │   ├── main.go                    # точка входа Gateway
│   │   ├── main_helpers_test.go
│   │   ├── ml_helpers.go              # вспомогательные функции ML
│   │   ├── ml_helpers_test.go
│   │   ├── mocks_test.go
│   │   ├── openwearables_proxy_test.go # прокси OpenWearables
│   │   ├── routes_test.go             # тесты маршрутизации
│   │   ├── static.go                  # статические файлы фронтенда
│   │   └── static_test.go
│   ├── hash-password/
│   │   └── main.go                    # утилита хеширования паролей
│   ├── ml_generator/
│   │   ├── Dockerfile                 # образ ML-генератора
│   │   ├── main.go                    # точка входа ML-генератора
│   │   └── requirements.txt           # зависимости Python
│   ├── training-service/
│   │   ├── Dockerfile                 # образ сервиса тренировок
│   │   ├── gan_integration_test.go    # интеграционные тесты GAN
│   │   ├── main.go                    # точка входа сервиса тренировок
│   │   ├── main_helpers_test.go
│   │   ├── resolve_classification_test.go
│   │   ├── training_service_integration_test.go
│   │   ├── training_service_test.go
│   │   └── training_service_unit_test.go
│   └── user-service/
│       ├── main.go                    # точка входа сервиса пользователей
│       ├── main_helpers_test.go
│       ├── user_service_integration_test.go
│   │   ├── user_service_test.go
│   │   ├── user_service_unit_test.go
│   │   └── yandex_auth_test.go        # тесты аутентификации через Яндекс ID
├── configs/                           # конфигурация и манифесты
│   ├── config.yaml.example            # пример конфигурационного файла
│   └── k8s/
│       ├── base/                      # базовые манифесты Kubernetes (kustomize)
│       │   ├── captcha/
│       │   │   ├── configmap.yaml
│       │   │   └── secret.yaml
│       │   ├── cert-manager/
│       │   │   ├── grpc-selfsigned-ca.yaml
│       │   │   ├── kustomization.yaml
│       │   │   ├── namespace.yaml
│       │   │   └── rabbitmq-cert.yaml
│       │   ├── configmap.yaml         # общая ConfigMap
│       │   ├── deployments/           # манифесты Deployment для всех сервисов
│       │   │   ├── app-service-account-role.yaml
│       │   │   ├── biometric-service-pdb.yaml
│       │   │   ├── biometric-service.yaml
│       │   │   ├── classifier-pdb.yaml
│       │   │   ├── classifier.yaml
│       │   │   ├── data-processor-pdb.yaml
│       │   │   ├── data-processor.yaml
│       │   │   ├── device-aggregator-pdb.yaml
│       │   │   ├── device-aggregator.yaml
│       │   │   ├── gateway-pdb.yaml
│       │   │   ├── gateway.yaml
│       │   │   ├── grpc-server-cert.yaml
│       │   │   ├── kustomization.yaml
│       │   │   ├── ml-generator-pdb.yaml
│       │   │   ├── ml-generator.yaml
│       │   │   ├── open-wearables-frontend.yaml
│       │   │   ├── open-wearables-pdb.yaml
│       │   │   ├── open-wearables.yaml
│       │   │   ├── postgres-config.yaml
│       │   │   ├── postgres-pdb.yaml
│       │   │   ├── postgres.yaml
│       │   │   ├── rabbitmq-pdb.yaml
│       │   │   ├── rabbitmq-statefulset.yaml
│       │   │   ├── training-service-pdb.yaml
│       │   │   ├── training-service.yaml
│       │   │   ├── user-service-pdb.yaml
│       │   │   ├── user-service.yaml
│       │   │   ├── valkey-config.yaml
│       │   │   ├── valkey.yaml
│       │   │   └── vpa/
│       │   │       ├── biometric-service-vpa.yaml
│       │   │       ├── classifier-vpa.yaml
│       │   │       ├── gateway-vpa.yaml
│       │   │       ├── kustomization.yaml
│       │   │       ├── training-service-vpa.yaml
│       │   │       └── user-service-vpa.yaml
│       │   ├── ingress-nginx/         # манифесты Ingress-Nginx
│       │   │   ├── clusterrole.yaml
│       │   │   ├── clusterrolebinding.yaml
│       │   │   ├── configmap.yaml
│       │   │   ├── deployment.yaml
│       │   │   ├── ingressclass.yaml
│       │   │   ├── kustomization.yaml
│       │   │   ├── limit-range.yaml
│       │   │   ├── modsecurity/
│       │   │   │   └── crs-configmap.yaml
│       │   │   ├── namespace.yaml
│       │   │   ├── resource-quota.yaml
│       │   │   ├── service.yaml
│       │   │   └── serviceaccount.yaml
│       │   ├── jobs/                  # манифесты Job для разовых задач
│       │   │   ├── Dockerfile         # образ gateway
│       │   │   ├── Dockerfile.backup
│       │   │   ├── backup-scripts-configmap.yaml
│       │   │   ├── create-open-wearables-db.yaml
│       │   │   ├── kustomization.yaml
│       │   │   ├── migrate-db.yaml
│       │   │   ├── postgres-backup-cronjob.yaml
│       │   │   ├── postgres-backup-pvc.yaml
│       │   │   ├── postgres-wal-archive-cronjob.yaml
│       │   │   ├── reset-open-wearables-db.yaml
│       │   │   ├── seed-admin.yaml
│       │   │   └── update-modsecurity-crs.yaml
│       │   ├── k3s-config-template.yaml
│       │   ├── kustomization.yaml
│       │   ├── limit-range.yaml
│       │   ├── local-path-provisioner/
│       │   │   ├── limit-range.yaml
│       │   │   └── resource-quota.yaml
│       │   ├── local-path-provisioner.yaml
│       │   ├── minio/
│       │   │   ├── deployment.yaml
│       │   │   ├── kustomization.yaml
│       │   │   ├── namespace.yaml
│       │   │   ├── pvc.yaml
│       │   │   └── service.yaml
│       │   ├── monitoring/            # манифесты мониторинга (Prometheus, Loki, Grafana, Jaeger, OpenTelemetry)
│       │   │   ├── alertmanager-config.yaml
│       │   │   ├── alertmanager-deployment.yaml
│       │   │   ├── grafana-dashboards.yaml
│       │   │   ├── grafana-datasources.yaml
│       │   │   ├── grafana-deployment.yaml
│       │   │   ├── grafana-service.yaml
│       │   │   ├── jaeger-deployment.yaml
│       │   │   ├── kustomization.yaml
│       │   │   ├── loki-configmap.yaml
│       │   │   ├── loki-deployment.yaml
│       │   │   ├── oncall-bot-deployment.yaml
│       │   │   ├── oncall-bot-service.yaml
│       │   │   ├── oncall-schedule.yaml
│       │   │   ├── opentelemetry-collector.yaml
│       │   │   ├── opentelemetry-configmap.yaml
│       │   │   ├── opentelemetry-service.yaml
│       │   │   ├── prometheus-config.yaml
│       │   │   ├── prometheus-configmap.yaml
│       │   │   ├── prometheus-deployment.yaml
│       │   │   ├── prometheus-rbac.yaml
│       │   │   ├── prometheus-rules.yaml
│       │   │   ├── promtail-configmap.yaml
│       │   │   └── promtail-daemonset.yaml
│       │   ├── namespace-database.yaml
│       │   ├── namespace-ml-system.yaml
│       │   ├── namespace.yaml
│       │   ├── network-policies/      # сетевые политики (NetworkPolicies)
│       │   │   ├── allow-backends-ingress.yaml
│       │   │   ├── allow-backends-to-infrastructure.yaml
│       │   │   ├── allow-backup-to-minio.yaml
│       │   │   ├── allow-backup-to-postgres.yaml
│       │   │   ├── allow-classifier-to-postgres.yaml
│       │   │   ├── allow-device-aggregator-to-biometric.yaml
│       │   │   ├── allow-email-worker-smtp-egress.yaml
│       │   │   ├── allow-frontend-egress.yaml
│       │   │   ├── allow-gateway-to-backends.yaml
│       │   │   ├── allow-gateway-to-ml-generator.yaml
│       │   │   ├── allow-ingress-nginx-to-acme-solver.yaml
│       │   │   ├── allow-ingress-nginx-to-frontend.yaml
│       │   │   ├── allow-ingress-nginx-to-gateway.yaml
│       │   │   ├── allow-ml-generator-egress.yaml
│       │   │   ├── allow-ml-generator-ingress.yaml
│       │   │   ├── allow-prometheus-to-rabbitmq.yaml
│       │   │   ├── default-deny-all.yaml
│       │   │   ├── kustomization.yaml
│       │   │   └── security-zones.yaml
│       │   ├── policies/              # политики безопасности (OPA Gatekeeper)
│       │   │   └── opa-gatekeeper.yaml
│       │   ├── rbac/                  # роли и привязки RBAC
│       │   │   ├── kustomization.yaml
│       │   │   └── rbac.yaml
│       │   ├── resource-quota.yaml    # квоты ресурсов
│       │   ├── secrets/               # секреты (шаблоны)
│       │   │   └── rabbitmq-secret.yaml
│       │   ├── serviceaccount-open-wearables.yaml
│       │   ├── serviceaccount.yaml
│       │   └── services/              # манифесты Service для всех микросервисов
│       │       ├── biometric-service.yaml
│       │       ├── classifier-service.yaml
│       │       ├── data-processor-service.yaml
│       │       ├── device-aggregator-service.yaml
│       │       ├── gateway-service.yaml
│       │       ├── kustomization.yaml
│       │       ├── ml-generator-service.yaml
│       │       ├── open-wearables-frontend-service.yaml
│       │       ├── open-wearables-service.yaml
│       │       ├── postgres-service.yaml
│       │       ├── rabbitmq-service.yaml
│       │       ├── training-service.yaml
│       │       ├── user-service.yaml
│       │       └── valkey-service.yaml
│       ├── overlays/                  # переопределения Kustomize по окружениям
│       │   └── production/
│       │       ├── hpa.yaml
│       │       ├── ingress-nginx-tls-role.yaml
│       │       ├── ingress-nginx-watch-namespace-patch.yaml
│       │       └── kustomization.yaml
│       ├── policy/                    # политики безопасности (OPA Gatekeeper)
│       │   ├── disallow-privileged.yaml
│       │   ├── require-readonly-root-filesystem.yaml
│       │   ├── require-resource-limits.yaml
│       │   └── require-run-as-non-root.yaml
│       └── scripts/                   # скрипты настройки инфраструктуры
│           ├── check-server-health.sh
│           ├── configure-storage-encryption.sh
│           ├── configure-swap.sh
│           ├── fix-dns.sh
│           ├── fix-local-path.sh
│           └── generate-k3s-config.sh
├── datasets/                          # тестовые наборы данных
│   └── logs.txt
├── db/                                # миграции базы данных
│   └── migrations/
│       └── V1__full_schema.sql        # полная схема БД
├── docker/                            # Docker-файлы компонентов
│   └── postgres-pgsodium/
│       ├── Dockerfile                 # образ PostgreSQL с pgsodium
│       └── pgsodium_getkey            # утилита получения ключа pgsodium
├── docker-compose.yml                 # файл развёртывания Docker Compose (локальная разработка)
├── docs/                              # документация
│   ├── A11Y.md                        # спецификация доступности (WCAG 2.1 AA)
│   ├── ACCEPTANCE_CRITERIA.md         # критерии приёмки
│   ├── API.md                         # спецификация REST/gRPC API
│   ├── ARCHITECTURE.md                # данный документ — архитектура системы
│   ├── DB_NORMALIZATION.md            # нормализация БД
│   ├── DEPLOYMENT.md                  # инструкция развёртывания
│   ├── FEATURES.md                    # возможности платформы
│   ├── FREE_STACK.md                  # используемый стек с открытым исходным кодом
│   ├── ML_SPECIFICATION.md            # спецификация ML-моделей
│   ├── TECHNICAL_SPECIFICATION.md     # техническое задание
│   ├── THESIS_DRAFT.md                # черновик магистерской диссертации
│   ├── THESIS_DRAFT_SHORT.md          # краткий черновик диссертации
│   ├── UI_SPECIFICATION.md            # спецификация пользовательского интерфейса
│   ├── adr/                           # Architecture Decision Records
│   │   ├── 0001-valkey-migration.md
│   │   ├── 0002-infrastructure-components.md
│   │   ├── 0003-environment-matrix.md
│   │   ├── 0004-observability.md
│   │   ├── 0005-security-deployment.md
│   │   ├── 0006-release-pipeline.md
│   │   ├── 0007-acceptance-criteria.md
│   │   ├── 0008-security-infrastructure-hardening.md
│   │   ├── 0009-database-schema-refactoring.md
│   │   ├── 0010-training-plan-gan.md
│   │   ├── 0011-gateway-security-hardening.md
│   │   ├── 0012-test-environment-tls-hardening.md
│   │   ├── 0013-operational-infrastructure.md
│   │   ├── 0014-ui-specification.md
│   │   ├── 0015-extended-metrics-integration.md
│   │   ├── 0016-auth-ports-adapters.md
│   │   ├── 0017-docker-multistage-gateway.md
│   │   ├── 0018-kubernetes-platform.md
│   │   ├── 0019-open-wearables-migration.md
│   │   ├── 0020-local-path-provisioner.md
│   │   ├── 0021-hand-rolled-mtls.md
│   │   ├── 0022-rabbitmq-message-broker.md
│   │   ├── 0023-pgsodium-pii-encryption.md
│   │   └── 0024-cookie-based-auth.md
│   ├── compliance/                    # документы соответствия
│   │   ├── DPA_YANDEX_ID.md
│   │   ├── DPIA.md
│   │   ├── SLO_MONTHLY_REPORT_TEMPLATE.md
│   │   ├── ИНСТРУКЦИЯ_ПО_ИНЦИДЕНТАМ.md
│   │   ├── ПОЛИТИКА_ОБРАБОТКИ_ПДН.md
│   │   ├── РЕЕСТР_ОБРАБОТКИ_ПДН.md
│   │   └── ШАБЛОН_ОТЧЁТА_RECOVERY_DRILL.md
│   ├── medical-registration/
│   │   └── minzdrav-checklist.md
│   ├── medical-registration.md
│   ├── phase2/
│   │   ├── compliance.md
│   │   ├── devices.md
│   │   ├── index.md
│   │   ├── infrastructure.md
│   │   ├── medical.md
│   │   ├── ml.md
│   │   ├── observability.md
│   │   ├── security.md
│   │   └── yandex-id.md
│   ├── phase2-roadmap.md
│   ├── runbooks/
│   │   ├── INCIDENT_RESPONSE.md
│   │   ├── OPERATIONS_RUNBOOK.md
│   │   └── QUARTERLY_ACCESS_REVIEW.md
│   └── slo-sli.md                     # SLO/SLI метрики
├── go.mod                             # зависимости Go
├── go.sum                             # контрольные суммы зависимостей Go
├── internal/                          # внутренние пакеты Go (не экспортируются)
│   ├── apperrors/
│   │   ├── apperrors.go
│   │   ├── apperrors_test.go
│   │   └── errors.go
│   ├── architecture/
│   │   └── architecture_test.go       # тесты архитектуры
│   ├── audit/
│   │   ├── audit.go
│   │   └── audit_test.go
│   ├── auth/
│   │   ├── claims/
│   │   │   └── claims.go
│   │   ├── jwt/
│   │   │   ├── adapter.go
│   │   │   ├── adapter_test.go
│   │   │   ├── jwt.go
│   │   │   └── jwt_test.go
│   │   └── password/
│   │       ├── argon2id.go
│   │       └── argon2id_test.go
│   ├── cache/
│   │   ├── cache.go
│   │   ├── cache_test.go
│   │   ├── session.go
│   │   └── session_test.go
│   ├── chat/
│   │   ├── faq.go
│   │   ├── faq_test.go
│   │   ├── food_data.json
│   │   ├── food_db.go
│   │   ├── menu.go
│   │   ├── menu_profile.go
│   │   ├── menu_profile_extra_test.go
│   │   ├── menu_profile_test.go
│   │   └── menu_test.go
│   ├── config/
│   │   ├── config.go
│   │   ├── config_test.go
│   │   ├── env.go
│   │   ├── env_test.go
│   │   ├── limits.go
│   │   ├── limits_test.go
│   │   ├── viper.go
│   │   └── viper_test.go
│   ├── contract/
│   │   └── contract_test.go
│   ├── crypto/
│   │   ├── fuzz_test.go
│   │   ├── totp_crypto.go
│   │   └── totp_crypto_test.go
│   ├── db/
│   │   ├── db.go
│   │   ├── db_test.go
│   │   ├── pgp.go
│   │   ├── pgp_test.go
│   │   ├── pgsodium.go
│   │   └── pgsodium_test.go
│   ├── domain/
│   │   ├── entity/
│   │   │   ├── external_secret.go
│   │   │   └── user.go
│   │   ├── port/
│   │   │   ├── auth.go
│   │   │   ├── device.go
│   │   │   └── repository.go
│   │   └── service/
│   │       ├── biometric_service.go
│   │       ├── biometric_service_test.go
│   │       ├── service.go
│   │       ├── training_service.go
│   │       ├── training_service_test.go
│   │       ├── user_service.go
│   │       └── user_service_test.go
│   ├── email/
│   │   ├── email.css
│   │   ├── email.go
│   │   ├── email_test.go
│   │   ├── password_reset.go
│   │   ├── password_reset.html
│   │   ├── password_reset_test.go
│   │   ├── task.go
│   │   ├── task_test.go
│   │   └── verification.html
│   ├── grpc/
│   │   ├── grpc.go
│   │   ├── grpc_test.go
│   │   └── tls.go
│   ├── logger/
│   │   ├── logger.go
│   │   ├── logger_test.go
│   │   └── observer_test_helper_test.go
│   ├── metrics/
│   │   ├── class_names.go
│   │   ├── extended.go
│   │   ├── metrics.go
│   │   ├── metrics_test.go
│   │   ├── rpc.go
│   │   └── rpc_test.go
│   ├── middleware/
│   │   ├── context_keys.go
│   │   ├── correlation.go
│   │   ├── correlation_test.go
│   │   ├── cors.go
│   │   ├── error_handler.go
│   │   ├── error_handler_test.go
│   │   ├── error_pages.go
│   │   ├── error_pages_test.go
│   │   ├── grpc_auth.go
│   │   ├── grpc_auth_test.go
│   │   ├── middleware.go
│   │   ├── middleware_test.go
│   │   ├── nonce_inject.go
│   │   ├── nonce_inject_test.go
│   │   ├── observer_test_helper_test.go
│   │   ├── privilege.go
│   │   ├── privilege_test.go
│   │   ├── ratelimit.go
│   │   ├── ratelimit_test.go
│   │   ├── security_headers.go
│   │   └── security_headers_test.go
│   ├── planner/
│   │   ├── engine.go
│   │   ├── engine_test.go
│   │   ├── gan.go
│   │   ├── gan_test.go
│   │   ├── personalize.go
│   │   ├── personalize_extra_test.go
│   │   └── personalize_test.go
│   ├── profanity/
│   │   ├── profanity.go
│   │   └── profanity_test.go
│   ├── queue/
│   │   ├── dlq.go
│   │   ├── dlq_test.go
│   │   ├── interface.go
│   │   ├── queue.go
│   │   ├── queue_metrics_test.go
│   │   └── queue_test.go
│   ├── repository/
│   │   ├── postgres/
│   │   │   ├── achievement_repository.go
│   │   │   ├── achievement_repository_test.go
│   │   │   ├── biometric_repository.go
│   │   │   ├── biometric_repository_test.go
│   │   │   ├── body_composition_repository.go
│   │   │   ├── body_composition_repository_test.go
│   │   │   ├── delta_store.go
│   │   │   ├── delta_store_test.go
│   │   │   ├── device_client.go
│   │   │   ├── device_client_test.go
│   │   │   ├── doc.go
│   │   │   ├── email_verification_repository.go
│   │   │   ├── email_verification_repository_test.go
│   │   │   ├── external_secrets_repository.go
│   │   │   ├── external_secrets_repository_test.go
│   │   │   ├── gateway_repository.go
│   │   │   ├── health_condition_repository.go
│   │   │   ├── health_condition_repository_test.go
│   │   │   ├── invite_repository.go
│   │   │   ├── invite_repository_test.go
│   │   │   ├── menstrual_repository.go
│   │   │   ├── menstrual_repository_test.go
│   │   │   ├── migration.go
│   │   │   ├── migration_test.go
│   │   │   ├── pgsodium_user_repository.go
│   │   │   ├── pgsodium_user_repository_test.go
│   │   │   ├── profile_repository.go
│   │   │   ├── profile_repository_test.go
│   │   │   ├── query_helpers.go
│   │   │   ├── refresh_token_repository.go
│   │   │   ├── refresh_token_repository_test.go
│   │   │   ├── training_helpers.go
│   │   │   ├── training_repository.go
│   │   │   ├── training_repository_test.go
│   │   │   ├── user_repository.go
│   │   │   └── user_repository_test.go
│   │   └── shared/
│   │       ├── biometric_queries.go
│   │       ├── biometric_queries_test.go
│   │       ├── db_errors.go
│   │       ├── db_errors_test.go
│   │       ├── doc.go
│   │       ├── training_helpers.go
│   │       └── training_queries.go
│   ├── resilience/
│   │   ├── circuit_breaker.go
│   │   ├── circuit_breaker_coverage_test.go
│   │   ├── circuit_breaker_test.go
│   │   ├── grpc_interceptor.go
│   │   └── grpc_interceptor_test.go
│   ├── sanitize/
│   │   ├── fuzz_test.go
│   │   ├── sanitize.go
│   │   └── sanitize_test.go
│   ├── server/
│   │   ├── doc.go
│   │   ├── lifecycle.go
│   │   └── lifecycle_test.go
│   ├── telemetry/
│   │   ├── grpc.go
│   │   ├── grpc_test.go
│   │   ├── http.go
│   │   ├── http_test.go
│   │   ├── telemetry_test.go
│   │   ├── trace.go
│   │   └── trace_test.go
│   ├── templates/
│   │   ├── training_templates.go
│   │   └── training_templates_test.go
│   ├── testcontainers/
│   │   ├── containers.go
│   │   ├── containers_test.go
│   │   └── smoke_test.go
│   ├── totp/
│   │   ├── totp_service.go
│   │   └── totp_service_test.go
│   ├── validator/
│   │   ├── biometric.go
│   │   ├── helpers.go
│   │   ├── training.go
│   │   ├── user.go
│   │   └── validator_test.go
│   └── webhook/
│       ├── handler.go
│       ├── handler_coverage_test.go
│   │   ├── storage.go
│   │   ├── storage_close_error_test.go
│   │   ├── storage_test.go
│   │   ├── types.go
│   │   ├── validator.go
│   │   └── webhook_test.go
├── load-test.k6                       # нагрузочный тест (k6)
├── models/                            # обучённые модели ML
│   ├── classifier.pkl                 # бинарный файл классификатора
│   ├── classifier_golden.json         # эталонные предсказания классификатора
│   ├── classifier_scaler.json         # скейлер классификатора
│   ├── classifier_trees.json          # деревья бустинга классификатора
│   ├── classifier_weights.json        # веса классификатора
│   ├── gan_generator.pt               # модель генератора GAN (PyTorch)
│   ├── gan_history.json               # история обучения GAN
│   ├── gan_norm_params.json           # параметры нормализации GAN
│   └── train_metrics.json             # метрики обучения классификатора
├── renovate.json                      # конфигурация Renovate (автообновление зависимостей)
├── scripts/                           # скрипты сборки, деплоя и утилиты
│   ├── api-test.py                    # скрипт тестирования API
│   ├── backup-db-with-minio.sh        # бэкап базы данных в MinIO
│   ├── build_training_plans_from_gym.py  # сборка планов тренировок из датасета Gym Members
│   ├── chaos-test-all.sh              # тест устойчивости ко всем сервисам
│   ├── chaos-test-postgres.sh         # тест устойчивости PostgreSQL
│   ├── chaos-test-valkey.sh           # тест устойчивости Valkey
│   ├── chaos-test-vault.sh            # тест устойчивости Vault
│   ├── ci/                            # скрипты CI/CD
│   │   ├── build/
│   │   │   └── build-push.sh          # сборка и отправка образов
│   │   ├── deploy/
│   │   │   ├── deploy-production.sh   # развёртывание на продакшн
│   │   │   ├── deploy-vps.sh          # развёртывание на VPS
│   │   │   ├── k8s-setup.sh           # настройка k3s кластера
│   │   │   └── vps-provision.sh       # подготовка VPS
│   │   ├── lib/                       # общие библиотеки скриптов CI
│   │   │   ├── ci-helpers.sh
│   │   │   ├── github.sh
│   │   │   ├── images.sh
│   │   │   ├── k8s.sh
│   │   │   ├── network.sh
│   │   │   ├── secrets.sh
│   │   │   └── utils.sh
│   │   ├── notify/
│   │   │   └── telegram-digest.py     # отправка дайджеста в Telegram
│   │   ├── security/
│   │   │   ├── osv_ignore_sync.py     # синхронизация игнорирования OSV
│   │   │   └── security.sh            # скрипт проверки безопасности
│   │   ├── steps/                     # шаги конвейера CI
│   │   │   ├── ci-01.sh ... ci-17.sh   # шаги конвейера CI
│   │   │   ├── preview-01.sh ... preview-08.sh  # шаги конвейера preview-окружений
│   │   │   └── test/                  # шаги тестирования CI
│   │       ├── coverage-check.sh
│   │       ├── docs-01.sh ... docs-09.sh   # шаги проверки документации
│   │       ├── docs-validate-secondary.sh
│   │       ├── docs-validate.sh
│   │       ├── lint.sh
│   │       ├── test.sh
│   │       └── verify.sh
│   ├── cleanup_raw_datasets.py        # очистка сырых датасетов
│   ├── csp-check.sh                   # проверка Content Security Policy
│   ├── edf_reader.py                  # чтение файлов EDF (носимые устройства)
│   ├── export_go_model.py             # экспорт модели классификатора в формат Go
│   ├── export_menu_food.py            # экспорт данных о еде из меню
│   ├── load-test.py                   # скрипт нагрузочного тестирования
│   ├── ml-e2e.py                      # скрипт сквозного тестирования ML
│   ├── oncall-bot/                    # сервис оповещений дежурному
│   │   ├── Dockerfile                 # образ сервиса оповещений
│   │   ├── main.py                    # точка входа сервиса оповещений
│   │   └── requirements.txt           # зависимости Python
│   ├── pgp-setup.sh                   # настройка PGP-ключей
│   ├── pre-commit                     # хуки pre-commit
│   ├── prepare_classifier_dataset.py  # подготовка датасета классификатора
│   ├── prepare_food_datasets.py       # подготовка датасетов питания
│   ├── prepare_menstrual_datasets.py  # подготовка датасетов менструальных циклов
│   ├── prepare_raw_datasets.py        # подготовка сырых датасетов
│   ├── prepare_sleep_datasets.py      # подготовка датасетов сна
│   ├── proto.sh                       # генерация кода из protobuf
│   ├── restore-db.sh                  # восстановление базы данных
│   ├── restore-to-clone.sh            # восстановление базы в клон
│   ├── simulate_wearable.py           # симуляция носимого устройства
│   ├── ssh-retry.sh                   # утилита повторных попыток SSH
│   ├── train_classifier.py            # обучение классификатора
│   ├── train_classifier_linear.py     # обучение классификатора (линейная версия)
│   └── upload-wal-to-minio.sh         # загрузка WAL-архива в MinIO
├── sonar-project.properties           # конфигурация SonarQube Cloud
├── trivy.yaml                         # конфигурация Trivy (сканирование уязвимостей)
└── web/                               # фронтенд (React)
    ├── .npmrc                         # конфигурация npm
    ├── Dockerfile                     # образ фронтенда
    ├── biome.json                     # конфигурация Biome (линтер/форматтер)
    ├── index.html                     # точка входа HTML
    ├── package-lock.json              # блокировка зависимостей Node
    ├── package.json                   # зависимости Node
    ├── playwright.config.ts           # конфигурация Playwright (E2E тесты)
    ├── src/
    │   ├── App.jsx                    # главный компонент React
    │   ├── App.test.jsx               # тесты App
    │   ├── components/                # переиспользуемые компоненты
    │   │   ├── AuthLayout.jsx
    │   │   ├── AuthLayout.test.jsx
    │   │   ├── Captcha.jsx
    │   │   ├── Captcha.test.jsx
    │   │   ├── CookieConsent.jsx
    │   │   ├── CookieConsent.test.jsx
    │   │   ├── EmptyState.jsx
    │   │   ├── ErrorBoundary.jsx
    │   │   ├── ErrorBoundary.test.jsx
    │   │   ├── ListItem.jsx
    │   │   ├── MetricCard.jsx
    │   │   ├── MetricCard.test.jsx
    │   │   ├── Modal.jsx
    │   │   ├── Modal.test.jsx
    │   │   ├── MonthSwitcher.jsx
    │   │   ├── Panel.jsx
    │   │   ├── PlaceMap.jsx
    │   │   ├── PlaceMap.test.jsx
    │   │   ├── SectionHeader.jsx
    │   │   ├── SectionHeader.test.jsx
    │   │   ├── Toast.jsx
    │   │   ├── Toast.test.jsx
    │   │   ├── WaterTracker.jsx
    │   │   └── WorkoutSession.jsx
    │   │   └── WorkoutSession.test.jsx
    │   ├── contexts/                  # контексты React
    │   │   ├── AppContext.jsx
    │   │   └── AppContext.test.jsx
    │   ├── data/
    │   │   └── surveyQuestions.js     # вопросы опроса онбординга
    │   ├── hooks/                     # пользовательские хуки React
    │   │   ├── useAI.js
    │   │   ├── useAI.test.js
    │   │   ├── useAuth.js
    │   │   ├── useAuth.test.js
    │   │   ├── useCalendar.js
    │   │   ├── useCalendar.test.js
    │   │   ├── useHealth.js
    │   │   ├── useHealth.test.js
    │   │   ├── useNavigation.js
    │   │   ├── useNavigation.test.js
    │   │   ├── useNutrition.js
    │   │   ├── useNutrition.test.js
    │   │   ├── useProfile.js
    │   │   ├── useProfile.test.js
    │   │   ├── useSettings.js
    │   │   ├── useSettings.test.js
    │   │   ├── useStories.js
    │   │   ├── useStories.test.js
    │   │   ├── useSurvey.js
    │   │   ├── useSurvey.test.js
    │   │   ├── useTraining.js
    │   │   ├── useTraining.test.js
    │   │   ├── useUI.js
    │   │   └── useUI.test.js
    │   ├── index.css                  # глобальные стили CSS
    │   ├── main.jsx                   # точка входа React
    │   ├── reducers/                  # редюкеры управления состоянием
    │   │   ├── appReducer.js
    │   │   ├── appReducer.test.js
    │   │   ├── appState.js
    │   │   └── appState.test.js
    │   ├── screens/                   # экраны приложения
    │   │   ├── AI.jsx
    │   │   ├── AI.test.jsx
    │   │   ├── Achievements.jsx
    │   │   ├── Achievements.test.jsx
    │   │   ├── Body.jsx
    │   │   ├── Body.test.jsx
    │   │   ├── Calendar.jsx
    │   │   ├── Calendar.test.jsx
    │   │   ├── Confirm.jsx
    │   │   ├── Confirm.test.jsx
    │   │   ├── Home.jsx
    │   │   ├── Home.test.jsx
    │   │   ├── Integrations.jsx
    │   │   ├── Integrations.test.jsx
    │   │   ├── Landing.jsx
    │   │   ├── Landing.test.jsx
    │   │   ├── Leaderboard.jsx
    │   │   ├── Leaderboard.test.jsx
    │   │   ├── Legal.jsx
    │   │   ├── Legal.test.jsx
    │   │   ├── Login.jsx
    │   │   ├── Login.test.jsx
    │   │   ├── Menstrual.jsx
    │   │   ├── Menstrual.test.jsx
    │   │   ├── Nutrition.jsx
    │   │   ├── Nutrition.test.jsx
    │   │   ├── Profile.jsx
    │   │   ├── Profile.test.jsx
    │   │   ├── Register.jsx
    │   │   ├── Register.test.jsx
    │   │   ├── Reset.jsx
    │   │   ├── Reset.test.jsx
    │   │   ├── Survey.jsx
    │   │   ├── Survey.test.jsx
    │   │   ├── Training.jsx
    │   │   ├── Training.test.jsx
    │   │   ├── TwoFASetup.jsx
    │   │   ├── TwoFASetup.test.jsx
    │   │   ├── TwoFAVerify.jsx
    │   │   └── TwoFAVerify.test.jsx
    │   ├── services/                  # сервисный слой фронтенда
    │   │   ├── api.js                 # клиент API
    │   │   ├── api.test.js            # тесты клиента API
    │   │   ├── storage.js             # работа с локальным хранилищем
    │   │   └── storage.test.js        # тесты хранилища
    │   ├── test/
    │   │   └── setup.js               # настройка тестового окружения
    │   ├── types.d.ts                 # объявления типов TypeScript
    │   ├── utils/                     # утилиты фронтенда
    │   │   ├── backendRequest.js
    │   │   ├── backendRequest.test.js
    │   │   ├── biometrics.js
    │   │   ├── helpers.js
    │   │   ├── helpers.test.js
    │   │   ├── i18n.js
    │   │   ├── i18n.test.js
    │   │   ├── pathSegment.js
    │   │   ├── pathSegment.test.js
    │   │   └── profanity.js
    │   └── vite-env.d.ts              # объявления типов Vite
    ├── static/                        # статические файлы фронтенда
    │   ├── errors/                    # страницы ошибок (403, 404, 500)
    │   ├── fontawesome/               # шрифты и стили FontAwesome
    │   ├── fonts/                     # шрифты (BarlowCondensed, Manrope)
    │   ├── images/                    # изображения и иконки
    │   │   ├── ai.jpg
    │   │   ├── avatar-1.jpg ... avatar-6.jpg
    │   │   ├── logo.jpg
    │   │   ├── meal-*.jpg             # изображения блюд
    │   │   └── logo/                  # логотип
    │   └── tests/
    │       └── e2e/
    │           └── app.spec.ts        # сквозной E2E тест Playwright
    ├── tsconfig.json                  # конфигурация TypeScript
    ├── vite.config.js                 # конфигурация Vite
    └── vitest.config.js               # конфигурация Vitest (тестирование)
```

---

## 6. Описание ключевых компонентов

### 6.1.Backend (Go)

| Компонент | Путь | Назначение |
| ----------- | ------ | ------------ |
| Gateway | `cmd/gateway/` | Точка входа, аутентификация, маршрутизация, �б-хуки, мобилка API |
| User Service | `cmd/user-service/` | Управление пользователями, профилями, инвайтами |
| Training Service | `cmd/training-service/` | Генерация и управление тренировочными планами |
| Classifier | `cmd/classifier/` | ML-классификатор состояния (Hybrid Boosting + Rules) |
| ML Generator | `cmd/ml_generator/` | Генерация планов через условную ГАН |
| Biometric Service | `cmd/biometric-service/` | Приём и хранение биометрии |
| Device Aggregator | `cmd/device-aggregator/` | Агрегация данных с носимых устройств (OpenWearables) |
| Data Processor | `cmd/data-processor/` | Обработка и трансформация данных |

### 6.2. Фронтенд (React)

Директория `web/` содержит React-приложение:

- `src/components/` — переиспользуемые UI-компоненты
- `src/hooks/` — пользовательские хуки (useAuth, useProfile, useTraining и др.)
- `src/screens/` — экраны приложения (Login, Home, Training, Nutrition и др.)
- `src/services/api.js` — клиент для взаимодействия с бэкенд-API

### 6.3. Инфраструктура (Kubernetes/k3s)

Директория `configs/k8s/` содержит все манифесты:

- Манифесты Deployment, Service, Role, RoleBinding для каждого микросервиса
- NetworkPolicies для сегментации трафика
- ResourceQuota и LimitRange для ограничения ресурсов
- Конфигурации мониторинга (Prometheus, Loki, Grafana, Jaeger, OpenTelemetry)
- Cert-manager и ClusterIssuer для TLS-сертификатов

### 6.4. Модели ML (директория `models/`)

| Файл | Описание |
| ------ | ---------- |
| `classifier.pkl` | Обученный классификатор состояния |
| `classifier_trees.json` | Деревья бустинга (350 деревьев) |
| `classifier_scaler.json` | Параметры нормализации |
| `gan_generator.pt` | Модель генератора GAN (PyTorch) |
| `train_metrics.json` | Метрики обучения (точность 0.9997) |

---

## 7. Экономическая эффективность

| Метрика | Значение |
| --------- | ---------- |
| Затраты на разработку | 466 960 руб. |
| Внедрение | 68 400 руб. |
| Первоначальные вложения | 535 360 руб. |
| Годовые эксплуатационные расходы | 288 000 руб. |
| Чистый годовой эффект | 468 000 руб. |
| ROI | ~87,4 % |
| Срок окупаемости | ~13,7 месяцев |

---
