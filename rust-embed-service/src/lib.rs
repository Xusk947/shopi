//! Core embedding logic: image preprocessing and Nomic text/vision embedder.
//! Used by the HTTP server and by the inspect binary.

use anyhow::{Context, Result};
use ort::{
    session::{builder::GraphOptimizationLevel, Session},
    value::Tensor,
};
use tokenizers::Tokenizer;

pub const EMBED_DIM: usize = 768;
pub const VISION_SIZE: u32 = 224;
pub const IMAGE_MEAN: [f32; 3] = [0.48145466, 0.4578275, 0.40821073];
pub const IMAGE_STD: [f32; 3] = [0.26862954, 0.26130258, 0.27577711];
const RESCALE_FACTOR: f32 = 1.0 / 255.0;
/// Minimum expected size for ONNX model files (avoid LFS pointers / truncated downloads).
const MIN_ONNX_BYTES: u64 = 10_000_000;

/// Preprocess image bytes to NCHW f32 tensor (1, 3, 224, 224) with CLIP-style normalization.
pub fn preprocess_image(bytes: &[u8]) -> Result<Vec<f32>> {
    let out = preprocess_image_with_steps(bytes)?.tensor;
    Ok(out)
}

/// Result of preprocessing with intermediate images for visualization.
pub struct PreprocessSteps {
    /// Normalized tensor [1, 3, 224, 224] NCHW (what the model receives).
    pub tensor: Vec<f32>,
    /// Decoded input image (RGB).
    pub original: image::RgbImage,
    /// After resize (shortest side = 224).
    pub resized: image::RgbImage,
    /// Center crop 224×224 (before normalize) -  именно это затем нормализуется в tensor.
    pub crop_224: image::RgbImage,
}

/// Like `preprocess_image` but also returns intermediate images to save as PNG.
pub fn preprocess_image_with_steps(bytes: &[u8]) -> Result<PreprocessSteps> {
    let img = image::load_from_memory(bytes)
        .map_err(|e| anyhow::anyhow!("Image decode failed: {}", e))?
        .to_rgb8();
    let original = img.clone();
    let (w, h) = (img.width(), img.height());
    let (resized_w, resized_h) = if w <= h {
        (VISION_SIZE, (h as f64 * VISION_SIZE as f64 / w as f64).max(1.0) as u32)
    } else {
        ((w as f64 * VISION_SIZE as f64 / h as f64).max(1.0) as u32, VISION_SIZE)
    };
    let resized = image::imageops::resize(
        &img,
        resized_w,
        resized_h,
        image::imageops::FilterType::Triangle,
    );
    let (rw, rh) = (resized.width(), resized.height());
    let crop_x = (rw.saturating_sub(VISION_SIZE)) / 2;
    let crop_y = (rh.saturating_sub(VISION_SIZE)) / 2;
    let mut tensor = vec![0.0f32; 3 * VISION_SIZE as usize * VISION_SIZE as usize];
    let mut crop_224 = image::RgbImage::new(VISION_SIZE, VISION_SIZE);
    for y in 0..VISION_SIZE {
        for x in 0..VISION_SIZE {
            let sx = (crop_x + x).min(rw.saturating_sub(1));
            let sy = (crop_y + y).min(rh.saturating_sub(1));
            let p = resized.get_pixel(sx, sy);
            crop_224.put_pixel(x, y, *p);
            for c in 0..3 {
                let v = (p[c] as f32) * RESCALE_FACTOR;
                let normalized = (v - IMAGE_MEAN[c]) / IMAGE_STD[c];
                let idx = c * (VISION_SIZE as usize * VISION_SIZE as usize)
                    + (y as usize * VISION_SIZE as usize)
                    + x as usize;
                tensor[idx] = normalized;
            }
        }
    }
    Ok(PreprocessSteps {
        tensor,
        original,
        resized,
        crop_224,
    })
}

