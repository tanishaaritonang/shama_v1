-- +migrate Up
-- +migrate NOTRANS
CREATE TABLE IF NOT EXISTS messages (
    id BIGSERIAL PRIMARY KEY,
    content TEXT NOT NULL,
    channel VARCHAR(255) NOT NULL,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_messages_channel ON messages(channel);
CREATE INDEX idx_messages_user_id ON messages(user_id);

-- +migrate Down
DROP TABLE IF EXISTS messages;
