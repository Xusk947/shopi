# Бриф: пакет Events (Pub/Sub)

Пакет **events** в Shopi объявляет общие топики Pub/Sub и типы сообщений для асинхронной индексации контента в RAG. Это не микросервис: нет своей БД, нет HTTP-эндпоинтов; только импортируемые топики и структуры. Издатели -  **shops** и **products**; подписчик -  **ai** (эмбеддинг + запись в theme_chunks / product_chunks).

---

## Назначение

- **Единая точка объявления топиков:** все сервисы импортируют `encore.app/events` и используют одни и те же имена топиков и типы payload, чтобы Encore сгенерировал подписки и доставку.
- **Тема (MDX):** при создании/обновлении страницы или компонента темы (shops) публикуется событие с snippet’ом контента; ai подписывается, эмбедит текст и пишет чанк в theme_chunks (по shop_id, theme_id, route/component_key).
- **Товар:** при создании/обновлении товара (products) публикуется событие с полями title, description, tags, vendor, product_type; ai собирает snippet, эмбедит и пишет в product_chunks. Payload содержит всё нужное для индексации, чтобы подписчик не вызывал products (нет auth в subscription handler).

---

## Структура пакета (events/)

| Файл | Назначение |
|------|------------|
| **topics.go** | Типы ThemePageUpdated, ThemeComponentUpdated, ProductUpdated; топики ThemePageUpdatedTopic, ThemeComponentUpdatedTopic, ProductUpdatedTopic (pubsub.NewTopic, DeliveryGuarantee: AtLeastOnce). |

Отдельного service.go и миграций нет -  пакет не является Encore-сервисом.

---

## Зависимости

- **Encore:** только `encore.dev/pubsub` для объявления топиков.
- **Кто импортирует events:** shops (publish), products (publish), ai (subscribe).

---

## Топики и типы сообщений

| Топик (id) | Тип payload | Описание |
|------------|-------------|----------|
| **theme-page-updated** | ThemePageUpdated | ShopID, ThemeID, Route, Snippet (MDX body или текст страницы). Публикуется при AddThemePage и UpdateThemePage в shops -  по одному сообщению на каждый shop_id, использующий данную theme_id. |
| **theme-component-updated** | ThemeComponentUpdated | ShopID, ThemeID, ComponentKey, Snippet. Публикуется при AddThemeComponent и UpdateThemeComponent в shops, аналогично по shop_id. |
| **product-updated** | ProductUpdated | ProductID, ShopID, Title, Description, Tags, Vendor, ProductType. Публикуется при CreateProduct и UpdateProduct в products (одно сообщение на операцию). |

Гарантия доставки у всех топиков: **AtLeastOnce**.

---

## Издатели (publishers)

- **shops** (theme_mdx.go): после успешного upsert страницы или компонента вызывается publishThemePageUpdated / publishThemeComponentUpdated -  выборка shop_id по theme_id из таблицы shops, затем для каждого shop_id вызов `ThemePageUpdatedTopic.Publish` / `ThemeComponentUpdatedTopic.Publish` с Snippet = mdx_body.
- **products** (products.go): после коммита CreateProduct и UpdateProduct вызывается `ProductUpdatedTopic.Publish(ctx, productUpdatedEvent(product))`; productUpdatedEvent собирает ProductUpdated из полей Product (Description через указатель).

---

## Подписчик (subscriber)

- **ai** (subscriptions.go): три подписки с Handler = MethodHandler сервиса ai:
  - **ai-index-theme-page** → handleThemePageUpdated: проверка полей, EmbedTexts(snippet), IndexThemeChunk(shop_id, theme_id, "page", route, …).
  - **ai-index-theme-component** → handleThemeComponentUpdated: аналогично, type "component", key = ComponentKey.
  - **ai-index-product** → handleProductUpdated: buildProductSnippet(event) (title + description + tags + vendor + product_type), EmbedTexts, IndexProductChunk.

Обработчики не вызывают обратно shops или products; все данные для индексации передаются в payload (и для product -  полный snippet в событии не хранится, он собирается в ai из полей ProductUpdated).

---

## Потоки

1. **Страница/компонент темы:** пользователь сохраняет страницу или компонент в дашборде → shops.AddThemePage / UpdateThemePage (или Component) → запись в theme_pages / theme_components → publishThemePageUpdated / publishThemeComponentUpdated → для каждого магазина с этой theme_id публикуется событие → ai получает сообщение → эмбеддинг → запись в theme_chunks (и при необходимости обновление существующих чанков по (shop_id, theme_id, route/key)).
2. **Товар:** создание или обновление товара в products → после коммита ProductUpdatedTopic.Publish → ai handleProductUpdated → сборка текста из title/description/tags/vendor/product_type → эмбеддинг → IndexProductChunk.

---

## Замечания

- В events не определяется подписка -  только топики. Подписки создаются в ai через pubsub.NewSubscription(events.ThemePageUpdatedTopic, "ai-index-theme-page", …).
- Имена топиков в Encore совпадают с первым аргументом NewTopic ("theme-page-updated", "theme-component-updated", "product-updated").
- При ошибке эмбеддинга или индексации в ai обработчик возвращает error -  Encore повторяет доставку (AtLeastOnce). Логи через rlog в ai.

---

## Кратко

Пакет **events** -  объявление трёх Pub/Sub топиков (theme-page-updated, theme-component-updated, product-updated) и типов сообщений для RAG. Издатели: shops (страницы и компоненты темы), products (товары). Подписчик: ai (эмбеддинг + запись в theme_chunks и product_chunks). Отдельного сервиса и API нет.
