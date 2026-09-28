DELETE FROM
  messages;

ALTER TABLE
  messages DROP COLUMN sender_username;

ALTER TABLE
  messages
ADD
  COLUMN sender_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT;

CREATE INDEX idx_messages_sender_user_id ON messages(sender_user_id);