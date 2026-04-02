#[cfg(test)]
mod tests {
    use crate::{
        layer_norm_inplace, preprocess_image, preprocess_image_stats,
        MultimodalEmbedder, EMBED_DIM, VISION_SIZE,
    };
    use std::fs;

    const TEST_TEXT_MODEL: &str = "models/nomic-embed-text-v1.5/onnx/model.onnx";
    const TEST_TOKENIZER: &str = "models/nomic-embed-text-v1.5/tokenizer.json";
    const TEST_VISION_MODEL: &str = "models/nomic-embed-vision-v1.5/onnx/model.onnx";
    const TEST_IMAGE: &str = "test_fixtures/sample.png";

    fn create_embedder() -> MultimodalEmbedder {
        MultimodalEmbedder::new(TEST_TEXT_MODEL, TEST_TOKENIZER, TEST_VISION_MODEL)
            .expect("Failed to create embedder")
    }

    fn get_test_image_bytes() -> Vec<u8> {
        fs::read(TEST_IMAGE).expect("Failed to read test image")
    }

    fn cosine_similarity(a: &[f32], b: &[f32]) -> f32 {
        assert_eq!(a.len(), b.len());
        let dot: f32 = a.iter().zip(b.iter()).map(|(x, y)| x * y).sum();
        let norm_a: f32 = a.iter().map(|x| x * x).sum::<f32>().sqrt();
        let norm_b: f32 = b.iter().map(|x| x * x).sum::<f32>().sqrt();
        if norm_a < 1e-9 || norm_b < 1e-9 {
            return 0.0;
        }
        dot / (norm_a * norm_b)
    }

    fn euclidean_distance(a: &[f32], b: &[f32]) -> f32 {
        assert_eq!(a.len(), b.len());
        a.iter()
            .zip(b.iter())
            .map(|(x, y)| (x - y) * (x - y))
            .sum::<f32>()
            .sqrt()
    }

    mod text_embedding_tests {
        use super::*;

        #[test]
        fn test_embed_single_text() {
            let mut embedder = create_embedder();
            let embeddings = embedder
                .embed_texts(&["hello world".to_string()], "passage: ")
                .expect("Failed to embed text");
            assert_eq!(embeddings.len(), 1);
            assert_eq!(embeddings[0].len(), EMBED_DIM);
        }

        #[test]
        fn test_embed_multiple_texts() {
            let mut embedder = create_embedder();
            let texts = vec![
                "hello world".to_string(),
                "rust programming".to_string(),
                "machine learning".to_string(),
            ];
            let embeddings = embedder
                .embed_texts(&texts, "passage: ")
                .expect("Failed to embed texts");
            assert_eq!(embeddings.len(), 3);
            for emb in &embeddings {
                assert_eq!(emb.len(), EMBED_DIM);
            }
        }

        #[test]
        fn test_text_embedding_is_unit_vector() {
            let mut embedder = create_embedder();
            let embeddings = embedder
                .embed_texts(&["test document".to_string()], "passage: ")
                .expect("Failed to embed text");
            let norm: f32 = embeddings[0].iter().map(|x| x * x).sum::<f32>().sqrt();
            assert!((norm - 1.0).abs() < 1e-6, "Embedding should be unit normalized");
        }

        #[test]
        fn test_same_text_produces_same_embedding() {
            let mut embedder = create_embedder();
            let text = "consistent output test".to_string();
            let emb1 = embedder
                .embed_texts(&[text.clone()], "passage: ")
                .expect("Failed to embed");
            let emb2 = embedder
                .embed_texts(&[text.clone()], "passage: ")
                .expect("Failed to embed");
            let sim = cosine_similarity(&emb1[0], &emb2[0]);
            assert!((sim - 1.0).abs() < 1e-6, "Same text should produce identical embedding");
        }

        #[test]
        fn test_different_texts_produce_different_embeddings() {
            let mut embedder = create_embedder();
            let emb1 = embedder
                .embed_texts(&["cat".to_string()], "passage: ")
                .expect("Failed to embed");
            let emb2 = embedder
                .embed_texts(&["dog".to_string()], "passage: ")
                .expect("Failed to embed");
            let sim = cosine_similarity(&emb1[0], &emb2[0]);
            assert!(sim < 0.99, "Different texts should produce different embeddings");
        }

