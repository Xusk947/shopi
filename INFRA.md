# Infrastructure config for self-hosted Docker

При сборке образа `encore build docker shopi` Encore требует файл конфигурации инфраструктуры: в нём указываются базы данных, Pub/Sub, бакеты и секреты.

## Быстрый старт

1. Скопируйте пример и отредактируйте под своё окружение:
   ```bash
   cp infra-config.example.json infra-config.json
   ```

2. В `infra-config.json` укажите:
   - **metadata.base_url** -  базовый URL вашего API (например `https://api.example.com`).
   - **sql_servers[0].host** -  хост и порт PostgreSQL (например `db.example.com:5432`).
   - **pubsub** -  либо NSQ (`hosts`), либо GCP/AWS (см. ниже).
   - **object_storage** -  S3 или GCS: имена бакетов и при необходимости `public_base_url` для раздачи медиа.

3. Задайте переменные окружения (в конфиге они подставятся через `{"$env": "VAR"}`):
   - `DB_PASSWORD` -  пароль пользователя PostgreSQL.
   - `GEMINI_API_KEY` -  ключ Google AI (Gemini).
   - `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET` -  OAuth для входа через Google (сервис auth).
   - `EMBEDDER_URL` -  (опционально) URL сервиса эмбеддингов.

4. Сборка:
   ```bash
   encore build docker --config infra-config.json shopi
   ```

5. Запуск контейнера -  передайте те же переменные окружения, чтобы приложение подключилось к БД, NSQ и S3.

---

## Ресурсы приложения

| Тип        | Имена |
|-----------|--------|
| Databases | ai_logs, auth, chatbot, media, products, shops |
| Topics    | theme-page-updated, theme-component-updated, product-updated |
| Subscriptions | ai-index-theme-page, ai-index-theme-component, ai-index-product |
| Buckets   | media-cache (public), media-originals |
| Secrets   | EmbedderURL, GeminiAPIKey, GoogleClientID, GoogleClientSecret |

В конфиге имена должны совпадать с объявлениями в коде (ключи в `sql_servers.databases`, `pubsub.topics`, `object_storage.buckets`, `secrets`).

---

## Варианты провайдеров

### PostgreSQL

Один сервер может обслуживать все шесть баз. В `sql_servers[].databases` ключи: `ai_logs`, `auth`, `chatbot`, `media`, `products`, `shops`. Для каждой базы можно указать своё `name` (имя БД на сервере), по умолчанию используется ключ.

### Pub/Sub

В примере используется **NSQ** (удобно для self-host: один бинарник). Альтернативы:

- **GCP Pub/Sub** -  см. [документацию Encore](https://encore.dev/docs/go/self-host/configure-infra#91-gcp-pubsub).
- **AWS SNS/SQS** -  см. раздел 9.2 в той же документации.

### Object storage

В примере -  **S3**. Для MinIO или другого S3-совместимого хранилища добавьте в объект хранилища:

- `endpoint` -  URL API (например `https://minio.example.com`),
- `access_key_id`, `secret_access_key` (или `{"$env": "..."}`).

Для **GCS** замените блок на `"type": "gcs"` и укажите бакеты по [документации](https://encore.dev/docs/go/self-host/configure-infra#101-gcs-configuration).

---

## Ссылки

- [Encore: Configure Infrastructure](https://encore.dev/docs/go/self-host/configure-infra)
- [Encore: Build Docker Images](https://encore.dev/docs/go/self-host/docker-build)
- [Схема конфига](https://encore.dev/schemas/infra.schema.json)
