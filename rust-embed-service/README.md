# Embedder -  Multimodal embedding service (Rust)

High-performance embedding service for **text and images** in a **shared 768-d latent space**, using [Nomic nomic-embed-text-v1.5](https://huggingface.co/nomic-ai/nomic-embed-text-v1.5) and [nomic-embed-vision-v1.5](https://huggingface.co/nomic-ai/nomic-embed-vision-v1.5) via ONNX Runtime.

## Setup

From the **repo root** (where `gomake.yml` lives):

### 1. Models (auto-download or manual)

**Автозагрузка:** при первом запуске `embedder-run` или `embedder-inspect` модели скачиваются в `models/` с прогресс-баром, если их ещё нет (или файл слишком маленький). Дополнительный скрипт не обязателен.

**Вручную (опционально):**

```bash
gomake run embedder-download
```

Скачивает в `rust-embed-service/models/`:
- `nomic-embed-text-v1.5`: tokenizer + ONNX
- `nomic-embed-vision-v1.5`: ONNX (то же пространство эмбеддингов)

### 2. Build and run

```bash
gomake run embedder-run
```

Uses default paths and `PORT=8080`. Override with env vars:

```bash
TEXT_MODEL_PATH=... TOKENIZER_PATH=... VISION_MODEL_PATH=... PORT=9090 gomake run embedder-run
```

Or from `rust-embed-service/`: `cargo run --release` (defaults to `models/` in that dir).

### Inspect preprocessing and embeddings (debug)

To see how an image is preprocessed and what embeddings look like (as `.txt` files):

1. Put a test image at `rust-embed-service/test_fixtures/sample.jpg` (or pass path as first arg).
2. Run from repo root: `gomake run embedder-inspect`  
   Or from `rust-embed-service/`: `cargo run --release --bin inspect -- [image_path] [text]`.

Output in `rust-embed-service/output/`:
- **preprocessed_image.txt** -  tensor shape, min/max/mean, first 80 pixel values after resize + crop + normalize.
- **image_embedding.txt** -  768-d vector (one float per line) for the image.
- **text_preprocessing.txt** -  input text, prefix, prefixed string, token count, token IDs.
- **text_embedding.txt** -  768-d vector for the default or given text.

Override with env: `IMAGE=path/to.jpg TEXT="your text" cargo run --release --bin inspect`.

## API

### POST /embed

Generate embeddings for text and/or images. Vectors are in the same 768-d space (multimodal retrieval).

**Request:**

```json
{
  "texts": ["Hello world", "Another passage"],
  "images": ["<base64-encoded image>", "data:image/png;base64,..."]
}
```

- `texts`: optional list of strings (prefix `passage: ` is applied for indexing).
- `images`: optional list of base64-encoded images (optional `data:image/...;base64,` prefix).

**Response:**

```json
{
  "embeddings": [[0.1, 0.2, ...], ...],
  "dimension": 768,
  "device": "CPU",
  "model": "nomic-embed-text-v1.5 + nomic-embed-vision-v1.5"
}
```

Order: first all text embeddings, then all image embeddings.

### GET /health

```json
{
  "status": "ok",
  "service": "embedder",
  "dimension": 768
}
```

## Configuration

| Env | Default | Description |
|-----|---------|-------------|
| `TEXT_MODEL_PATH` | `models/nomic-embed-text-v1.5/onnx/model.onnx` | Text ONNX model |
| `TOKENIZER_PATH` | `models/nomic-embed-text-v1.5/tokenizer.json` | Tokenizer |
| `VISION_MODEL_PATH` | `models/nomic-embed-vision-v1.5/onnx/model.onnx` | Vision ONNX model |
| `PORT` | `8080` | HTTP port |

## Integration with Encore (ai service)

The Encore `ai` service can call this embedder over HTTP and return (or store) vectors for RAG/search. Set `EMBEDDER_URL` (e.g. `http://localhost:8080`) in the app and use the `ai.Embed` API.