/// Сохраняет нормализованный тензор (NCHW) как PNG: обратная нормализация в 0–255 для просмотра.
pub fn save_preprocessed_tensor_as_png(pixel_values: &[f32], path: &str) -> Result<()> {
    let mut img = image::RgbImage::new(VISION_SIZE, VISION_SIZE);
    for y in 0..VISION_SIZE {
        for x in 0..VISION_SIZE {
            let r = pixel_values[0 * (VISION_SIZE as usize * VISION_SIZE as usize) + (y as usize * VISION_SIZE as usize) + x as usize];
            let g = pixel_values[1 * (VISION_SIZE as usize * VISION_SIZE as usize) + (y as usize * VISION_SIZE as usize) + x as usize];
            let b = pixel_values[2 * (VISION_SIZE as usize * VISION_SIZE as usize) + (y as usize * VISION_SIZE as usize) + x as usize];
            let r = ((r * IMAGE_STD[0] + IMAGE_MEAN[0]) * 255.0).clamp(0.0, 255.0) as u8;
            let g = ((g * IMAGE_STD[1] + IMAGE_MEAN[1]) * 255.0).clamp(0.0, 255.0) as u8;
            let b = ((b * IMAGE_STD[2] + IMAGE_MEAN[2]) * 255.0).clamp(0.0, 255.0) as u8;
            img.put_pixel(x, y, image::Rgb([r, g, b]));
        }
    }
    img.save(path).context("save PNG")?;
    Ok(())
}

/// Human-readable stats and a small sample of the preprocessed pixel tensor (for debugging).
pub fn preprocess_image_stats(pixel_values: &[f32]) -> String {
    let n = pixel_values.len();
    let min = pixel_values.iter().cloned().fold(f32::INFINITY, f32::min);
    let max = pixel_values.iter().cloned().fold(f32::NEG_INFINITY, f32::max);
    let mean = pixel_values.iter().sum::<f32>() / n as f32;
    let sample: Vec<String> = pixel_values.iter().take(80).map(|v| format!("{:.6}", v)).collect();
    format!(
        "shape: [1, 3, {}, {}]  (NCHW)\nlen: {}\nmin: {:.6}\nmax: {:.6}\nmean: {:.6}\n\nfirst 80 values:\n{}\n",
        VISION_SIZE,
        VISION_SIZE,
        n,
        min,
        max,
        mean,
        sample.join(" ")
    )
}

const HF_TEXT_BASE: &str = "https://huggingface.co/nomic-ai/nomic-embed-text-v1.5/resolve/main";
const HF_VISION_BASE: &str = "https://huggingface.co/nomic-ai/nomic-embed-vision-v1.5/resolve/main";

/// One file to download: (url, relative path, minimum size in bytes; 0 = any).
fn model_files(base_dir: &std::path::Path) -> Vec<(String, std::path::PathBuf, u64)> {
    let m = |p: &str| base_dir.join(p);
    vec![
        (
            format!("{}/tokenizer.json", HF_TEXT_BASE),
            m("nomic-embed-text-v1.5/tokenizer.json"),
            10_000,
        ),
        (
            format!("{}/tokenizer_config.json", HF_TEXT_BASE),
            m("nomic-embed-text-v1.5/tokenizer_config.json"),
            100,
        ),
        (
            format!("{}/onnx/model.onnx", HF_TEXT_BASE),
            m("nomic-embed-text-v1.5/onnx/model.onnx"),
            MIN_ONNX_BYTES,
        ),
        (
            format!("{}/preprocessor_config.json", HF_VISION_BASE),
            m("nomic-embed-vision-v1.5/preprocessor_config.json"),
            100,
        ),
        (
            format!("{}/onnx/model.onnx", HF_VISION_BASE),
            m("nomic-embed-vision-v1.5/onnx/model.onnx"),
            MIN_ONNX_BYTES,
        ),
    ]
}

