# FitPulse — структура проекта и архитектура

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

## 3. Диаграмма развёртывания

```mermaid
graph TB
    TS[Tailscale Funnel] --> N[NodePort 30081]
    N --> GW[gateway Deployment]
    GW --> K8S[k3s: 12 deployments]
    K8S --> PG[(postgres StatefulSet)]
    K8S --> RM[rabbitmq StatefulSet]
    K8S --> VK[valkey]
    K8S --> ING[ingress-nginx]
```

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

## 5. Структура проекта

```text
.
├── cmd/
│   ├── admin-cli/
│   │   └── main.go  # точка входа сервиса
│   ├── biometric-service/
│   │   ├── biometric_service_coverage_test.go  # тесты
│   │   ├── biometric_service_integration_test.go  # тесты
│   │   ├── biometric_service_test.go  # тесты
│   │   ├── biometric_service_unit_test.go  # тесты
│   │   ├── main.go  # точка входа сервиса
│   │   └── main_helpers_test.go  # тесты
│   ├── classifier/
│   │   ├── Dockerfile  # образ gateway
│   │   ├── classifier_integration_test.go  # тесты
│   │   ├── classifier_test.go  # тесты
│   │   ├── classifier_unit_test.go  # тесты
│   │   ├── dataset_dump.go  # дамп датасета
│   │   ├── dataset_dump_extra_test.go  # тесты
│   │   ├── dataset_dump_test.go  # тесты
│   │   ├── db.go  # подключение к БД
│   │   ├── db_test.go  # тесты
│   │   ├── main.go  # точка входа сервиса
│   │   ├── model_quality_test.go  # тесты
│   │   ├── onnx_classifier.go  # загрузка ONNX
│   │   ├── onnx_classifier_test.go  # тесты
│   │   ├── personal_delta.go  # дельта Δ_u
│   │   ├── personal_delta_test.go  # тесты
│   │   ├── temperature_test.go  # тесты
│   │   └── tree_model.go  # инференс ансамбля
│   ├── data-processor/
│   │   ├── data_processor_integration_test.go  # тесты
│   │   ├── data_processor_test.go  # тесты
│   │   ├── data_processor_unit_test.go  # тесты
│   │   └── main.go  # точка входа сервиса
│   ├── device-aggregator/
│   │   ├── Dockerfile  # образ gateway
│   │   ├── main.go  # точка входа сервиса
│   │   ├── webhooks.go  # веб-хуки
│   │   └── webhooks_test.go  # тесты
│   ├── gan-service/
│   │   ├── Dockerfile  # образ gateway
│   │   ├── main.go  # точка входа сервиса
│   │   └── requirements.txt
│   ├── gateway/
│   │   ├── Dockerfile  # образ gateway
│   │   ├── captcha.go  # Turnstile
│   │   ├── captcha_test.go  # тесты
│   │   ├── email_confirm_test.go  # тесты
│   │   ├── gateway_integration_test.go  # тесты
│   │   ├── gateway_test.go  # тесты
│   │   ├── gateway_unit_test.go  # тесты
│   │   ├── handlers_account.go  # удаление аккаунта
│   │   ├── handlers_account_test.go  # тесты
│   │   ├── handlers_auth.go  # аутентификация
│   │   ├── handlers_auth_test.go  # тесты
│   │   ├── handlers_biometric.go  # биометрия
│   │   ├── handlers_biometric_test.go  # тесты
│   │   ├── handlers_catalog_test.go  # тесты
│   │   ├── handlers_chat.go  # чат/меню
│   │   ├── handlers_chat_test.go  # тесты
│   │   ├── handlers_csp_report.go  # отчёты CSP
│   │   ├── handlers_csp_report_test.go  # тесты
│   │   ├── handlers_dishes.go  # каталог блюд
│   │   ├── handlers_friends.go
│   │   ├── handlers_health.go  # здоровье
│   │   ├── handlers_health_features.go  # показатели здоровья
│   │   ├── handlers_health_features_test.go  # тесты
│   │   ├── handlers_health_test.go  # тесты
│   │   ├── handlers_ml_feedback.go  # обратная связь ML
│   │   ├── handlers_ml_feedback_test.go  # тесты
│   │   ├── handlers_ml_test.go  # тесты
│   │   ├── handlers_password.go  # смена пароля
│   │   ├── handlers_password_test.go  # тесты
│   │   ├── handlers_profile.go  # профиль
│   │   ├── handlers_profile_test.go  # тесты
│   │   ├── handlers_report.go  # жалобы
│   │   ├── handlers_report_test.go  # тесты
│   │   ├── handlers_simple.go  # nutrition_meals CRUD
│   │   ├── handlers_simple_db_test.go  # тесты
│   │   ├── handlers_simple_store_test.go  # тесты
│   │   ├── handlers_simple_test.go  # тесты
│   │   ├── handlers_social.go  # друзья/лидерборд
│   │   ├── handlers_social_test.go  # тесты
│   │   ├── handlers_survey.go  # опрос
│   │   ├── handlers_survey_test.go  # тесты
│   │   ├── handlers_test.go  # тесты
│   │   ├── handlers_training.go  # тренировки
│   │   ├── handlers_training_test.go  # тесты
│   │   ├── helpers.go  # константы
│   │   ├── helpers_test.go  # тесты
│   │   ├── main.go  # точка входа сервиса
│   │   ├── main_helpers_test.go  # тесты
│   │   ├── ml_helpers.go  # ML-payload
│   │   ├── ml_helpers_test.go  # тесты
│   │   ├── mocks_test.go  # тесты
│   │   ├── openwearables_proxy_test.go  # тесты
│   │   ├── routes_test.go  # тесты
│   │   ├── static.go  # раздача SPA
│   │   └── static_test.go  # тесты
│   ├── hash-password/
│   │   └── main.go  # точка входа сервиса
│   ├── ml_generator/
│   │   ├── gan_model.py  # архитектура GAN
│   │   ├── gan_train.py  # обучение GAN
│   │   └── gan_train_test.py
│   ├── training-service/
│   │   ├── gan_integration_test.go  # тесты
│   │   ├── main.go  # точка входа сервиса
│   │   ├── main_helpers_test.go  # тесты
│   │   ├── resolve_classification_test.go  # тесты
│   │   ├── training_service_integration_test.go  # тесты
│   │   ├── training_service_test.go  # тесты
│   │   └── training_service_unit_test.go  # тесты
│   └── user-service/
│       ├── main.go  # точка входа сервиса
│       ├── main_helpers_test.go  # тесты
│       ├── user_service_integration_test.go  # тесты
│       ├── user_service_test.go  # тесты
│       ├── user_service_unit_test.go  # тесты
│       └── yandex_auth_test.go  # тесты
├── internal/
│   ├── apperrors/
│   │   ├── apperrors.go
│   │   ├── apperrors_test.go  # тесты
│   │   └── errors.go
│   ├── architecture/
│   │   └── architecture_test.go  # тесты
│   ├── audit/
│   │   ├── audit.go
│   │   └── audit_test.go  # тесты
│   ├── auth/
│   │   ├── claims/
│   │   │   └── claims.go
│   │   ├── jwt/
│   │   │   ├── adapter.go
│   │   │   ├── adapter_test.go  # тесты
│   │   │   ├── jwt.go
│   │   │   └── jwt_test.go  # тесты
│   │   └── password/
│   │       ├── argon2id.go
│   │       └── argon2id_test.go  # тесты
│   ├── cache/
│   │   ├── cache.go
│   │   ├── cache_test.go  # тесты
│   │   ├── session.go
│   │   └── session_test.go  # тесты
│   ├── chat/
│   │   ├── faq.go
│   │   ├── faq_test.go  # тесты
│   │   ├── food_data.json
│   │   ├── food_db.go
│   │   ├── menu.go
│   │   ├── menu_profile.go
│   │   ├── menu_profile_extra_test.go  # тесты
│   │   ├── menu_profile_test.go  # тесты
│   │   └── menu_test.go  # тесты
│   ├── config/
│   │   ├── config.go
│   │   ├── config_test.go  # тесты
│   │   ├── env.go
│   │   ├── env_test.go  # тесты
│   │   ├── limits.go
│   │   ├── limits_test.go  # тесты
│   │   ├── viper.go
│   │   └── viper_test.go  # тесты
│   ├── contract/
│   │   └── contract_test.go  # тесты
│   ├── crypto/
│   │   ├── fuzz_test.go  # тесты
│   │   ├── totp_crypto.go
│   │   └── totp_crypto_test.go  # тесты
│   ├── db/
│   │   ├── db.go  # подключение к БД
│   │   ├── db_test.go  # тесты
│   │   ├── pgp.go
│   │   ├── pgp_test.go  # тесты
│   │   ├── pgsodium.go
│   │   └── pgsodium_test.go  # тесты
│   ├── domain/
│   │   ├── entity/
│   │   │   ├── external_secret.go
│   │   │   └── user.go  # сущности
│   │   ├── port/
│   │   │   ├── auth.go
│   │   │   ├── device.go
│   │   │   └── repository.go  # интерфейсы репозиториев
│   │   └── service/
│   │       ├── biometric_service.go  # логика биометрии
│   │       ├── biometric_service_test.go  # тесты
│   │       ├── service.go  # интерфейсы сервисов
│   │       ├── training_service.go  # логика тренировок
│   │       ├── training_service_test.go  # тесты
│   │       ├── user_service.go  # логика пользователей
│   │       └── user_service_test.go  # тесты
│   ├── email/
│   │   ├── email.css
│   │   ├── email.go
│   │   ├── email_test.go  # тесты
│   │   ├── password_reset.go
│   │   ├── password_reset.html
│   │   ├── password_reset_test.go  # тесты
│   │   ├── task.go
│   │   ├── task_test.go  # тесты
│   │   └── verification.html
│   ├── grpc/
│   │   ├── grpc.go
│   │   ├── grpc_test.go  # тесты
│   │   └── tls.go
│   ├── logger/
│   │   ├── logger.go
│   │   ├── logger_test.go  # тесты
│   │   └── observer_test_helper_test.go  # тесты
│   ├── metrics/
│   │   ├── class_names.go
│   │   ├── extended.go
│   │   ├── metrics.go
│   │   ├── metrics_test.go  # тесты
│   │   ├── rpc.go
│   │   └── rpc_test.go  # тесты
│   ├── middleware/
│   │   ├── context_keys.go
│   │   ├── correlation.go
│   │   ├── correlation_test.go  # тесты
│   │   ├── cors.go
│   │   ├── error_handler.go
│   │   ├── error_handler_test.go  # тесты
│   │   ├── error_pages.go
│   │   ├── error_pages_test.go  # тесты
│   │   ├── grpc_auth.go
│   │   ├── grpc_auth_test.go  # тесты
│   │   ├── middleware.go
│   │   ├── middleware_test.go  # тесты
│   │   ├── nonce_inject.go
│   │   ├── nonce_inject_test.go  # тесты
│   │   ├── observer_test_helper_test.go  # тесты
│   │   ├── privilege.go
│   │   ├── privilege_test.go  # тесты
│   │   ├── ratelimit.go
│   │   ├── ratelimit_test.go  # тесты
│   │   ├── security_headers.go
│   │   └── security_headers_test.go  # тесты
│   ├── planner/
│   │   ├── engine.go
│   │   ├── engine_test.go  # тесты
│   │   ├── gan.go
│   │   ├── gan_test.go  # тесты
│   │   ├── personalize.go
│   │   ├── personalize_extra_test.go  # тесты
│   │   └── personalize_test.go  # тесты
│   ├── profanity/
│   │   ├── profanity.go
│   │   └── profanity_test.go  # тесты
│   ├── queue/
│   │   ├── dlq.go
│   │   ├── dlq_test.go  # тесты
│   │   ├── interface.go
│   │   ├── queue.go
│   │   ├── queue_metrics_test.go  # тесты
│   │   └── queue_test.go  # тесты
│   ├── repository/
│   │   ├── pgx/
│   │   │   ├── biometric_repository.go
│   │   │   ├── biometric_repository_test.go  # тесты
│   │   │   ├── device_repository.go
│   │   │   ├── device_repository_test.go  # тесты
│   │   │   ├── interfaces.go
│   │   │   ├── survey_repository.go
│   │   │   ├── survey_repository_test.go  # тесты
│   │   │   ├── training_repository.go
│   │   │   └── training_repository_test.go  # тесты
│   │   ├── postgres/
│   │   │   ├── achievement_repository.go
│   │   │   ├── achievement_repository_test.go  # тесты
│   │   │   ├── biometric_repository.go
│   │   │   ├── biometric_repository_test.go  # тесты
│   │   │   ├── body_composition_repository.go
│   │   │   ├── body_composition_repository_test.go  # тесты
│   │   │   ├── delta_store.go
│   │   │   ├── delta_store_test.go  # тесты
│   │   │   ├── device_client.go
│   │   │   ├── device_client_test.go  # тесты
│   │   │   ├── doc.go
│   │   │   ├── email_verification_repository.go
│   │   │   ├── email_verification_repository_test.go  # тесты
│   │   │   ├── external_secrets_repository.go
│   │   │   ├── external_secrets_repository_test.go  # тесты
│   │   │   ├── gateway_repository.go
│   │   │   ├── health_condition_repository.go
│   │   │   ├── health_condition_repository_test.go  # тесты
│   │   │   ├── invite_repository.go
│   │   │   ├── invite_repository_test.go  # тесты
│   │   │   ├── menstrual_repository.go
│   │   │   ├── menstrual_repository_test.go  # тесты
│   │   │   ├── migration.go
│   │   │   ├── migration_test.go  # тесты
│   │   │   ├── pgsodium_user_repository.go
│   │   │   ├── pgsodium_user_repository_test.go  # тесты
│   │   │   ├── profile_repository.go
│   │   │   ├── profile_repository_test.go  # тесты
│   │   │   ├── query_helpers.go
│   │   │   ├── refresh_token_repository.go
│   │   │   ├── refresh_token_repository_test.go  # тесты
│   │   │   ├── training_helpers.go
│   │   │   ├── training_repository.go
│   │   │   ├── training_repository_test.go  # тесты
│   │   │   ├── user_repository.go
│   │   │   └── user_repository_test.go  # тесты
│   │   └── shared/
│   │       ├── biometric_queries.go
│   │       ├── biometric_queries_test.go  # тесты
│   │       ├── db_errors.go
│   │       ├── db_errors_test.go  # тесты
│   │       ├── doc.go
│   │       ├── training_helpers.go
│   │       ├── training_helpers_test.go  # тесты
│   │       └── training_queries.go
│   ├── resilience/
│   │   ├── circuit_breaker.go
│   │   ├── circuit_breaker_coverage_test.go  # тесты
│   │   ├── circuit_breaker_test.go  # тесты
│   │   ├── grpc_interceptor.go
│   │   └── grpc_interceptor_test.go  # тесты
│   ├── sanitize/
│   │   ├── fuzz_test.go  # тесты
│   │   ├── sanitize.go
│   │   └── sanitize_test.go  # тесты
│   ├── server/
│   │   ├── doc.go
│   │   ├── lifecycle.go
│   │   └── lifecycle_test.go  # тесты
│   ├── telemetry/
│   │   ├── grpc.go
│   │   ├── grpc_test.go  # тесты
│   │   ├── http.go
│   │   ├── http_test.go  # тесты
│   │   ├── telemetry_test.go  # тесты
│   │   ├── trace.go
│   │   └── trace_test.go  # тесты
│   ├── templates/
│   │   ├── training_templates.go
│   │   └── training_templates_test.go  # тесты
│   ├── testcontainers/
│   │   ├── containers.go
│   │   ├── containers_test.go  # тесты
│   │   └── smoke_test.go  # тесты
│   ├── totp/
│   │   ├── totp_service.go
│   │   └── totp_service_test.go  # тесты
│   ├── validator/
│   │   ├── biometric.go
│   │   ├── helpers.go  # константы
│   │   ├── training.go
│   │   ├── user.go  # сущности
│   │   └── validator_test.go  # тесты
│   └── webhook/
│       ├── handler.go
│       ├── handler_coverage_test.go  # тесты
│       ├── storage.go
│       ├── storage_close_error_test.go  # тесты
│       ├── storage_test.go  # тесты
│       ├── types.go
│       ├── validator.go
│       └── webhook_test.go  # тесты
├── web/src/
│   ├── App.jsx  # корневой компонент
│   ├── App.test.jsx  # тесты
│   ├── components/
│   │   ├── AuthLayout.jsx
│   │   ├── AuthLayout.test.jsx  # тесты
│   │   ├── Captcha.jsx
│   │   ├── Captcha.test.jsx  # тесты
│   │   ├── CookieConsent.jsx
│   │   ├── CookieConsent.test.jsx  # тесты
│   │   ├── EmptyState.jsx
│   │   ├── ErrorBoundary.jsx
│   │   ├── ErrorBoundary.test.jsx  # тесты
│   │   ├── ListItem.jsx
│   │   ├── MetricCard.jsx
│   │   ├── MetricCard.test.jsx  # тесты
│   │   ├── Modal.jsx
│   │   ├── Modal.test.jsx  # тесты
│   │   ├── MonthSwitcher.jsx
│   │   ├── Panel.jsx
│   │   ├── PlaceMap.jsx
│   │   ├── PlaceMap.test.jsx  # тесты
│   │   ├── SectionHeader.jsx
│   │   ├── SectionHeader.test.jsx  # тесты
│   │   ├── Toast.jsx
│   │   ├── Toast.test.jsx  # тесты
│   │   ├── WaterTracker.jsx
│   │   ├── WorkoutSession.jsx
│   │   └── WorkoutSession.test.jsx  # тесты
│   ├── contexts/
│   │   ├── AppContext.jsx  # глобальное состояние
│   │   └── AppContext.test.jsx  # тесты
│   ├── data/
│   │   └── surveyQuestions.js
│   ├── hooks/
│   │   ├── useAI.js
│   │   ├── useAI.test.js  # тесты
│   │   ├── useAuth.js
│   │   ├── useAuth.test.js  # тесты
│   │   ├── useCalendar.js
│   │   ├── useCalendar.test.js  # тесты
│   │   ├── useHealth.js
│   │   ├── useHealth.test.js  # тесты
│   │   ├── useNavigation.js
│   │   ├── useNavigation.test.js  # тесты
│   │   ├── useNutrition.js
│   │   ├── useNutrition.test.js  # тесты
│   │   ├── useProfile.js
│   │   ├── useProfile.test.js  # тесты
│   │   ├── useSettings.js
│   │   ├── useSettings.test.js  # тесты
│   │   ├── useStories.js
│   │   ├── useStories.test.js  # тесты
│   │   ├── useSurvey.js
│   │   ├── useSurvey.test.js  # тесты
│   │   ├── useTraining.js
│   │   ├── useTraining.test.js  # тесты
│   │   ├── useUI.js
│   │   └── useUI.test.js  # тесты
│   ├── index.css
│   ├── main.jsx  # точка входа
│   ├── reducers/
│   │   ├── appReducer.js  # reducer
│   │   ├── appReducer.test.js  # тесты
│   │   ├── appState.js  # состояние
│   │   └── appState.test.js  # тесты
│   ├── screens/
│   │   ├── AI.jsx
│   │   ├── AI.test.jsx  # тесты
│   │   ├── Achievements.jsx
│   │   ├── Achievements.test.jsx  # тесты
│   │   ├── Body.jsx
│   │   ├── Body.test.jsx  # тесты
│   │   ├── Calendar.jsx
│   │   ├── Calendar.test.jsx  # тесты
│   │   ├── Confirm.jsx
│   │   ├── Confirm.test.jsx  # тесты
│   │   ├── Home.jsx
│   │   ├── Home.test.jsx  # тесты
│   │   ├── Integrations.jsx
│   │   ├── Integrations.test.jsx  # тесты
│   │   ├── Landing.jsx
│   │   ├── Landing.test.jsx  # тесты
│   │   ├── Leaderboard.jsx
│   │   ├── Leaderboard.test.jsx  # тесты
│   │   ├── Legal.jsx
│   │   ├── Legal.test.jsx  # тесты
│   │   ├── Login.jsx
│   │   ├── Login.test.jsx  # тесты
│   │   ├── Menstrual.jsx
│   │   ├── Menstrual.test.jsx  # тесты
│   │   ├── Nutrition.jsx
│   │   ├── Nutrition.test.jsx  # тесты
│   │   ├── Profile.jsx
│   │   ├── Profile.test.jsx  # тесты
│   │   ├── Register.jsx
│   │   ├── Register.test.jsx  # тесты
│   │   ├── Reset.jsx
│   │   ├── Reset.test.jsx  # тесты
│   │   ├── Survey.jsx
│   │   ├── Survey.test.jsx  # тесты
│   │   ├── Training.jsx
│   │   ├── Training.test.jsx  # тесты
│   │   ├── TwoFASetup.jsx
│   │   ├── TwoFASetup.test.jsx  # тесты
│   │   ├── TwoFAVerify.jsx
│   │   └── TwoFAVerify.test.jsx  # тесты
│   ├── services/
│   │   ├── api.js  # API-клиент
│   │   ├── api.test.js  # тесты
│   │   ├── storage.js
│   │   └── storage.test.js  # тесты
│   ├── test/
│   │   └── setup.js
│   ├── types.d.ts
│   ├── utils/
│   │   ├── backendRequest.js  # fetch с refresh
│   │   ├── backendRequest.test.js  # тесты
│   │   ├── biometrics.js
│   │   ├── helpers.js
│   │   ├── helpers.test.js  # тесты
│   │   ├── i18n.js
│   │   ├── i18n.test.js  # тесты
│   │   ├── pathSegment.js
│   │   ├── pathSegment.test.js  # тесты
│   │   └── profanity.js
│   └── vite-env.d.ts
├── configs/
│   ├── config.yaml.example
│   └── k8s/
│       ├── base/
│       │   ├── captcha/
│       │   │   ├── configmap.yaml
│       │   │   └── secret.yaml
│       │   ├── cert-manager/
│       │   │   ├── grpc-selfsigned-ca.yaml
│       │   │   ├── kustomization.yaml
│       │   │   ├── namespace.yaml
│       │   │   └── rabbitmq-cert.yaml
│       │   ├── configmap.yaml
│       │   ├── deployments/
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
│       │   ├── elk/
│       │   │   ├── elasticsearch-config.yaml
│       │   │   ├── elasticsearch-init-job.yaml
│       │   │   ├── elasticsearch-service.yaml
│       │   │   ├── elasticsearch-statefulset.yaml
│       │   │   ├── fluent-bit-configmap.yaml
│       │   │   ├── fluent-bit-daemonset.yaml
│       │   │   ├── fluent-bit-networkpolicy.yaml
│       │   │   ├── kibana-deployment.yaml
│       │   │   ├── kibana-service.yaml
│       │   │   ├── kibana-serviceaccount.yaml
│       │   │   ├── kustomization.yaml
│       │   │   ├── logstash-configmap.yaml
│       │   │   ├── logstash-deployment.yaml
│       │   │   ├── logstash-service.yaml
│       │   │   ├── namespace.yaml
│       │   │   └── rbac.yaml
│       │   ├── ingress-nginx/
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
│       │   ├── jobs/
│       │   │   ├── Dockerfile  # образ gateway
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
│       │   ├── monitoring/
│       │   │   ├── alertmanager-config.yaml
│       │   │   ├── alertmanager-deployment.yaml
│       │   │   ├── grafana-dashboards.yaml
│       │   │   ├── grafana-datasources.yaml
│       │   │   ├── grafana-deployment.yaml
│       │   │   ├── grafana-service.yaml
│       │   │   ├── jaeger-deployment.yaml
│       │   │   ├── kustomization.yaml
│       │   │   ├── oncall-bot-deployment.yaml
│       │   │   ├── oncall-bot-service.yaml
│       │   │   ├── oncall-schedule.yaml
│       │   │   ├── opentelemetry-collector.yaml
│       │   │   ├── opentelemetry-configmap.yaml
│       │   │   ├── opentelemetry-service.yaml
│       │   │   ├── prometheus-config.yaml
│       │   │   ├── prometheus-configmap.yaml
│       │   │   ├── prometheus-deployment.yaml
│       │   │   └── prometheus-rbac.yaml
│       │   ├── namespace-database.yaml
│       │   ├── namespace-ml-system.yaml
│       │   ├── namespace.yaml
│       │   ├── network-policies/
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
│       │   ├── policies/
│       │   │   └── opa-gatekeeper.yaml
│       │   ├── rbac/
│       │   │   ├── kustomization.yaml
│       │   │   └── rbac.yaml
│       │   ├── resource-quota.yaml
│       │   ├── secrets/
│       │   │   └── rabbitmq-secret.yaml
│       │   ├── serviceaccount-open-wearables.yaml
│       │   ├── serviceaccount.yaml
│       │   └── services/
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
│       ├── overlays/
│       │   └── production/
│       │       ├── hpa.yaml
│       │       ├── ingress-nginx-tls-role.yaml
│       │       ├── ingress-nginx-watch-namespace-patch.yaml
│       │       └── kustomization.yaml
│       ├── policy/
│       │   ├── disallow-privileged.yaml
│       │   ├── require-readonly-root-filesystem.yaml
│       │   ├── require-resource-limits.yaml
│       │   └── require-run-as-non-root.yaml
│       └── scripts/
│           ├── check-server-health.sh
│           ├── configure-storage-encryption.sh
│           ├── configure-swap.sh
│           ├── fix-dns.sh
│           ├── fix-local-path.sh
│           └── generate-k3s-config.sh
├── scripts/
│   ├── api-test.py
│   ├── backup-db-with-minio.sh
│   ├── build_training_plans_from_gym.py
│   ├── chaos-test-all.sh
│   ├── chaos-test-postgres.sh
│   ├── chaos-test-valkey.sh
│   ├── chaos-test-vault.sh
│   ├── ci/
│   │   ├── build/
│   │   │   └── build-push.sh
│   │   ├── deploy/
│   │   │   ├── deploy-production.sh
│   │   │   ├── deploy-vps.sh
│   │   │   ├── k8s-setup.sh
│   │   │   └── vps-provision.sh
│   │   ├── lib/
│   │   │   ├── ci-helpers.sh
│   │   │   ├── github.sh
│   │   │   ├── images.sh
│   │   │   ├── k8s.sh
│   │   │   ├── network.sh
│   │   │   ├── secrets.sh
│   │   │   └── utils.sh
│   │   ├── notify/
│   │   │   └── telegram-digest.py
│   │   ├── security/
│   │   │   ├── osv_ignore_sync.py
│   │   │   └── security.sh
│   │   ├── steps/
│   │   │   ├── ci-01.sh
│   │   │   ├── ci-02.sh
│   │   │   ├── ci-03.sh
│   │   │   ├── ci-04.sh
│   │   │   ├── ci-05.sh
│   │   │   ├── ci-06.sh
│   │   │   ├── ci-07.sh
│   │   │   ├── ci-08.sh
│   │   │   ├── ci-09.sh
│   │   │   ├── ci-10.sh
│   │   │   ├── ci-11.sh
│   │   │   ├── ci-12.sh
│   │   │   ├── ci-13.sh
│   │   │   ├── ci-14.sh
│   │   │   ├── ci-15.sh
│   │   │   ├── ci-16.sh
│   │   │   ├── ci-17.sh
│   │   │   ├── preview-01.sh
│   │   │   ├── preview-02.sh
│   │   │   ├── preview-03.sh
│   │   │   ├── preview-04.sh
│   │   │   ├── preview-05.sh
│   │   │   ├── preview-06.sh
│   │   │   ├── preview-07.sh
│   │   │   └── preview-08.sh
│   │   └── test/
│   │       ├── coverage-check.sh
│   │       ├── docs-01.sh
│   │       ├── docs-02.sh
│   │       ├── docs-03.sh
│   │       ├── docs-04.sh
│   │       ├── docs-05.sh
│   │       ├── docs-06.sh
│   │       ├── docs-07.sh
│   │       ├── docs-08.sh
│   │       ├── docs-09.sh
│   │       ├── docs-validate-secondary.sh
│   │       ├── docs-validate.sh
│   │       ├── lint.sh
│   │       ├── test.sh
│   │       └── verify.sh
│   ├── cleanup_raw_datasets.py
│   ├── csp-check.sh
│   ├── edf_reader.py
│   ├── export_go_model.py
│   ├── export_menu_food.py
│   ├── load-test.py
│   ├── ml-e2e.py
│   ├── oncall-bot/
│   │   ├── Dockerfile  # образ gateway
│   │   ├── main.py
│   │   └── requirements.txt
│   ├── pgp-setup.sh
│   ├── pre-commit
│   ├── prepare_classifier_dataset.py
│   ├── prepare_food_datasets.py
│   ├── prepare_menstrual_datasets.py
│   ├── prepare_raw_datasets.py
│   ├── prepare_sleep_datasets.py
│   ├── proto.sh
│   ├── restore-db.sh
│   ├── restore-to-clone.sh
│   ├── simulate_wearable.py
│   ├── ssh-retry.sh
│   ├── train_classifier.py
│   ├── train_classifier_linear.py
│   └── upload-wal-to-minio.sh
├── api/
│   ├── proto/
│   │   ├── biometric/
│   │   │   └── biometric.proto
│   │   ├── buf.gen.yaml  # плагины protobuf
│   │   ├── buf.yaml  # конфигурация buf
│   │   ├── training/
│   │   │   └── training.proto
│   │   └── user/
│   │       └── user.proto
│   └── rest/
│       └── swagger.yaml
├── db/
│   └── migrations/
│       └── V1__full_schema.sql
├── go.mod  # зависимости Go
├── Makefile  # команды
├── docker-compose.yml  # локальный запуск
├── sonar-project.properties  # SonarQube Cloud
├── renovate.json  # Renovate
├── SECURITY.md  # политика безопасности
├── README.md  # описание проекта

## 1. Контекстная диаграмма (C4, уровень 1)

```
