# Бриф: rust-embed-service (эмбеддер)

**rust-embed-service** -  отдельный HTTP-сервис на Rust для получения мультимодальных эмбеддингов (текст и изображения) в общем 768-мерном пространстве. Не входит в Encore-приложение: запускается отдельным процессом или контейнером; сервис **ai** вызывает его по HTTP (EMBEDDER_URL) для RAG-индексации и поиска.

---

## Назначение

- **Эмбеддинги текста:** Nomic nomic-embed-text-v1.5 (ONNX + tokenizer). К текстам автоматически добавляется префикс `passage: ` для режима индексации; возвращаются нормализованные 768-d векторы.
- **Эмбеддинги изображений:** Nomic nomic-embed-vision-v1.5 (ONNX). Вход -  base64 или data URL; препроцессинг: декодирование, resize (короткая сторона 224), center crop 224×224, CLIP-нормализация. Векторы в том же 768-d пространстве, что и текст (мультимодальный поиск).
- **Единый API:** POST /embed принимает массивы `texts` и/или `images`; в ответе -  один массив `embeddings`: сначала векторы по всем текстам, затем по всем изображениям. Порядок важен для сопоставления с запросом.

---

## Структура проекта (rust-embed-service/)

| Файл / каталог | Назначение |
|----------------|------------|
| **Cargo.toml** | Крейт `embedder`; зависимости: axum, tokio, serde, ort (ONNX Runtime), tokenizers, base64, image, reqwest, indicatif, tower_http (cors). |
| **src/main.rs** | HTTP-сервер (Axum): POST /embed, GET /health. Загрузка моделей (ensure_models), создание MultimodalEmbedder, CORS, порт из PORT (по умолчанию 8080). Обработчик /embed: тексты с префиксом "passage: ", изображения -  base64 decode + preprocess_image → embed_images_from_pixels; ответ EmbedResponse (embeddings, dimension, device, model). |
| **src/lib.rs** | Ядро: EMBED_DIM=768, VISION_SIZE=224, препроцессинг изображений (preprocess_image, preprocess_image_with_steps, CLIP mean/std), ensure_models (скачивание с Hugging Face в models/ при первом запуске), MultimodalEmbedder (text + vision ONNX, CPU или CUDA), embed_texts (mean pooling + layer norm + L2 norm), embed_images_from_pixels. |
| **src/bin/inspect.rs** | Утилита для отладки: загрузка моделей, опционально препроцессинг картинки и запись в output/ (preprocessed_image.txt, image_embedding.txt, text_preprocessing.txt, text_embedding.txt). Запуск: cargo run --release --bin inspect [image_path] [text] или через env IMAGE, TEXT. |
| **Dockerfile** | Multi-stage: сборка Rust release, образ на debian:bookworm-slim; ENTRYPOINT /app/embedder; PORT=9090; модели ожидаются в volume /app/models или скачиваются при старте. |
| **README.md** | Инструкции: gomake run embedder-download, embedder-run, embedder-inspect; описание API и переменных окружения. |
| **models/** | Каталог для ONNX и tokenizer (nomic-embed-text-v1.5, nomic-embed-vision-v1.5); при отсутствии -  автозагрузка с Hugging Face. |
| **test_fixtures/** | Тестовое изображение для inspect (sample.png). |

---

## Зависимости

- **Внешние:** Hugging Face (nomic-ai/nomic-embed-text-v1.5, nomic-embed-vision-v1.5) -  tokenizer, ONNX-модели; при первом запуске ensure_models скачивает файлы в models/.
- **Кто вызывает:** только сервис **ai** (Encore): ai/core/embedder.go -  HTTP POST на EMBEDDER_URL/embed; ai/genkit_embedder.go регистрирует эмбеддер Genkit "nomic/rust-embed", вызывающий core.EmbedTextsAndImages. Никакие другие Encore-сервисы к rust-embed-service не обращаются.

---

## API (HTTP)

| Метод и путь | Описание |
|--------------|----------|
| **POST /embed** | Тело JSON: `{ "texts": ["..."], "images": ["<base64>", "data:image/...;base64,..."] }`. Хотя бы один из texts или images обязателен. Ответ: `{ "embeddings": [[f32, ...], ...], "dimension": 768, "device": "CPU"|"CUDA", "model": "nomic-embed-text-v1.5 + nomic-embed-vision-v1.5" }`. Порядок векторов: сначала по texts по порядку, затем по images по порядку. |
| **GET /health** | Ответ: `{ "status": "ok", "service": "embedder", "dimension": 768 }`. |

Ошибки: 400 при пустом запросе или невалидном base64; 500 при сбое эмбеддинга или препроцессинга; тело ошибки `{ "error": "..." }`.

---

## Конфигурация (переменные окружения)

| Переменная | По умолчанию | Описание |
|------------|--------------|----------|
| TEXT_MODEL_PATH | models/nomic-embed-text-v1.5/onnx/model.onnx | Путь к текстовой ONNX-модели. |
| TOKENIZER_PATH | models/nomic-embed-text-v1.5/tokenizer.json | Путь к tokenizer. |
| VISION_MODEL_PATH | models/nomic-embed-vision-v1.5/onnx/model.onnx | Путь к vision ONNX-модели. |
| PORT | 8080 | Порт HTTP-сервера. |

На стороне Encore (ai): **EMBEDDER_URL** -  базовый URL эмбеддера (например http://localhost:8080 или http://rust-embed-service:9090). Задаётся в секретах приложения или в env.

---

## Интеграция с ai

- **ai/core/embedder.go:** embedderBaseURL() читает EMBEDDER_URL (fallback http://localhost:8080). EmbedTexts, EmbedImages, EmbedTextsAndImages формируют JSON { texts, images } и делают POST на baseURL/embed; таймаут 60 с; парсят embeddings из ответа. Размерность 768 (EmbedDim) используется в индексации (theme_chunks, product_chunks, rule_chunks, knowledge_chunks) и в retrieval (pgvector).
- **ai/genkit_embedder.go:** при инициализации Genkit регистрируется эмбеддер с именем "nomic/rust-embed"; он вызывает core.EmbedTextsAndImages -  используется в RAG-поиске и при необходимости в других Genkit-флоу.
- **Подписки ai:** при получении событий ThemePageUpdated, ThemeComponentUpdated, ProductUpdated обработчики вызывают core.EmbedTexts(snippet) и записывают вектор в БД. Публичный POST /ai/embed и RAG retrieve также идут через этот эмбеддер.

Если EMBEDDER_URL недоступен, запросы к эмбеддеру завершаются ошибкой (индексация и RAG не выполняются до появления сервиса).

---

## Модели и устройство

- **Текст:** nomic-embed-text-v1.5 -  tokenizer + ONNX; префикс "passage: " для индексируемых отрывков; mean pooling по последнему hidden state + layer norm + L2 normalize.
- **Визуал:** nomic-embed-vision-v1.5 -  ONNX; вход NCHW [1, 3, 224, 224], нормализация ImageNet-стиль (константы в lib.rs); выход -  один вектор на изображение, L2-normalized.
- **Устройство:** при наличии CUDA используются CUDAExecutionProvider; иначе CPU. В ответе /embed и /health возвращается device (CPU или CUDA).

---

## Запуск и деплой

- **Локально (из корня репо):** `gomake run embedder-download` -  скачать модели в rust-embed-service/models/; `gomake run embedder-run` -  запуск сервера (PORT=8080 по умолчанию).
- **Docker:** образ собирается из Dockerfile; при старте контейнера нужно смонтировать volume с models/ или допустить скачивание при первом запросе (ensure_models в main). В инфра-конфиге Shopi rust-embed-service может быть отдельным сервисом с EMBEDDER_URL, указывающим на этот контейнер.

---

## Кратко

**rust-embed-service** -  отдельный HTTP-сервис на Rust (Axum + ONNX Runtime): мультимодальные эмбеддинги 768-d (Nomic text + vision в одном пространстве). POST /embed принимает texts и/или images (base64); ответ -  массив векторов (сначала тексты, потом изображения). Используется сервисом ai по EMBEDDER_URL для RAG-индексации и поиска. Модели -  из Hugging Face, автозагрузка в models/ при первом запуске; опционально CUDA. Dockerfile и утилита inspect для отладки препроцессинга и эмбеддингов.