/// Ensure all model files exist under `base_dir`; download with progress bar if missing or too small.
/// Call this before creating `MultimodalEmbedder`. Uses async (call from `tokio::main` or `Runtime::block_on`).
pub async fn ensure_models(base_dir: &str) -> Result<()> {
    let base = std::path::Path::new(base_dir);
    let client = reqwest::Client::builder()
        .timeout(std::time::Duration::from_secs(3600))
        .build()
        .context("build HTTP client")?;
    for (url, path, min_bytes) in model_files(base) {
        let need = match std::fs::metadata(&path) {
            Ok(m) if m.is_file() && m.len() >= min_bytes => false,
            _ => true,
        };
        if !need {
            continue;
        }
        let name = path.file_name().and_then(|n| n.to_str()).unwrap_or("file");
        println!("Downloading {} ...", name);
        if let Some(parent) = path.parent() {
            std::fs::create_dir_all(parent).context("create model dir")?;
        }
        let resp = client
            .get(&url)
            .send()
            .await
            .context("request model file")?;
        let total = resp.content_length().unwrap_or(0);
        let mut file = tokio::fs::File::create(&path)
            .await
            .context("create output file")?;
        let pb = indicatif::ProgressBar::new(total);
        pb.set_style(
            indicatif::ProgressStyle::default_bar()
                .template("[{bar:40}] {bytes}/{total_bytes} ({eta})")
                .unwrap(),
        );
        let mut stream = resp.bytes_stream();
        let mut written: u64 = 0;
        use futures_util::StreamExt;
        while let Some(chunk) = stream.next().await {
            let chunk = chunk.context("read chunk")?;
            let n = chunk.len();
            tokio::io::AsyncWriteExt::write_all(&mut file, &chunk)
                .await
                .context("write chunk")?;
            written += n as u64;
            pb.set_position(written);
        }
        pb.finish_with_message("done");
        if total > 0 && written < min_bytes {
            anyhow::bail!(
                "Downloaded {} bytes for {}, expected at least {}",
                written,
                path.display(),
                min_bytes
            );
        }
    }
    Ok(())
}

pub fn layer_norm_inplace(x: &mut [f32]) {
    let n = x.len() as f32;
    let mean = x.iter().sum::<f32>() / n;
    for v in x.iter_mut() {
        *v -= mean;
    }
    let var = x.iter().map(|v| v * v).sum::<f32>() / n;
    let std = (var + 1e-12).sqrt();
    for v in x.iter_mut() {
        *v /= std;
    }
}

pub struct MultimodalEmbedder {
    text_session: Session,
    text_tokenizer: Tokenizer,
    vision_session: Session,
    device: String,
}

fn check_onnx_file(path: &str) -> Result<()> {
    let meta = std::fs::metadata(path).map_err(|e| anyhow::anyhow!("Model file {}: {}", path, e))?;
    if !meta.is_file() {
        anyhow::bail!("{} is not a file", path);
    }
    if meta.len() < MIN_ONNX_BYTES {
        anyhow::bail!(
            "Model file {} is too small ({} bytes). Likely corrupted or Git LFS pointer. Re-run: gomake run embedder-download",
            path,
            meta.len()
        );
    }
    Ok(())
}

impl MultimodalEmbedder {
    pub fn new(
        text_model_path: &str,
        tokenizer_path: &str,
        vision_model_path: &str,
    ) -> Result<Self> {
        check_onnx_file(text_model_path)?;
        check_onnx_file(vision_model_path)?;
        let builder = Session::builder()?
            .with_optimization_level(GraphOptimizationLevel::Level3)?
            .with_intra_threads(4)?;

        let (text_session, vision_session, device) = if let (Ok(t), Ok(v)) = (
            builder
                .clone()
                .with_execution_providers([ort::execution_providers::CUDAExecutionProvider::default().build()])?
                .commit_from_file(text_model_path),
            builder
                .clone()
                .with_execution_providers([ort::execution_providers::CUDAExecutionProvider::default().build()])?
                .commit_from_file(vision_model_path),
        ) {
            (t, v, "CUDA".to_string())
        } else {
            let t = builder
                .clone()
                .commit_from_file(text_model_path)
                .map_err(|e| {
                    anyhow::anyhow!(
                        "{}. If the file is corrupted or partial, remove it and run again to re-download: rm -f {}",
                        e,
                        text_model_path
                    )
                })?;
            let v = builder
                .commit_from_file(vision_model_path)
                .map_err(|e| {
                    anyhow::anyhow!(
                        "{}. If the file is corrupted or partial, remove it and run again: rm -f {}",
                        e,
                        vision_model_path
                    )
                })?;
            (t, v, "CPU".to_string())
        };

        let text_tokenizer = Tokenizer::from_file(tokenizer_path)
            .map_err(|e| anyhow::anyhow!("Failed to load tokenizer: {}", e))?;

        Ok(Self {
            text_session,
            text_tokenizer,
            vision_session,
            device,
        })
    }

