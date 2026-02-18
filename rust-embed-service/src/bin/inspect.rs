//! Inspect preprocessing and embeddings: writes preprocessed image stats, token ids, and
//! embedding vectors to output/*.txt. Run from repo root or rust-embed-service:
//!   cargo run --bin inspect -- [image_path] [text]
//! Or: IMAGE=path.jpg TEXT="hello" cargo run --bin inspect
//! Place a test image at test_fixtures/sample.png (or pass path).

use embedder::{
    ensure_models, preprocess_image_stats, preprocess_image_with_steps,
    save_preprocessed_tensor_as_png, MultimodalEmbedder,
};
use std::env;
use std::fs;
use std::path::Path;

const TEXT_PREFIX: &str = "passage: ";

fn main() -> anyhow::Result<()> {
    let rt = tokio::runtime::Runtime::new()?;
    rt.block_on(ensure_models("models"))?;
    let args: Vec<String> = env::args().skip(1).collect();
    let image_path = env::var("IMAGE")
        .ok()
        .or_else(|| args.get(0).cloned())
        .or_else(|| Some("test_fixtures/sample.png".to_string()));
    let text = env::var("TEXT")
        .ok()
        .or_else(|| args.get(1).cloned())
        .unwrap_or_else(|| "Hello world".to_string());

    let out_dir = "output";
    fs::create_dir_all(out_dir)?;
    println!("Output directory: {}", out_dir);

    let text_model = env::var("TEXT_MODEL_PATH")
        .unwrap_or_else(|_| "models/nomic-embed-text-v1.5/onnx/model.onnx".to_string());
    let tokenizer_path = env::var("TOKENIZER_PATH")
        .unwrap_or_else(|_| "models/nomic-embed-text-v1.5/tokenizer.json".to_string());
    let vision_model = env::var("VISION_MODEL_PATH")
        .unwrap_or_else(|_| "models/nomic-embed-vision-v1.5/onnx/model.onnx".to_string());

    let mut embedder = MultimodalEmbedder::new(&text_model, &tokenizer_path, &vision_model)?;
    println!("Models loaded (device: {})", embedder.get_device());

    // --- Image: preprocess + stats + embedding + step PNGs ---
    if let Some(ref path) = image_path {
        let path = Path::new(path);
        if path.exists() {
            println!("Image: {}", path.display());
            let bytes = fs::read(path)?;
            let steps = preprocess_image_with_steps(&bytes)?;
            let pixels = &steps.tensor;

            steps.original.save(format!("{}/step0_original.png", out_dir))?;
            println!("  wrote {}/step0_original.png", out_dir);
            steps.resized.save(format!("{}/step1_resized.png", out_dir))?;
            println!("  wrote {}/step1_resized.png", out_dir);
            steps.crop_224.save(format!("{}/step2_crop_224.png", out_dir))?;
            println!("  wrote {}/step2_crop_224.png", out_dir);
            save_preprocessed_tensor_as_png(pixels, &format!("{}/step3_fed_to_model.png", out_dir))?;
            println!("  wrote {}/step3_fed_to_model.png", out_dir);

            let stats = preprocess_image_stats(pixels);
            let stats_path = format!("{}/preprocessed_image.txt", out_dir);
            fs::write(&stats_path, &stats)?;
            println!("  wrote {}", stats_path);

            let embeddings = embedder.embed_images_from_pixels(&[pixels.clone()])?;
            let vec = &embeddings[0];
            let vec_txt = vec
                .iter()
                .map(|v| format!("{:.8}", v))
                .collect::<Vec<_>>()
                .join("\n");
            let vec_header = format!("dimension: {}\n\n", vec.len());
            let vec_path = format!("{}/image_embedding.txt", out_dir);
            fs::write(&vec_path, vec_header + &vec_txt)?;
            println!("  wrote {}", vec_path);
        } else {
            println!("Image path not found: {}", path.display());
        }
    }

    // --- Text: token ids + embedding ---
    println!("Text: \"{}\" (prefix: \"{}\")", text, TEXT_PREFIX);
    let token_ids = embedder.get_text_token_ids(&text, TEXT_PREFIX)?;
    let preprocess_txt = format!(
        "input: \"{}\"\nprefix: \"{}\"\nprefixed: \"{}{}\"\nnum_tokens: {}\ntoken_ids: {:?}\n",
        text,
        TEXT_PREFIX,
        TEXT_PREFIX,
        text,
        token_ids.len(),
        token_ids
    );
    let preprocess_path = format!("{}/text_preprocessing.txt", out_dir);
    fs::write(&preprocess_path, &preprocess_txt)?;
    println!("  wrote {}", preprocess_path);

    let text_embeddings = embedder.embed_texts(&[text.to_string()], TEXT_PREFIX)?;
    let vec = &text_embeddings[0];
    let vec_txt = vec
        .iter()
        .map(|v| format!("{:.8}", v))
        .collect::<Vec<_>>()
        .join("\n");
    let vec_header = format!("dimension: {}\n\n", vec.len());
    let vec_path = format!("{}/text_embedding.txt", out_dir);
    fs::write(&vec_path, vec_header + &vec_txt)?;
    println!("  wrote {}", vec_path);

    println!("\nDone. Check {}/*.txt and {}/*.png", out_dir, out_dir);
    Ok(())
}
