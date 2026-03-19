CREATE TABLE telegram_users (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    telegram_id BIGINT      NOT NULL UNIQUE,
    user_id     UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    username    TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX telegram_users_user_idx ON telegram_users(user_id);

-- Связь: telegram chat_id → текущий conversation_id
CREATE TABLE telegram_conversations (
    telegram_chat_id   BIGINT PRIMARY KEY,
    conversation_id    UUID   NOT NULL REFERENCES conversations(id) ON DELETE CASCADE
);
