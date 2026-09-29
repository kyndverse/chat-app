BEGIN;

CREATE TABLE users (
  id BIGSERIAL PRIMARY KEY,
  username VARCHAR(32) NOT NULL UNIQUE,
  password_hash TEXT NOT NULL,
  role VARCHAR(20) NOT NULL DEFAULT 'user',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT users_username_not_empty CHECK (char_length(trim(username)) > 0),
  CONSTRAINT users_role_check CHECK (role IN ('user', 'admin'))
);

CREATE TABLE sessions (
  id BIGSERIAL PRIMARY KEY,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash BYTEA NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sessions_user_id ON sessions(user_id);

CREATE INDEX idx_sessions_expires_at ON sessions(expires_at);

CREATE TABLE rooms (
  id BIGSERIAL PRIMARY KEY,
  name VARCHAR(100) NOT NULL UNIQUE,
  slug VARCHAR(100) NOT NULL,
  type VARCHAR(20) NOT NULL DEFAULT 'group',
  created_by BIGINT REFERENCES users(id) ON DELETE
  SET
    NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT rooms_slug_unique UNIQUE (slug),
    CONSTRAINT rooms_type_check CHECK (type IN ('default', 'group')),
    CONSTRAINT rooms_slug_not_empty CHECK (char_length(trim(slug)) > 0),
    CONSTRAINT rooms_slug_format CHECK (slug ~ '^[a-z0-9-]+$')
);

CREATE TABLE room_members (
  room_id BIGINT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role VARCHAR(20) NOT NULL DEFAULT 'member',
  joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (room_id, user_id),
  CONSTRAINT room_members_role_check CHECK (role IN ('owner', 'admin', 'member'))
);

CREATE INDEX idx_room_members_user_id ON room_members(user_id);

CREATE TABLE messages (
  id BIGSERIAL PRIMARY KEY,
  room_id BIGINT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  sender_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
  content TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  CONSTRAINT messages_content_not_empty CHECK (char_length(trim(content)) > 0),
  CONSTRAINT messages_content_max_length CHECK (char_length(content) <= 5000)
);

CREATE INDEX idx_messages_room_created_at ON messages(room_id, created_at DESC, id DESC);

CREATE INDEX idx_messages_sender_user_id ON messages(sender_user_id);

INSERT INTO
  rooms (name, slug, type, created_by)
VALUES
  ('General', 'general', 'default', NULL);

COMMIT;