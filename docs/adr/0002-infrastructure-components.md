# ADR 0002: Выбор инфраструктурных компонентов — RabbitMQ, логирование (Phase 2: ELK Stack) и Prometheus

## Статус

Принято

## Контекст

Проект требует надёжного асинхронного обмена сообщениями, централизованного логирования и сбора метрик для микросервисной архитектуры с высокой наблюдаемостью и отказоустойчивостью. Необходимо выбрать компоненты, которые production-ready, масштабируемы и хорошо интегрируются с Kubernetes.

В Phase 1 платформа работает на одном VPS (2 vCPU / 4 ГБ RAM), поэтому тяжёлый стек централизованного логирования ELK (Elasticsearch, Logstash, Kibana) и Fluent Bit в текущем развёртывании не используются: сервисы пишут структурированные логи в stdout. Централизованное логирование и audit trail запланированы на Phase 2.

## Решение

Будем использовать:

1. **RabbitMQ 4** — брокер сообщений для асинхронного взаимодействия микросервисов.
    - Назначение: очереди уведомлений, фоновой обработки биометрии, межсервисной синхронизации.
    - Требования: classic queues с DLQ (`<queue-name>.dlq`) через `internal/queue/dlq.go`, persistent storage в StatefulSet, мониторинг глубины очередей через Prometheus alert `RabbitMQQueueDepthHigh`. Quorum queues запланированы на Phase 2.

2. **Логирование**: в Phase 1 сервисы пишут структурированные JSON-логи в stdout. Централизованный сбор логов через ELK Stack (Elasticsearch, Logstash, Kibana) и Fluent Bit вынесен в Phase 2.
    - Retention (Phase 2): Elasticsearch hot tier + archive in S3 (3 года для compliance).

3. **Prometheus + Grafana + Alertmanager** — сбор, хранение, визуализация метрик и алерты.
    - Назначение: мониторинг здоровья сервисов, производительности и бизнес-метрик.
    - Service discovery через Kubernetes annotations; recording rules для SLO метрик (`job:request_error_rate`, `job:request_duration_p95`, `job:slo_error_budget_remaining`).
    - Alertmanager развёрнут с Telegram интеграцией (`telegram-notifications` receiver). Slack/PagerDuty/Grafana OnCall не настроены.

## Последствия

- **Плюсы**: надёжный messaging через RabbitMQ с DLQ; полный стек observability с Prometheus/Grafana/Alertmanager/Telegram; отсутствие тяжёлого ELK на одном VPS в Phase 1.
- **Минусы**: увеличивает сложность деплоя и поддержки, требуется экспертиза в этих инструментах.
- **Риски**: RabbitMQ single node — single point of failure (митигация: quorum queues и clustered deployment в Phase 2). Централизованное хранение логов и audit trail отсутствуют до Phase 2.

## Реализация

- RabbitMQ: StatefulSet с persistent volumes и TLS (self-signed CA через init container), classic queues + DLQ в коде (`internal/queue/dlq.go`). Quorum queues запланированы на Phase 2.
- Логирование: сервисы пишут JSON-логи в stdout; сбор и хранение в ELK/Fluent Bit — Phase 2.
- Мониторинг: Prometheus + Grafana + Alertmanager в namespace `monitoring`. Recording rules для SLO метрик в `configs/k8s/base/monitoring/prometheus-configmap.yaml`. Alertmanager с Telegram интеграцией в `configs/k8s/base/monitoring/alertmanager-config.yaml`.

## Рассмотренные альтернативы

- Kafka вместо RabbitMQ: более масштабируема для high-throughput, но RabbitMQ проще для нашего сценария.
- Loki + Grafana вместо ELK (Phase 2): легче для логов, но ELK предоставляет лучшие возможности поиска и анализа.
- Другие стеки мониторинга: Datadog, New Relic — но Prometheus является open-source и хорошо интегрируется с Kubernetes.
