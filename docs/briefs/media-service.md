# Бриф: микросервис Media

Микросервис **media** в Shopi отвечает за загрузку, хранение и раздачу файлов (в первую очередь изображений): presigned URL для загрузки, сохранение оригиналов и WebP-копий, трансформации по запросу (resize, fit), CDN-эндпоинт и выдача байтов для AI.

---

## Назначение

- **Загрузка:** клиент получает presigned URL (POST upload-url), заливает файл напрямую в S3-совместимое хранилище, затем вызывает complete-upload; сервер проверяет наличие файла, обрабатывает изображение (конвертация в WebP при необходимости), сохраняет метаданные и увеличивает used_storage_bytes магазина.
- **Лимиты по магазину:** у каждого магазина -  max_file_size_bytes (по умолчанию 20MB), max_storage_bytes (2GB), used_storage_bytes; настройки создаются при первом обращении (getOrCreateStorageSettings).
- **Раздача:** публичные эндпоинты -  метаданные файла (GET files/:id), URL картинки с опциональными трансформациями (GET files/:id/url?w=&h=&fit=), raw-раздача GET /cdn/:mediaID (оригинал или редирект на кэшированную версию при w/h/fit).
- **Удаление:** удаление медиафайла (auth) -  удаление из media_cache, MediaCache и MediaOriginals, уменьшение used_storage_bytes, удаление записи media_files.
- **Для AI:** private GetImageBytes(mediaID) -  возвращает base64 + mime_type (предпочтительно WebP, лимит 4MB); вызывается сервисом ai для передачи картинок в LLM.

---

## Структура пакета (media/)

