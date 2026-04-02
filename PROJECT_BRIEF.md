# Shopi -  бриф по проекту

## Что за проект

**Shopi** -  платформа для создания и ведения интернет-магазинов с AI-ассистентом. Бэкенд на **Encore (Go)**, фронтенд -  **Next.js**, витрины магазинов рендерятся отдельным приложением **sdui-mdx** на базе MDX-тем. Эмбеддинги для RAG отдаёт опциональный **Rust-сервис** (multimodal). Всё рассчитано на self-host (Docker, один сервер или DigitalOcean).

---

## Что проект делает (основные сценарии)

1. **Пользователь** регистрируется/логинится (email или Google OAuth), создаёт один или несколько магазинов.
2. **Создание магазина с нуля через чат (AI):** пользователь описывает идею (текст + опционально картинки) → AI анализирует интент, придумывает имя, палитру, шрифты, создаёт магазин в БД, добавляет первый товар, настраивает тему (MDX) и может создать товар по изображению.
3. **Управление магазином в дашборде:** настройки магазина, товары (с вариантами и опциями), тема (визуал + MDX-страницы/компоненты), медиа (загрузка, CDN).
4. **Чат-ассистент в контексте магазина:** в дашборде открыт чат; пользователь пишет/отправляет картинки → AI через оркестратор роутит запрос по агентам (general / design / product), вызывает инструменты (создание/редактирование товаров, темы, медиа) и стримит ответ. Контекст страницы (page_context) может передаваться в AI.
5. **Публичная витрина:** магазин доступен по домену/поддомену; sdui-mdx по пути (например `/`, `/products/:id`) подгружает тему магазина (MDX-страницы + компоненты + переводы) с бэкенда и рендерит их. Товары и данные магазина запрашиваются с Encore API.

---

## Какие штуки в нём есть

- **Аутентификация:** регистрация, логин, Google OAuth, сессии, Encore auth (cookie/header token).
- **Магазины (shops):** CRUD, привязка к пользователю, имя/slug, тема (по имени, например `nike`), визуальные настройки темы (цвета, шрифты и т.д.).
- **Темы (MDX):** импорт из папки (например `themes/nike`), страницы (route + MDX body), компоненты (key + MDX body), переводы по локалям. После изменений публикуются события в Pub/Sub для RAG-индексации.
- **Товары (products):** CRUD, варианты (variants), опции (options), привязка медиа; публичные эндпоинты для витрины (`/shops/:shopID/products`, `/shops/:shopID/products/:productID`).
- **Медиа (media):** загрузка (presigned URL + complete), хранение в S3-совместимом хранилище (originals + cache), ресайз/WebP, CDN-эндпоинт для раздачи файлов.
- **Чат (chatbot):** WebSocket `/chatbot/ws`, сохранение сообщений в БД, контекст последних N сообщений; при отправке сообщения -  вызов внутреннего AI stream API.
- **AI (сервис ai):**
  - Стриминговый оркестратор: роутинг запроса по агентам (Genkit + Dotprompt), вызов инструментов (create_shop, update_shop, product, theme, media), стрим ответа.
  - Флоу «создание магазина» (create-shop): analyze-intent → shop-name → create shop (API) → palette → fonts → first-product → theme-edit → при необходимости create_product; стрим статусов на фронт (коды create_shop.*).
  - RAG: эмбеддинги (Genkit/Nomic или внешний rust-embed-service), индексация страниц/компонентов темы и товаров (pgvector); подписки на события theme-page-updated, theme-component-updated, product-updated.
  - Эндпоинты: публичный WebSocket `/ai/chat/ws`, внутренний POST `/internal/chat/stream` (вызывается chatbot’ом), публичный POST `/ai/create-shop/stream`, публичные `/ai/embed` и `/ai/rag/retrieve`.
- **Storefront (SDUI):** сервис storefront отдаёт разрешение пути в экран (home / product / not_found) и список экранов для магазина (для sitemap/SEO).
- **События (events):** Pub/Sub топики theme-page-updated, theme-component-updated, product-updated; подписчик -  ai (embed + запись в векторные таблицы).

---

## Как примерно работает (потоки)

1. **Запрос к API:** клиент (frontend/sdui-mdx) ходит на Encore API (порт 8080); для защищённых эндпоинтов передаёт cookie `encore_token` или `Authorization: Bearer <token>`.
2. **Чат:** фронт открывает WebSocket `/chatbot/ws` с токеном → отправляет конверты с действием `send_message` (query, shop_id, history, image_ids, page_context) → chatbot сохраняет сообщение, собирает контекст, дергает POST `/internal/chat/stream` → ai стримит чанки обратно в WebSocket, chatbot пересылает их клиенту.
3. **Создание магазина через AI:** фронт на странице create-shop стримит запрос на `/ai/create-shop/stream` с query/images → ai запускает create-shop flow, по шагам создаёт магазин (shops.CreateShop), товар, настраивает тему, стримит коды статусов; в конце возвращает shop_id и name.
4. **Витрина:** пользователь открывает URL магазина на sdui-mdx (например `/:locale/` или `/:locale/products/:id`). sdui-mdx запрашивает у бэкенда theme-full и данные (товары, продукт), резолвит MDX-страницу по пути, рендерит MDX с компонентами и данными из scope.
5. **RAG:** при сохранении страницы/компонента темы или товара бэкенд публикует событие в Pub/Sub; подписчик ai получает событие, считает эмбеддинг (текст), пишет в theme_chunks или product_chunks (pgvector). При запросах в чат AI при необходимости вызывает retrieval по shop_id и query.

