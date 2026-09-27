CREATE TABLE rooms (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(100) NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE messages (
  id BIGSERIAL PRIMARY KEY,
  room_id BIGINT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  sender_username VARCHAR(50) NOT NULL,
  content TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT messages_content_not_empty CHECK (char_length(trim(content)) > 0),
  CONSTRAINT messages_content_max_length CHECK (char_length(content) <= 5000)
);

CREATE INDEX idx_messages_room_created_at ON messages(room_id, created_at DESC, id DESC);