| Файл | Назначение |
|------|------------|
| **service.go** | Определение сервиса, БД `media`, бакеты MediaOriginals (приватный) и MediaCache (public), константы (DefaultMaxFileSize, DefaultMaxStorage, PresignedURLDuration), типы: MediaFile, MediaCacheEntry, UploadSession, ShopStorageSettings. |
| **upload.go** | CreateUploadURL (auth), CompleteUpload (auth), getOrCreateStorageSettings, GetStorageUsage (auth), UpdateStorageLimits (auth). Presigned URL на 15 минут, storage_key = shopID/sessionID/safeFilename. |
| **cdn.go** | GetMedia (public), GetImageURL (public, с трансформациями), ServeImage (public raw, /cdn/:mediaID), DeleteMedia (auth), ListMedia (auth), GetImageBytes (private). getMediaByID -  внутренняя выборка по id. |
| **processing.go** | processAndSaveMedia (decode image, конвертация в WebP в MediaCache при format != webp, insert media_files), getOrCreateTransformedCacheKey (resize по fit: cover/contain/fill, WebP, запись в media_cache), getOrCreateTransformedImage (URL по ключу), resizeCover. |
| **media_test.go** | Тесты. |
| **migrations/** | shop_storage_settings, media_files, media_cache, upload_sessions; миграция смены shop_id с UUID на TEXT. |

---

## Зависимости

- **Encore:** сервис с БД `media`, объектные бакеты `media-originals` (private) и `media-cache` (public) -  в инфра-конфиге S3 или GCS.
- **Внешние библиотеки:** image (jpeg, png, gif), github.com/deepteams/webp, github.com/nfnt/resize.
- **Вызывают media:** frontend (upload flow, галерея, удаление), ai (GetImageBytes по image_ids для чата и create-shop), products/shops -  привязка медиа к товарам по id.

---

## API (эндпоинты)

| Метод и путь | Доступ | Описание |
|--------------|--------|----------|
| POST `/media/upload-url` | auth | Тело: shop_id, filename, mime_type, file_size. Проверка лимитов магазина → presigned URL (MediaOriginals), запись upload_sessions. Ответ: upload_url, session_id, expires_at. |
| POST `/media/complete-upload` | auth | Тело: session_id, alt_text, original_filename. Проверка сессии (не completed, не expired), проверка наличия файла в бакете → processAndSaveMedia (оригинал + WebP в cache), обновление upload_sessions и used_storage_bytes. Ответ: media. |
| GET `/media/files/:mediaID` | public | Метаданные файла + URL (WebP или оригинал из MediaCache.PublicURL). |
| GET `/media/files/:mediaID/url` | public | Query: w, h, fit (cover/contain/fill). URL без трансформаций или getOrCreateTransformedImage → PublicURL кэшированной версии. |
| GET `/cdn/:mediaID` | public raw | При w/h/fit -  редирект на кэшированный URL; иначе стрим оригинала из MediaOriginals (Content-Type, Cache-Control, Content-Length). |
| DELETE `/media/files/:mediaID` | auth | Удаление всех записей media_cache по media_id, удаление объектов из MediaCache и MediaOriginals, уменьшение used_storage_bytes, удаление media_files. |
| GET `/media` | auth | Список медиа магазина: query shop_id, limit, offset. Ответ: media[], total. |
| GET `/media/storage/:shopID` | auth | Лимиты и использование хранилища магазина (getOrCreateStorageSettings). |
| PUT `/media/storage/:shopID` | auth | Обновление max_file_size_bytes, max_storage_bytes. |
| GET `/internal/media/:mediaID/bytes` | private | Байты изображения (base64), mime_type; предпочтительно WebP; лимит 4MB. Для AI. |

---

## Хранилище (бакеты)

- **media-originals:** загрузка по presigned URL, хранение исходных файлов. Ключ: `{shopID}/{sessionID}{.ext}`. Не публичный.
- **media-cache:** публичный бакет. Содержит: WebP-копии оригиналов (ключ как у оригинала, но .webp), трансформированные варианты (ключ `cache/{mediaID}/w=...&h=...&fit=....webp`). URL отдаётся через PublicURL для раздачи без подписи.

---

## Модели и БД

- **shop_storage_settings:** shop_id (TEXT), max_file_size_bytes, max_storage_bytes, used_storage_bytes, created_at, updated_at.
- **media_files:** id (UUID), shop_id, original_filename, mime_type, file_size_bytes, width, height, storage_key (оригинал в media-originals), webp_storage_key (в media-cache, опционально), alt_text, created_at, updated_at.
- **media_cache:** id, media_id (FK → media_files), transform_params (например "w=200&h=200&fit=cover"), storage_key, file_size_bytes, width, height, created_at.
- **upload_sessions:** id, shop_id, presigned_url, storage_key, expires_at, completed, media_id (после complete), created_at.

---

## Обработка изображений

- **CompleteUpload:** после проверки сессии и Attrs в MediaOriginals -  image.Decode (jpeg/png/gif); если формат не webp -  конвертация в WebP (Quality 85), запись в MediaCache по ключу с суффиксом .webp. Метаданные (width, height, mime_type, storage_key, webp_storage_key) сохраняются в media_files.
- **Трансформации:** источник для ресайза -  WebP в cache или оригинал. fit: cover (crop по центру до target size), contain (Thumbnail), fill (Resize). Результат -  WebP в MediaCache, ключ `cache/{mediaID}/{params}.webp`, запись в media_cache. Повторный запрос с теми же params отдаёт существующий ключ/URL.

---

## Потоки

1. **Загрузка с фронта:** Frontend (auth) → POST upload-url (shop_id, filename, size, mime) → presigned URL; клиент PUT в этот URL; POST complete-upload (session_id, alt_text) → обработка, запись media, ответ с media (в т.ч. URL).
2. **Показ картинки:** Витрина или дашборд запрашивают GET /media/files/:id или GET /media/files/:id/url?w=200&h=200 → метаданные + URL из MediaCache; браузер грузит по PublicURL или через GET /cdn/:id (редирект или стрим оригинала).
3. **AI:** ai по image_ids вызывает GET internal/media/:id/bytes → base64 + mime для передачи в LLM (лимит 4MB на файл).

---

## Константы

- DefaultMaxFileSize: 20MB.
- DefaultMaxStorage: 2GB на магазин.
- PresignedURLDuration: 15 минут.
- maxImageBytesForAI: 4MB (отсечка в GetImageBytes).
- imgCacheControl: "public, max-age=31536000, immutable" для раздачи по /cdn.

---

## Замечания

- Проверка прав «пользователь имеет доступ к этому магазину» при upload/list/delete не выполняется в media -  предполагается, что вызывающий фронт или другой сервис уже ограничивает операции по своим правилам (например, только владелец магазина). При необходимости проверку можно добавить через вызов shops или общий auth context.
- upload_sessions не очищаются по истечении expires_at; при желании можно добавить cron или TTL.
- DeleteMedia не проверяет shop_id -  любой авторизованный пользователь может удалить любой media по id; привязка к магазину и владельцу обычно обеспечивается на уровне UI/API вызывающей стороны.

---

## Кратко

Микросервис **media** -  загрузка файлов через presigned URL в media-originals, автоматическая конвертация в WebP в media-cache, лимиты по магазину, трансформации (w/h/fit) с кэшем в БД и бакете, публичная раздача по URL и raw /cdn/:id, private GetImageBytes для AI. БД media, бакеты Encore objects (S3/GCS).
