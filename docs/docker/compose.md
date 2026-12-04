# Docker Compose

## Простой сервер

```yaml
services:
  app:
    build: .
    ports:
      - "8080:8080"
```

- `build: .` — собирает образ из Dockerfile
- `ports` — маппит порты

```bash
docker compose up --build   # собрать и поднять
docker compose up -d        # поднять в фоне
docker compose down         # остановить и удалить
```

`docker compose` (v2) — актуальная команда. Старый вариант `docker-compose` с дефисом тоже работает, если установлен отдельно.

## С базой данных

```yaml
version: '3.8'

services:
  app:
    build: .
    ports:
      - "8080:8080"
    environment:
      DB_HOST: postgres
      DB_PORT: "5432"
      DB_USER: postgres
      DB_PASSWORD: postgres
      DB_NAME: myapp
      REDIS_ADDR: redis:6379
    depends_on:
      - postgres
      - redis

  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_DB: myapp
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: postgres
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U postgres"]
      interval: 10s
      timeout: 5s
      retries: 5

  redis:
    image: redis:7-alpine
    command: ["redis-server", "--appendonly", "yes"]
    ports:
      - "6379:6379"
    volumes:
      - redis_data:/data
    healthcheck:
      test: ["CMD", "redis-cli", "ping"]
      interval: 5s
      timeout: 3s
      retries: 10

volumes:
  postgres_data:
  redis_data:
```

- `postgres` — сервис БД (готовый образ, не собираем)
- `redis` — кэш/хранилище (готовый образ); в проекте поднят с `appendonly`
  и volume, но Go-код пока не использует `REDIS_ADDR`
- `depends_on` — app стартует после postgres и redis
- `environment` — переменные окружения; `DB_HOST`/`REDIS_ADDR` указывают на имена сервисов
- `volumes` — данные сохраняются между перезапусками
- `healthcheck` — проверка, что PostgreSQL и Redis готовы принимать подключения

## healthcheck

```yaml
healthcheck:
  test: ["CMD-SHELL", "pg_isready -U postgres"]
  interval: 10s
  timeout: 5s
  retries: 5
```

- `test` — команда проверки (выполняется внутри контейнера postgres)
- `interval` — как часто проверять
- `timeout` — сколько ждать ответа
- `retries` — сколько неудач подряд считать «контейнер нездоров»

Приложение всё равно не должно падать, если БД ещё поднимается: `InitDB` в `internal/database/database.go` делает 5 попыток подключения с паузой 2 секунды.

После подключения к БД приложение применяет миграции (`golang-migrate`, файлы
встроены в бинарник), выполняет `SeedAdmin`: создаёт роли `admin`/`user` и
технического пользователя, а `SeedProducts` добавляет демо-товары, если их ещё
нет. Данные админа задаются переменными `ADMIN_EMAIL`,
`ADMIN_PASSWORD` и `ADMIN_NAME` (по умолчанию `email@email`, `1235`, `tech`).
Для продакшена их стоит переопределить в `environment` или через `.env`.

## Ключи compose

| Ключ          | Значение                              |
|---------------|---------------------------------------|
| `build`       | собрать образ из Dockerfile           |
| `image`       | использовать готовый образ            |
| `ports`       | пробросить порт `хост:контейнер`      |
| `environment` | переменные окружения сервиса          |
| `depends_on`  | порядок запуска сервисов              |
| `volumes`     | постоянное хранилище данных           |
| `healthcheck` | проверка готовности сервиса           |

```bash
docker compose up --build   # поднять всё
docker compose logs -f app  # логи приложения
docker compose down -v       # остановить и удалить контейнеры
```