---

## Модули и секции (структура)

### Бэкенд (Encore, Go)

| Модуль / пакет | Назначение |
|----------------|------------|
| **auth** | Регистрация, логин, Google OAuth, сессии, валидация токена. БД `auth`. |
| **shops** | Магазины (CRUD), темы (импорт, страницы, компоненты, переводы, theme-full). БД `shops`. Публикация событий theme-page/component-updated. |
| **products** | Товары, варианты, опции, привязка к магазину. БД `products`. Публикация product-updated. |
| **media** | Загрузка файлов (presigned URL, complete), метаданные в БД, объекты в бакетах media-originals / media-cache, CDN, ресайз/WebP. БД `media`. |
| **chatbot** | WebSocket чата, сохранение/загрузка сообщений, вызов internal AI stream. БД `chatbot`, Redis-подобный кэш контекста (chatbot-context). |
| **ai** | Оркестратор (Genkit, роутер, агенты), create-shop flow, инструменты (shop, product, theme, media), RAG (embed, index, retrieve), подписки на события. БД `ai_logs`. Внешние зависимости: Gemini, опционально rust-embed-service. |
| **storefront** | Разрешение пути в экран (home/product/not_found), список экранов для магазина. |
| **events** | Объявление Pub/Sub топиков (theme-page-updated, theme-component-updated, product-updated). |

### Инфраструктура (из INFRA.md / docker-compose)

- **Базы данных (PostgreSQL):** ai_logs, auth, chatbot, media, products, shops (один инстанс, шесть баз).
- **Pub/Sub:** NSQ (или GCP/AWS) -  топики и подписки для индексации.
- **Хранилище:** S3-совместимое (MinIO локально, DO Spaces в проде) -  бакеты media-originals, media-cache (публичный).
- **Секреты:** GeminiAPIKey, GoogleClientID, GoogleClientSecret, опционально EmbedderURL.

### Фронтенд (Next.js)

- **app/[locale]/** -  локализованные маршруты: главная, create-shop, dashboard.
- **app/[locale]/create-shop** -  страница создания магазина через чат (стрим create-shop, загрузка картинок, отображение статусов и блоков CreateShopAssistantContent).
- **app/[locale]/dashboard** -  список магазинов пользователя, редирект в первый.
- **app/[locale]/dashboard/[shopId]/** -  настройки магазина, товары (список, редактирование продукта/вариантов/опций), тема (визуал + MDX редактор).
- **Компоненты:** floating-chat (чат с сообщениями, блоками, загрузкой изображений), sidebar дашборда, image-upload и т.д.
- **API-клиент:** сгенерированный от Encore (api.ts / client), auth (auth-client, auth-server, session-context), shop-data-context, chat WebSocket (chat-ws).

### Витрина магазинов (sdui-mdx)

- **Next.js-приложение** (порт 3001 в docker-compose), обращается к Encore API за theme-full, товарами, переводами.
- **app/[shop_id]/[locale]/[[...pages]]/page.tsx** -  по пути определяется MDX-страница темы, подгружаются данные (shop, products, product), рендер через MDXRemote и кастомные компоненты (EditorBridge, ThemePreviewMounted).
- **lib:** mdx-pages (резолв страницы по пути), shop-api (getShopCached, listProductsWithImagesCached, getProductCached и т.д.), translations.

### Темы (репозиторий)

- **themes/nike/** -  эталонная тема: папки `pages/` (index, products, product, cart и т.д.), `components/`, `locales/` (en, ru). Импортируется в БД через admin API, дальше магазин может использовать кастомизированную копию.

### Внешние сервисы (опционально)

- **rust-embed-service** -  HTTP-сервис на Rust (Axum), мультимодальные эмбеддинги (текст + изображения). Используется AI при заданном EMBEDDER_URL; иначе -  Genkit/Nomic.

---

## Сводка по технологиям

| Слой | Стек |
|------|------|
| Backend | Encore (Go), PostgreSQL, NSQ, S3-compatible storage, Redis-style cache (chatbot context) |
| AI | Genkit, Google Gemini, Dotprompt, опционально rust-embed-service, pgvector (ai_logs) |
| Frontend | Next.js, next-intl, UI (shadcn-style), Encore API client, WebSocket (chat + create-shop stream) |
| Storefront | Next.js (sdui-mdx), MDX, запросы к Encore API |
| Deploy | Docker, docker-compose (app, frontend, sdui-mdx, postgres, nsq, minio, embedder), один сервер или DigitalOcean |

Этот документ можно использовать как единый контекст проекта: что за продукт, какие сценарии, из каких модулей он состоит и как данные и запросы между ними проходят.
