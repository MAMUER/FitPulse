# Руководство по внесению вклада

Спасибо за интерес к проекту FitPulse! Это руководство поможет понять, как внести вклад в развитие проекта.

## Содержание

1. [С чего начать](#с-чего-начать)
2. [Как внести изменения](#как-внести-изменения)
3. [Стандарты кода](#стандарты-кода)
4. [Тестирование](#тестирование)
5. [Pull Request процесс](#pull-request-процесс)
6. [Code Review](#code-review)
7. [Сообщество и коммуникация](#сообщество-и-коммуникация)

## С чего начать

### Требования для разработки

- **Go**: версия 1.27+ (в `go.mod` и `Makefile` зафиксирована 1.27.5)
- **Python**: версия 3.14+ (для ML-сервисов)
- **Node.js**: версия 26+ (для frontend, см. `.nvmrc`)
- **Docker**: Docker Desktop / Docker Engine с поддержкой BuildKit и `docker compose`
- **Git**: для управления версиями
- **k6** (опционально): для нагрузочных тестов
- **protoc** и плагины (опционально): для генерации кода из `.proto`

### Первая настройка

1. **Fork репозитория** на GitHub.
2. **Клонируйте ваш fork**:

   ```bash
   git clone https://github.com/<ваш-логин>/FitPulse.git
   cd FitPulse
   ```

3. **Добавьте upstream remote** (если работаете через fork):

   ```bash
   git remote add upstream https://github.com/MAMUER/FitPulse.git
   ```

4. **Установите зависимости**:

   ```bash
   go mod tidy
   cd web && npm ci --legacy-peer-deps
   ```

5. **Настройте окружение**:
   - production-секреты и переменные задаются через GitHub Secrets/Variables, а при деплое создаются скриптом `scripts/ci/lib/secrets.sh`;
   - для локального стенда используйте `docker-compose.yml` (см. раздел [Локальный запуск](#локальный-запуск));
   - для интеграционных Go-тестов используется `testcontainers-go` — контейнеры PostgreSQL, Valkey и RabbitMQ поднимаются автоматически при запуске тестов без флага `-short`.

### Локальный запуск

Полный локальный стек поднимается через Docker Compose:

```bash
docker compose up --build
```

Основные сервисы локального стенда:

- Gateway — <http://localhost:8080>;
- frontend (Vite/nginx-образ) — <http://localhost:5173>;
- gRPC: user-service `50051`, biometric-service `50052` (HTTP webhooks `8085`), training-service `50053`;
- HTTP/ML: classifier `8001`, device-aggregator `8083`, gan-service `8004` (метрики `9094`);
- инфраструктура: PostgreSQL `5432`, Valkey `6379`, RabbitMQ `5672` (UI <http://localhost:15672>);
- трассировка: Jaeger UI <http://localhost:16686>, OTLP `4317`/`4318`.

Docker Compose — локальный стенд для разработки; production разворачивается в Kubernetes (`configs/k8s/`) через GitHub Actions. Подробности — в [docs/DEPLOYMENT.md](docs/DEPLOYMENT.md).

## Как внести изменения

### Ветвление

Мы используем модель **Trunk-Based Development**:

- `main` — единственная долгоживущая ветка (trunk), всегда деплоибельна;
- `feature/*` — короткоживущие ветки функций (до 2 дней), напрямую в `main` через PR;
- `bugfix/*` — исправления ошибок (до 1 дня), напрямую в `main` через PR;
- `hotfix/*` — срочные исправления для production через отдельный PR в `main`.

> Веток `develop` и `release/*` нет — все изменения попадают в `main` через короткоживущие ветки.

### Создание ветки

```bash
# Всегда начинайте от актуального main
git checkout main
git pull upstream main

# Создайте новую короткоживущую ветку
git checkout -b feature/your-feature-name
```

### Именование веток

| Тип | Формат | Пример |
| --- | --- | --- |
| Feature | `feature/<описание>` | `feature/email-verification` |
| Bugfix | `bugfix/<описание>` | `bugfix/login-timeout` |
| Hotfix | `hotfix/<описание>` | `hotfix/security-patch` |

### Коммиты

Мы следуем стандарту [Conventional Commits](https://www.conventionalcommits.org/):

```text
<type>(<scope>): <description>

[optional body]

[optional footer]
```

**Типы коммитов:**

- `feat` — новая функция;
- `fix` — исправление ошибки;
- `docs` — изменение документации;
- `style` — форматирование, не влияющее на логику;
- `refactor` — рефакторинг кода;
- `test` — добавление или изменение тестов;
- `chore` — обслуживание (зависимости, сборка, CI).

**Примеры:**

```bash
feat(auth): добавить поддержку invite-кодов для регистрации
docs(readme): обновить документацию
```

## Стандарты кода

### Go

1. **Форматирование:** `go fmt ./...` перед каждым коммитом.
2. **Линтинг:** `make lint` (golangci-lint v2.16.0, проверяются `./cmd/...` и `./internal/...`).
3. **Импорты:** `make imports` (gci v0.14.0).
4. **Структура проекта:**
   - доменные модели — `internal/domain/`;
   - репозитории и адаптеры — `internal/repository/`;
   - бизнес-логика — `internal/*/`;
   - точки входа сервисов — `cmd/*/`.
5. **Обработка ошибок:**

   ```go
   // Правильно
   if err != nil {
       return fmt.Errorf("failed to process biometric data: %w", err)
   }

   // Используйте errors.Is и errors.As для проверки типов ошибок
   if errors.Is(err, context.Canceled) {
       return nil
   }
   ```

6. **Контекст:** передавайте `context.Context` первым параметром.

### Python (ML-сервисы)

1. Следуйте PEP 8.
2. Используйте аннотации типов.
3. Документируйте публичные функции.
4. Зависимости фиксируются через `pip-compile` (`make pip-compile`) и хеши в `cmd/gan-service/requirements.txt`.

### Frontend

1. React 19, Vite 8, React Router 7.
2. Линтер и форматтер — Biome 2.6 (`cd web && npm run lint`, `npm run format`).
3. Тесты — Vitest + Testing Library (jsdom), E2E — Playwright (Chromium, Firefox, WebKit).

### Протоколы (Protobuf)

1. **Версионирование:** не удаляйте и не изменяйте существующие поля.
2. **Резервируйте номера:** для удалённых полей используйте `reserved`.
3. **Комментарии:** документируйте каждое сообщение и сервис.

#### Генерация кода (`make proto`)

Перед изменением `.proto`-файлов убедитесь, что установлены:

- **`protoc`** (совместимый с плагинами);
- **плагины Go**:

  ```bash
  go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.6
  go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.3.0
  ```

  Убедитесь, что `$GOPATH/bin` (обычно `~/go/bin`) добавлен в `PATH`.

Установка `protoc`:

```bash
# macOS (Homebrew)
brew install protobuf

# Ubuntu / Debian
sudo apt-get update && sudo apt-get install -y protobuf-compiler

# Windows (Chocolatey)
choco install protoc
```

После правок в `api/proto/*.proto` сгенерируйте код и закоммитьте результат:

```bash
make proto
```

Сгенерированные файлы находятся в `api/gen/`.

## Тестирование

### Запуск тестов

```bash
# Unit-тесты (без внешних зависимостей)
make test

# Покрытие и проверка порога 80%
make coverage
make coverage-check

# Интеграционные тесты (требуют Docker; testcontainers-go поднимает зависимости)
go test -tags integration ./...

# API-тесты (запускать против поднятого стенда)
python3 scripts/api-test.py --base-url "$BASE_URL"

# Нагрузочный тест (требует k6, SEED_ADMIN_EMAIL, SEED_ADMIN_PASSWORD)
k6 run load-test.k6

# Frontend тесты, линтинг и сборка
cd web && npm run test
cd web && npm run lint
cd web && npm run build

# E2E-тесты Playwright
cd web && npm run test:e2e

# Полный набор базовых проверок
make check
```

`make check` выполняет: `tidy`, `fmt`, `vet`, `lint`, `test`, `frontend-install`, `frontend-build`. Проверку покрытия и генерацию Swagger/импортов он не запускает — их вызывайте отдельно при необходимости.

### Покрытие кодом

Порог покрытия — **80%** по statements (`scripts/ci/test/coverage-check.sh`, переменная `COVERAGE_THRESHOLD`). При расчёте исключается только сгенерированный код `api/gen/` (а в `make coverage` дополнительно исключается `api/rest/docs.go`).

```bash
make coverage         # создаёт bin/coverage.out и печатает итог
make coverage-check   # запускает coverage и проверяет порог 80%
```

Ручной просмотр:

```bash
go test -short -covermode=atomic -coverprofile=bin/coverage.out ./...
go tool cover -func=bin/coverage.out | tail -1
go tool cover -html=bin/coverage.out -o coverage.html
```

Актуальные непокрытые строки по данным SonarCloud можно получить скриптом `scripts/get-uncovered-lines.ps1` (требуется `SONAR_TOKEN` и локальные `bin/coverage.out` / `bin/lcov.info`).

### Написание тестов

1. **Unit-тесты:** изолированная логика без внешних зависимостей.
2. **Интеграционные тесты:** взаимодействие с PostgreSQL, Valkey, RabbitMQ (пропускаются при `-short`, запускаются в CI с `-tags integration`).
3. **E2E-тесты:** полный поток через API и Playwright.

Пример unit-теста:

```go
func TestMedicalService_ClassifyState(t *testing.T) {
    // Arrange
    mockRepo := mocks.NewMockBiometricRepository(t)
    service := NewMedicalService(mockRepo)

    // Act
    result, err := service.ClassifyState(context.Background(), userID)

    // Assert
    assert.NoError(t, err)
    assert.Equal(t, ExpectedClass, result.Class)
}
```

### Документация

При изменении API, инфраструктуры или поведения обновляйте соответствующие документы (`README.md`, `docs/API.md`, `docs/ARCHITECTURE.md` и др.). Перед PR проверьте документацию:

```bash
bash scripts/ci/test/docs-validate.sh
bash scripts/ci/test/docs-validate-secondary.sh
```

## Pull Request процесс

### Перед отправкой PR

1. **Обновите ветку** от upstream `main`:

   ```bash
   git fetch upstream
   git rebase upstream/main
   ```

2. **Запустите проверки**:

   ```bash
   make check
   ```

3. **Проверьте покрытие тестами**:

   ```bash
   make coverage-check
   ```

   Минимальное требование — **80%** по statements (кроме `api/gen/`).

4. **Обновите документацию**, если изменились API, поведение или инфраструктура.

5. **Убедитесь, что CI/CD проходит** (lint, test, build, security scan).

### Создание PR

1. Перейдите на GitHub и создайте Pull Request.
2. Выберите базовую ветку: `main`.
3. Заполните шаблон PR:
   - описание изменений;
   - связанные issue;
   - тип изменений;
   - чеклист проверок.
4. Дождитесь прохождения CI/CD проверок.
5. Получите approval от мейнтейнера.

### Шаблон PR

```markdown
## Описание
Краткое описание изменений

## Тип изменений
- [ ] Новая функция (feat)
- [ ] Исправление ошибки (fix)
- [ ] Документация (docs)
- [ ] Рефакторинг (refactor)
- [ ] Тесты (test)
- [ ] Обслуживание (chore)

## Связанные issue
Fixes #123

## Чеклист
- [ ] Код отформатирован (`go fmt ./...`)
- [ ] Линтер пройден (`make lint`)
- [ ] Покрытие тестами не ниже 80% по statements (`make coverage-check`)
- [ ] Frontend линтер пройден (`cd web && npm run lint`)
- [ ] Frontend тесты пройдены (`cd web && npm run test`)
- [ ] Frontend сборка успешна (`cd web && npm run build`)
- [ ] Документация обновлена
- [ ] Базовые проверки пройдены (`make check`)
- [ ] Интеграционные тесты запущены локально при необходимости (`go test -tags integration ./...`)
- [ ] Все CI/CD проверки прошли успешно
```

## Code Review

### Критерии приёмки

PR будет принят, если:

1. все CI/CD проверки прошли успешно;
2. код соответствует стандартам проекта;
3. покрытие тестами не уменьшилось;
4. нет замечаний от ревьюеров;
5. документация актуальна.

### Время ревью

- Обычные PR: в течение 2–3 рабочих дней.
- Критические hotfix: best effort, в течение 1–3 рабочих дней (без гарантий 24/7).

### Процесс ревью

1. Автоматические проверки (CI/CD) — все джобы должны пройти успешно.
2. Проверка соответствия стандартам проекта.
3. Ревью минимум одного мейнтейнера.
4. Исправление замечаний.
5. Approval и merge.

Одобренные PR мержатся в `main` по готовности, обычно в течение 1 рабочего дня после approval. Hotfix мержатся приоритетно.

## Сообщество и коммуникация

### Где задать вопросы

- **GitHub Issues** — баги и предложения.
- **GitHub Discussions** — общие вопросы.
- **GitHub Security Advisory** — конфиденциальные сообщения об уязвимостях: [MAMUER/FitPulse Security Advisories](https://github.com/MAMUER/FitPulse/security/advisories/new).
- **Email:** <mihnikolaenko12@yandex.ru>.

### Кодекс поведения

Будьте уважительны и конструктивны в общении. Мы приветствуем участников любого уровня опыта. Подробнее — [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

### Признание вклада

Все контрибьюторы отображаются на странице Contributors в GitHub. Для дополнительного признания можно использовать [all-contributors](https://allcontributors.org/docs/en/overview).

---

## Дополнительные ресурсы

- [Документация архитектуры](docs/ARCHITECTURE.md)
- [API](docs/API.md)
- [Развёртывание](docs/DEPLOYMENT.md)
- [Архитектурные решения](docs/adr/)
- [Runbooks](docs/runbooks/)
- [Политика безопасности](SECURITY.md)

Спасибо за ваш вклад в развитие FitPulse!
