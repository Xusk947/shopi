# Деплой Shopi на одном сервере (DigitalOcean Droplet)

**Локальная проверка** -  перед деплоем можно поднять тот же стек локально: см. [Локальный запуск через Docker Compose](#локальный-запуск-через-docker-compose) внизу документа.

---

Всё работает на **одном сервере**: приложение, **один инстанс PostgreSQL** (с 6 базами данных на нём), NSQ и хранилище файлов (DO Spaces). Отдельные инстансы БД не нужны -  один контейнер Postgres, в нём шесть баз: `ai_logs`, `auth`, `chatbot`, `media`, `products`, `shops`.

---

## Что будет на сервере

| Компонент   | Что это |
|------------|---------|
| **PostgreSQL** | Один контейнер, один инстанс. Внутри -  6 баз данных (логически разделены для сервисов Encore). |
| **NSQ**     | Один контейнер (очереди для AI-индексации). |
| **Приложение** | Один контейнер (образ shopi). |
| **Файлы**  | DO Spaces (S3) -  два бакета; можно заменить на MinIO в том же compose. |

---

## 1. Droplet

Создайте Droplet (Ubuntu 22.04), установите Docker и Docker Compose, подключитесь по SSH.

```bash
# Установка Docker + Compose (если ещё нет)
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
# выйти и зайти снова по SSH
```

---

## 2. Структура на сервере

Создайте каталог, например `/opt/shopi`. В нём понадобятся:

- `docker-compose.yml` -  приложение, один Postgres, NSQ
- `init-db.sh` -  создание 6 баз в этом одном инстансе Postgres
- `prompts/` -  копия папки `ai/prompts` из репозитория (для Genkit)
- `.env` -  переменные окружения (или export перед `docker compose up`)

Конфиг инфраструктуры (`infra-config.json`) вшит в образ при сборке, на сервере не нужен.

---

## 3. docker-compose.yml

Один инстанс PostgreSQL (`postgres`), один контейнер приложения, один NSQ.

```yaml
services:
  app:
    image: registry.digitalocean.com/YOUR_REGISTRY/shopi:latest
    restart: unless-stopped
    ports:
      - "8080:8080"
    environment:
      DB_PASSWORD: ${DB_PASSWORD}
      GEMINI_API_KEY: ${GEMINI_API_KEY}
      GOOGLE_CLIENT_ID: ${GOOGLE_CLIENT_ID}
      GOOGLE_CLIENT_SECRET: ${GOOGLE_CLIENT_SECRET}
      EMBEDDER_URL: ${EMBEDDER_URL:-}
      SPACES_ACCESS_KEY: ${SPACES_ACCESS_KEY}
      SPACES_SECRET_KEY: ${SPACES_SECRET_KEY}
    volumes:
      - ./prompts:/app/ai/prompts:ro
    depends_on:
      postgres:
        condition: service_healthy
      nsq:
        condition: service_started

  # Один инстанс PostgreSQL -  все 6 баз живут здесь
  postgres:
    image: postgres:16-alpine
    restart: unless-stopped
    environment:
      POSTGRES_USER: shopi
      POSTGRES_PASSWORD: ${DB_PASSWORD}
      POSTGRES_DB: auth
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init-db.sh:/docker-entrypoint-initdb.d/init-db.sh:ro
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U shopi"]
      interval: 5s
      timeout: 5s
      retries: 5

  nsq:
    image: nsqio/nsq:latest
    restart: unless-stopped
    command: /nsqd --broadcast-address=nsq
    ports:
      - "4150:4150"
      - "4151:4151"

volumes:
  postgres_data:
```

---

## 4. Скрипт создания 6 баз в одном Postgres (init-db.sh)

В **одном инстансе** Postgres при первом запуске создаются 6 баз. Файл `init-db.sh`:

```bash
#!/bin/bash
set -e
for db in ai_logs auth chatbot media products shops; do
  psql -v ON_ERROR_STOP=1 -U shopi -d postgres -tc "SELECT 1 FROM pg_database WHERE datname = '$db'" | grep -q 1 || \
  psql -v ON_ERROR_STOP=1 -U shopi -d postgres -c "CREATE DATABASE $db"
done
```

Сделайте исполняемым: `chmod +x init-db.sh`. Контейнер postgres при инициализации выполнит этот скрипт один раз и создаст все 6 баз.

---

## 5. Конфиг инфраструктуры при сборке образа

Используйте готовый пример для одного сервера (один хост Postgres, один NSQ, имена сервисов из compose):

```bash
cp infra-config.example-one-server.json infra-config.json
# При необходимости отредактируйте: metadata.base_url, регион Spaces (nyc3 → ваш), имена бакетов
encore build docker --config infra-config.json shopi
docker tag shopi:latest registry.digitalocean.com/YOUR_REGISTRY/shopi:latest
docker push registry.digitalocean.com/YOUR_REGISTRY/shopi:latest
```

В конфиге уже заданы: **postgres:5432** (один инстанс, 6 баз), **nsq:4150**, DO Spaces с подстановкой ключей из `SPACES_ACCESS_KEY` и `SPACES_SECRET_KEY`. На сервере образ просто запускается через compose -  конфиг внутри образа.

---

## 6. DO Spaces (хранилище файлов)

1. [Spaces](https://cloud.digitalocean.com/spaces) → Create Space (например регион nyc3).
2. Два Space: `shopi-media-cache` (публичный для раздачи), `shopi-media-originals` (приватный).
3. API → Spaces Keys → создать ключ (Access Key + Secret).

В `infra-config.json` при сборке образа укажите:

```json
"object_storage": [{
  "type": "s3",
  "region": "us-east-1",
  "endpoint": "https://nyc3.digitaloceanspaces.com",
  "access_key_id": { "$env": "SPACES_ACCESS_KEY" },
  "secret_access_key": { "$env": "SPACES_SECRET_KEY" },
  "buckets": {
    "media-cache": {
      "name": "shopi-media-cache",
      "public_base_url": "https://shopi-media-cache.nyc3.digitaloceanspaces.com"
    },
    "media-originals": {
      "name": "shopi-media-originals"
    }
  }
}]
```

На сервере в `.env` задайте `SPACES_ACCESS_KEY` и `SPACES_SECRET_KEY`.

---

## 7. Запуск на сервере

```bash
cd /opt/shopi

# Один раз: скопировать промпты из репо (или с локальной машины scp)
# Если клонируете репо на сервер:
git clone ... shopi-repo && cp -r shopi-repo/ai/prompts ./prompts && rm -rf shopi-repo

chmod +x init-db.sh

# Переменные (или положите в .env)
export DB_PASSWORD="..."
export GEMINI_API_KEY="..."
export GOOGLE_CLIENT_ID="..."
export GOOGLE_CLIENT_SECRET="..."
export SPACES_ACCESS_KEY="..."
export SPACES_SECRET_KEY="..."
# опционально
export EMBEDDER_URL=""

docker compose up -d
```

Проверка: `curl http://localhost:8080/...` (любой ваш публичный эндпоинт).

---

## Итог

- **Один сервер** -  один Droplet.
- **Один инстанс PostgreSQL** -  один контейнер `postgres`, в нём 6 баз: `ai_logs`, `auth`, `chatbot`, `media`, `products`, `shops`. Отдельные инстансы БД не используются.
- Один контейнер приложения, один NSQ, хранилище файлов -  DO Spaces (или MinIO в том же compose, если хотите всё без внешнего S3).

---

## Локальный запуск через Docker Compose

Проверить стек локально (один Postgres, NSQ, MinIO, приложение):

```bash
# 1. Конфиг для локального запуска (MinIO вместо Spaces)
cp infra-config.example-local.json infra-config.json

# 2. Сборка образа
encore build docker --config infra-config.json shopi

# 3. Переменные (или скопируйте .env.example в .env)
echo "DB_PASSWORD=shopi_local_secret" > .env

# 4. Запуск
chmod +x init-db.sh
docker compose up -d
```

- **Backend (API):** http://localhost:8080  
- **Frontend (dashboard):** http://localhost:3000  
- **Storefront (sdui-mdx):** http://localhost:3001  
- **Rust embedder:** http://localhost:9090 (для AI/RAG; модели скачиваются при первом запросе в volume `embedder_models`)  
- **MinIO консоль:** http://localhost:9001 (логин/пароль по умолчанию `minioadmin` / `minioadmin`)

Остановка: `docker compose down`.
