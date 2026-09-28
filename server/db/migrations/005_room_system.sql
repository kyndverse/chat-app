BEGIN;

-- DEVELOPMENT RESET
TRUNCATE TABLE messages,
rooms RESTART IDENTITY CASCADE;

-- USER SYSTEM ROLE
ALTER TABLE
  users
ADD
  COLUMN role VARCHAR(20) NOT NULL DEFAULT 'user';

ALTER TABLE
  users
ADD
  CONSTRAINT users_role_check CHECK (role IN ('user', 'admin'));

-- ROOMS
ALTER TABLE
  rooms
ADD
  COLUMN slug VARCHAR(100);

ALTER TABLE
  rooms
ADD
  COLUMN type VARCHAR(20) NOT NULL DEFAULT 'group';

ALTER TABLE
  rooms
ADD
  COLUMN created_by BIGINT;

ALTER TABLE
  rooms
ADD
  CONSTRAINT rooms_slug_unique UNIQUE (slug);

ALTER TABLE
  rooms
ADD
  CONSTRAINT rooms_type_check CHECK (type IN ('default', 'group'));

ALTER TABLE
  rooms
ADD
  CONSTRAINT rooms_created_by_fkey FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE
SET
  NULL;

ALTER TABLE
  rooms
ADD
  CONSTRAINT rooms_slug_not_empty CHECK (char_length(trim(slug)) > 0);

ALTER TABLE
  rooms
ADD
  CONSTRAINT rooms_slug_format CHECK (slug ~ '^[a-z0-9-]+$');

-- ROOM MEMBERS
CREATE TABLE room_members (
  room_id BIGINT NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
  user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  role VARCHAR(20) NOT NULL DEFAULT 'member',
  joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  PRIMARY KEY (room_id, user_id),
  CONSTRAINT room_members_role_check CHECK (role IN ('owner', 'admin', 'member'))
);

CREATE INDEX idx_room_members_user_id ON room_members(user_id);

-- DEFAULT ROOM
INSERT INTO
  rooms (
    name,
    slug,
    type,
    created_by
  )
VALUES
  (
    'General',
    'general',
    'default',
    NULL
  );

-- Sekarang rooms kosong sebelum seed, sehingga semua slug
-- sudah memiliki nilai dan bisa dibuat NOT NULL.
ALTER TABLE
  rooms
ALTER COLUMN
  slug
SET
  NOT NULL;

COMMIT;