        #[test]
        fn test_semantic_similarity_rag() {
            let mut embedder = create_embedder();
            let query = embedder
                .embed_texts(&["What is machine learning?".to_string()], "query: ")
                .expect("Failed to embed query");
            let relevant = embedder
                .embed_texts(&["ML is a subset of AI that learns from data".to_string()], "passage: ")
                .expect("Failed to embed relevant");
            let irrelevant = embedder
                .embed_texts(&["The weather is nice today".to_string()], "passage: ")
                .expect("Failed to embed irrelevant");
            let sim_relevant = cosine_similarity(&query[0], &relevant[0]);
            let sim_irrelevant = cosine_similarity(&query[0], &irrelevant[0]);
            assert!(
                sim_relevant > sim_irrelevant,
                "Semantic search: relevant doc should be closer to query than irrelevant doc"
            );
        }

        #[test]
        fn test_empty_text_list() {
            let mut embedder = create_embedder();
            let embeddings = embedder.embed_texts(&[], "passage: ").expect("Should handle empty list");
            assert!(embeddings.is_empty());
        }

        #[test]
        fn test_empty_text_in_list() {
            let mut embedder = create_embedder();
            let embeddings = embedder
                .embed_texts(&["".to_string()], "passage: ")
                .expect("Should handle empty string");
            assert_eq!(embeddings.len(), 1);
            assert_eq!(embeddings[0].len(), EMBED_DIM);
        }
    }

    mod image_embedding_tests {
        use super::*;

        #[test]
        fn test_embed_single_image() {
            let mut embedder = create_embedder();
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess image");
            let embeddings = embedder
                .embed_images_from_pixels(&[pixels])
                .expect("Failed to embed image");
            assert_eq!(embeddings.len(), 1);
            assert_eq!(embeddings[0].len(), EMBED_DIM);
        }

        #[test]
        fn test_image_embedding_is_unit_vector() {
            let mut embedder = create_embedder();
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess image");
            let embeddings = embedder
                .embed_images_from_pixels(&[pixels])
                .expect("Failed to embed");
            let norm: f32 = embeddings[0].iter().map(|x| x * x).sum::<f32>().sqrt();
            assert!((norm - 1.0).abs() < 1e-6, "Image embedding should be unit normalized");
        }

        #[test]
        fn test_same_image_same_embedding() {
            let mut embedder = create_embedder();
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess");
            let emb1 = embedder
                .embed_images_from_pixels(&[pixels.clone()])
                .expect("Failed to embed");
            let emb2 = embedder
                .embed_images_from_pixels(&[pixels.clone()])
                .expect("Failed to embed");
            let sim = cosine_similarity(&emb1[0], &emb2[0]);
            assert!((sim - 1.0).abs() < 1e-6, "Same image should produce identical embedding");
        }

        #[test]
        fn test_empty_image_batch() {
            let mut embedder = create_embedder();
            let embeddings = embedder
                .embed_images_from_pixels(&[])
                .expect("Should handle empty batch");
            assert!(embeddings.is_empty());
        }
    }

    mod cross_modal_tests {
        use super::*;

        #[test]
        fn test_text_image_cross_modal_distance() {
            let mut embedder = create_embedder();
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess");
            let img_emb = embedder
                .embed_images_from_pixels(&[pixels])
                .expect("Failed to embed");
            let txt_emb = embedder
                .embed_texts(&["test image".to_string()], "passage: ")
                .expect("Failed to embed text");
            let dist = euclidean_distance(&img_emb[0], &txt_emb[0]);
            assert!(
                dist > 0.1 && dist < 3.0,
                "Cross-modal distance should be reasonable, got {}",
                dist
            );
        }
    }

    mod preprocessing_tests {
        use super::*;

        #[test]
        fn test_preprocess_image_output_shape() {
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess");
            let expected_len = 3 * VISION_SIZE as usize * VISION_SIZE as usize;
            assert_eq!(pixels.len(), expected_len);
        }

        #[test]
        fn test_preprocess_image_value_range() {
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess");
            let min = pixels.iter().cloned().fold(f32::INFINITY, f32::min);
            let max = pixels.iter().cloned().fold(f32::NEG_INFINITY, f32::max);
            assert!(min > -10.0 && max < 10.0, "Normalized values should be in reasonable range");
        }

        #[test]
        fn test_preprocess_image_stats_format() {
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess");
            let stats = preprocess_image_stats(&pixels);
            assert!(stats.contains("shape: [1, 3, 224, 224]"));
            assert!(stats.contains("len: 150528"));
        }

        #[test]
        fn test_preprocess_invalid_image_fails() {
            let invalid_bytes = b"This is not an image".to_vec();
            let result = preprocess_image(&invalid_bytes);
            assert!(result.is_err(), "Invalid image data should fail preprocessing");
        }
    }

    mod tokenization_tests {
        use super::*;

        #[test]
        fn test_get_text_token_ids() {
            let embedder = create_embedder();
            let ids = embedder
                .get_text_token_ids("hello world", "query: ")
                .expect("Failed to tokenize");
            assert!(!ids.is_empty(), "Should produce token IDs");
            assert!(ids.len() <= 20, "Short text should produce reasonable token count");
        }