    /// Tokenize text with prefix and return token IDs (for inspection/debug).
    pub fn get_text_token_ids(&self, text: &str, prefix: &str) -> Result<Vec<u32>> {
        let prefixed = format!("{}{}", prefix, text);
        let encoding = self
            .text_tokenizer
            .encode(prefixed, true)
            .map_err(|e| anyhow::anyhow!("Tokenization failed: {}", e))?;
        Ok(encoding.get_ids().to_vec())
    }

    pub fn embed_texts(&mut self, texts: &[String], prefix: &str) -> Result<Vec<Vec<f32>>> {
        if texts.is_empty() {
            return Ok(vec![]);
        }
        let mut out = Vec::with_capacity(texts.len());
        for text in texts {
            let prefixed = format!("{}{}", prefix, text);
            let encoding = self
                .text_tokenizer
                .encode(prefixed, true)
                .map_err(|e| anyhow::anyhow!("Tokenization failed: {}", e))?;
            let ids = encoding.get_ids();
            let mask = encoding.get_attention_mask();
            let seq_len = ids.len();

            let input_ids: Vec<i64> = ids.iter().map(|&x| x as i64).collect();
            let attention_mask: Vec<i64> = mask.iter().map(|&x| x as i64).collect();
            let token_type_ids = vec![0i64; seq_len];

            let input_ids_t = Tensor::from_array(([1, seq_len], input_ids.clone()))?;
            let attention_mask_t = Tensor::from_array(([1, seq_len], attention_mask.clone()))?;
            let token_type_ids_t = Tensor::from_array(([1, seq_len], token_type_ids))?;

            let outputs = self.text_session.run(ort::inputs![
                "input_ids" => &input_ids_t,
                "attention_mask" => &attention_mask_t,
                "token_type_ids" => &token_type_ids_t,
            ])?;

            let (shape, data) = outputs["last_hidden_state"].try_extract_tensor::<f32>()?;
            let hidden_size = shape[2] as usize;
            let mut pooled = vec![0.0f32; hidden_size];
            let mut sum_mask: f32 = 0.0;
            for (i, &m) in attention_mask.iter().enumerate() {
                if m == 0 {
                    continue;
                }
                sum_mask += 1.0;
                for d in 0..hidden_size {
                    pooled[d] += data[i * hidden_size + d];
                }
            }
            if sum_mask < 1e-9 {
                sum_mask = 1.0;
            }
            for v in pooled.iter_mut() {
                *v /= sum_mask;
            }
            layer_norm_inplace(&mut pooled);
            let norm: f32 = pooled.iter().map(|x| x * x).sum::<f32>().sqrt();
            let norm = if norm < 1e-9 { 1.0 } else { norm };
            out.push(pooled.iter().map(|x| x / norm).collect());
        }
        Ok(out)
    }

    pub fn embed_images_from_pixels(&mut self, pixel_batches: &[Vec<f32>]) -> Result<Vec<Vec<f32>>> {
        if pixel_batches.is_empty() {
            return Ok(vec![]);
        }
        let mut out = Vec::with_capacity(pixel_batches.len());
        for pixels in pixel_batches {
            let tensor = Tensor::from_array((
                [1, 3, VISION_SIZE as usize, VISION_SIZE as usize],
                pixels.clone(),
            ))?;
            let outputs = self.vision_session.run(ort::inputs!["pixel_values" => &tensor])?;
            let (shape, data) = outputs["last_hidden_state"].try_extract_tensor::<f32>()?;
            let hidden_size = shape[2] as usize;
            let mut vec: Vec<f32> = (0..hidden_size).map(|d| data[d]).collect();
            let norm: f32 = vec.iter().map(|x| x * x).sum::<f32>().sqrt();
            let norm = if norm < 1e-9 { 1.0 } else { norm };
            for v in vec.iter_mut() {
                *v /= norm;
            }
            out.push(vec);
        }
        Ok(out)
    }

    pub fn get_device(&self) -> &str {
        &self.device
    }
}

#[cfg(test)]
mod tests;
