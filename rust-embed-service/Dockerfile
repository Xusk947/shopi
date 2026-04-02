# Build stage
FROM rust:1.83-bookworm AS builder
WORKDIR /app

COPY Cargo.toml ./
COPY src ./src

RUN cargo build --release

# Run stage: minimal image, models via volume
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app

COPY --from=builder /app/target/release/embedder /app/embedder

ENV PORT=9090
EXPOSE 9090

# Models directory: mount volume or download on first run
RUN mkdir -p /app/models
ENTRYPOINT ["/app/embedder"]