        #[test]
        fn test_token_ids_include_prefix() {
            let embedder = create_embedder();
            let ids = embedder
                .get_text_token_ids("test", "query: ")
                .expect("Failed to tokenize");
            let prefix_ids = embedder
                .get_text_token_ids("", "query: ")
                .expect("Failed to tokenize prefix");
            assert!(
                ids.len() > prefix_ids.len(),
                "Text with prefix should have more tokens than prefix alone"
            );
        }
    }

    mod layer_norm_tests {
        use super::*;

        #[test]
        fn test_layer_norm_inplace() {
            let mut data = vec![1.0f32, 2.0, 3.0, 4.0, 5.0];
            layer_norm_inplace(&mut data);
            let mean: f32 = data.iter().sum::<f32>() / data.len() as f32;
            assert!(
                mean.abs() < 1e-6,
                "Layer norm should zero-center the data, mean={}",
                mean
            );
        }

        #[test]
        fn test_layer_norm_preserves_dimensions() {
            let mut data = vec![1.0f32, 2.0, 3.0];
            let len = data.len();
            layer_norm_inplace(&mut data);
            assert_eq!(data.len(), len, "Layer norm should not change data length");
        }
    }

    mod device_tests {
        use super::*;

        #[test]
        fn test_get_device_returns_valid() {
            let embedder = create_embedder();
            let device = embedder.get_device();
            assert!(
                device == "CUDA" || device == "CPU",
                "Device should be CUDA or CPU, got {}",
                device
            );
        }
    }

    mod search_ranking_tests {
        use super::*;

        #[test]
        fn test_rag_top_k_retrieval() {
            let mut embedder = create_embedder();
            let query = embedder
                .embed_texts(&["artificial intelligence".to_string()], "query: ")
                .expect("Failed to embed query");
            let corpus = vec![
                "Python is a programming language".to_string(),
                "AI and machine learning are related fields".to_string(),
                "The Eiffel Tower is in Paris".to_string(),
                "Deep learning is a subset of ML".to_string(),
            ];
            let corpus_embs = embedder
                .embed_texts(&corpus, "passage: ")
                .expect("Failed to embed corpus");
            let mut similarities: Vec<(usize, f32)> = corpus_embs
                .iter()
                .enumerate()
                .map(|(i, emb)| (i, cosine_similarity(&query[0], emb)))
                .collect();
            similarities.sort_by(|a, b| b.1.partial_cmp(&a.1).unwrap());
            let top_idx = similarities[0].0;
            assert!(
                top_idx == 1 || top_idx == 3,
                "Top result should be AI/ML related, got index {} (corpus[{}])",
                top_idx, corpus[top_idx]
            );
        }

        #[test]
        fn test_search_vs_passage_prefix_difference() {
            let mut embedder = create_embedder();
            let text = "neural networks".to_string();
            let search_emb = embedder
                .embed_texts(&[text.clone()], "query: ")
                .expect("Failed search embed");
            let passage_emb = embedder
                .embed_texts(&[text.clone()], "passage: ")
                .expect("Failed passage embed");
            let sim = cosine_similarity(&search_emb[0], &passage_emb[0]);
            assert!(
                sim > 0.9 && sim < 1.0,
                "Same text with different prefixes should be similar but not identical, got {}",
                sim
            );
        }
    }

    mod edge_cases {
        use super::*;

        #[test]
        fn test_very_long_text() {
            let mut embedder = create_embedder();
            let long_text = "word ".repeat(1000);
            let result = embedder.embed_texts(&[long_text], "passage: ");
            assert!(result.is_ok(), "Should handle very long text");
            if let Ok(embeddings) = result {
                assert_eq!(embeddings[0].len(), EMBED_DIM);
            }
        }

        #[test]
        fn test_text_with_special_characters() {
            let mut embedder = create_embedder();
            let special_texts = vec![
                "Hello! @#$%^&*() 中文العربية".to_string(),
                "Emoji test 😀🎉🔥".to_string(),
                "Math: ∑∞∫∂√∞≈≠≤≥".to_string(),
                "Code: fn main() { println!(\"test\"); }".to_string(),
            ];
            for text in special_texts {
                let result = embedder.embed_texts(&[text.clone()], "passage: ");
                assert!(result.is_ok(), "Should handle special characters: {}", text);
            }
        }

