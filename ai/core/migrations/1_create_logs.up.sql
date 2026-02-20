CREATE TABLE ai_logs (
    id BIGSERIAL PRIMARY KEY,
    agent_name TEXT NOT NULL,
    query TEXT NOT NULL,
    response TEXT NOT NULL,
    tokens_used INT NOT NULL DEFAULT 0,
    error_message TEXT NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW()
);
