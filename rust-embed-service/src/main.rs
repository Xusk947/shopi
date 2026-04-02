//! HTTP server for multimodal embeddings (text + images).

use axum::{
    extract::State,
    http::StatusCode,
    routing::post,
    Json, Router,
};
use base64::{engine::general_purpose::STANDARD as BASE64, Engine};
use embedder::{ensure_models, preprocess_image, MultimodalEmbedder, EMBED_DIM};
use serde::{Deserialize, Serialize};
use std::sync::{Arc, Mutex};
use tower_http::cors::{Any, CorsLayer};

#[derive(Clone)]
struct AppState {
    embedder: Arc<Mutex<MultimodalEmbedder>>,
}

#[derive(Deserialize)]
struct EmbedRequest {
    #[serde(default)]
    texts: Vec<String>,
    #[serde(default)]
    images: Vec<String>,
}

#[derive(Serialize)]
struct EmbedResponse {
    embeddings: Vec<Vec<f32>>,
    dimension: u32,
    device: String,
    model: String,
}

#[derive(Serialize)]
struct ErrorResponse {
    error: String,
}

async fn embed_handler(
    State(state): State<AppState>,
    Json(request): Json<EmbedRequest>,
) -> Result<Json<EmbedResponse>, (StatusCode, Json<ErrorResponse>)> {
    if request.texts.is_empty() && request.images.is_empty() {
        return Err((
            StatusCode::BAD_REQUEST,
            Json(ErrorResponse {
                error: "Provide at least one of 'texts' or 'images'".to_string(),
            }),
        ));
    }
    let (embeddings, device) = {
        let mut embedder = state.embedder.lock().unwrap();
        let device = embedder.get_device().to_string();
        let mut all = Vec::new();
        if !request.texts.is_empty() {
            let emb = embedder
                .embed_texts(&request.texts, "passage: ")
                .map_err(|e| {
                    (
                        StatusCode::INTERNAL_SERVER_ERROR,
                        Json(ErrorResponse {
                            error: format!("Embedding failed: {}", e),
                        }),
                    )
                })?;
            all.extend(emb);
        }
        if !request.images.is_empty() {
            let mut pixels_batch = Vec::with_capacity(request.images.len());
            for b64 in &request.images {
                let raw = b64.trim().strip_prefix("data:").unwrap_or(b64).trim();
                let comma = raw.find(';').and_then(|i| raw[i..].find(',').map(|j| i + j + 1));
                let payload = comma.map(|i| &raw[i..]).unwrap_or(raw);
                let bytes = BASE64.decode(payload).map_err(|e| {
                    (
                        StatusCode::BAD_REQUEST,
                        Json(ErrorResponse {
                            error: format!("Base64 decode failed: {}", e),
                        }),
                    )
                })?;
                let pixels = preprocess_image(&bytes).map_err(|e| {
                    (
                        StatusCode::INTERNAL_SERVER_ERROR,
                        Json(ErrorResponse {
                            error: format!("Image preprocess failed: {}", e),
                        }),
                    )
                })?;
                pixels_batch.push(pixels);
            }
            let emb = embedder.embed_images_from_pixels(&pixels_batch).map_err(|e| {
                (
                    StatusCode::INTERNAL_SERVER_ERROR,
                    Json(ErrorResponse {
                        error: format!("Embedding failed: {}", e),
                    }),
                )
            })?;
            all.extend(emb);
        }
        (all, device)
    };
    Ok(Json(EmbedResponse {
        dimension: EMBED_DIM as u32,
        embeddings,
        device,
        model: "nomic-embed-text-v1.5 + nomic-embed-vision-v1.5".to_string(),
    }))
}

async fn health_handler() -> Json<serde_json::Value> {
    Json(serde_json::json!({
        "status": "ok",
        "service": "embedder",
        "dimension": EMBED_DIM
    }))
}

#[tokio::main]
async fn main() -> anyhow::Result<()> {
    ensure_models("models").await?;
    let text_model = std::env::var("TEXT_MODEL_PATH")
        .unwrap_or_else(|_| "models/nomic-embed-text-v1.5/onnx/model.onnx".to_string());
    let tokenizer_path = std::env::var("TOKENIZER_PATH")
        .unwrap_or_else(|_| "models/nomic-embed-text-v1.5/tokenizer.json".to_string());
    let vision_model = std::env::var("VISION_MODEL_PATH")
        .unwrap_or_else(|_| "models/nomic-embed-vision-v1.5/onnx/model.onnx".to_string());

    println!("Loading Nomic text ONNX: {}", text_model);
    println!("Loading tokenizer: {}", tokenizer_path);
    println!("Loading Nomic vision ONNX: {}", vision_model);
    let embedder = MultimodalEmbedder::new(&text_model, &tokenizer_path, &vision_model)?;
    println!("✅ Models loaded (device: {})", embedder.get_device());

    let state = AppState {
        embedder: Arc::new(Mutex::new(embedder)),
    };

    let cors = CorsLayer::new()
        .allow_origin(Any)
        .allow_methods(Any)
        .allow_headers(Any);

    let app = Router::new()
        .route("/embed", post(embed_handler))
        .route("/health", axum::routing::get(health_handler))
        .layer(cors)
        .with_state(state);

    let port = std::env::var("PORT").unwrap_or_else(|_| "8080".to_string());
    let addr = format!("0.0.0.0:{}", port);
    let listener = tokio::net::TcpListener::bind(&addr).await?;

    println!("🚀 Embedder service on http://{}", addr);
    println!("   POST /embed -  texts + images → 768-d vectors (same space)");
    println!("   GET  /health -  health check");

    axum::serve(listener, app).await?;
    Ok(())
}