        #[test]
        fn test_unicode_text_embedding() {
            let mut embedder = create_embedder();
            let unicode_texts = vec![
                "日本語テキスト".to_string(),
                "한국어 텍스트".to_string(),
                "العربية".to_string(),
                "עברית".to_string(),
                "नमस्ते".to_string(),
            ];
            for text in unicode_texts {
                let result = embedder.embed_texts(&[text.clone()], "passage: ");
                assert!(result.is_ok(), "Should handle unicode: {}", text);
                if let Ok(embeddings) = result {
                    assert_eq!(embeddings[0].len(), EMBED_DIM);
                }
            }
        }

        #[test]
        fn test_image_aspect_ratio_variance() {
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess");
            assert_eq!(pixels.len(), 3 * 224 * 224);
        }

        #[test]
        fn test_momentum_search_consistency() {
            let mut embedder = create_embedder();
            let text = "consistent hashing and distributed systems".to_string();
            let mut similarities = Vec::new();
            for _ in 0..5 {
                let emb1 = embedder
                    .embed_texts(&[text.clone()], "passage: ")
                    .expect("Failed to embed");
                let emb2 = embedder
                    .embed_texts(&[text.clone()], "passage: ")
                    .expect("Failed to embed");
                similarities.push(cosine_similarity(&emb1[0], &emb2[0]));
            }
            let min_sim = similarities.iter().cloned().fold(f32::INFINITY, f32::min);
            assert!(
                min_sim > 0.9999,
                "Embeddings should be highly consistent across calls, min_sim={}",
                min_sim
            );
        }

        #[test]
        fn test_batch_size_handling() {
            let mut embedder = create_embedder();
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess");
            let batch = vec![pixels; 10];
            let result = embedder.embed_images_from_pixels(&batch);
            assert!(result.is_ok(), "Should handle batch of 10 images");
            if let Ok(embeddings) = result {
                assert_eq!(embeddings.len(), 10);
            }
        }

        #[test]
        fn test_vector_space_orthogonality() {
            let mut embedder = create_embedder();
            let emb1 = embedder
                .embed_texts(&["apple fruit orange".to_string()], "passage: ")
                .expect("Failed to embed");
            let emb2 = embedder
                .embed_texts(&["car truck vehicle automobile".to_string()], "passage: ")
                .expect("Failed to embed");
            let emb3 = embedder
                .embed_texts(&["computer laptop screen keyboard".to_string()], "passage: ")
                .expect("Failed to embed");
            let sim_12 = cosine_similarity(&emb1[0], &emb2[0]);
            let sim_13 = cosine_similarity(&emb1[0], &emb3[0]);
            let sim_23 = cosine_similarity(&emb2[0], &emb3[0]);
            let avg_sim = (sim_12 + sim_13 + sim_23) / 3.0;
            assert!(
                avg_sim < 0.85,
                "Semantically different topics should have lower similarity, avg={}",
                avg_sim
            );
        }

        #[test]
        fn test_embedding_dimension_exact() {
            let mut embedder = create_embedder();
            let text_emb = embedder
                .embed_texts(&["test".to_string()], "passage: ")
                .expect("Failed to embed text");
            let bytes = get_test_image_bytes();
            let pixels = preprocess_image(&bytes).expect("Failed to preprocess");
            let img_emb = embedder
                .embed_images_from_pixels(&[pixels])
                .expect("Failed to embed image");
            assert_eq!(
                text_emb[0].len(),
                EMBED_DIM,
                "Text embedding dimension should be exactly {}",
                EMBED_DIM
            );
            assert_eq!(
                img_emb[0].len(),
                EMBED_DIM,
                "Image embedding dimension should be exactly {}",
                EMBED_DIM
            );
        }

        #[test]
        fn test_near_duplicates_high_similarity() {
            let mut embedder = create_embedder();
            let emb1 = embedder
                .embed_texts(&["The quick brown fox jumps over the lazy dog".to_string()], "passage: ")
                .expect("Failed to embed");
            let emb2 = embedder
                .embed_texts(&["The quick brown fox jumps over the lazy dog.".to_string()], "passage: ")
                .expect("Failed to embed");
            let emb3 = embedder
                .embed_texts(&["A quick brown fox jumps over a lazy dog".to_string()], "passage: ")
                .expect("Failed to embed");
            let sim_12 = cosine_similarity(&emb1[0], &emb2[0]);
            let sim_13 = cosine_similarity(&emb1[0], &emb3[0]);
            assert!(
                sim_12 > sim_13,
                "Near-duplicates (diff only in period) should be more similar than paraphrases"
            );
            assert!(
                sim_12 > 0.95,
                "Near-duplicates should have very high similarity, got {}",
                sim_12
            );
        }

        #[test]
        fn test_zero_near_zero_handling() {
            layer_norm_inplace(&mut []);
            layer_norm_inplace(&mut [0.0f32]);
            layer_norm_inplace(&mut [1e-10f32, -1e-10f32]);
        }
    }
}
