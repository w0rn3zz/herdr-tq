ALTER TABLE tasks ADD COLUMN archived INTEGER NOT NULL DEFAULT 0
  CHECK (archived = 0 OR (archived = 1 AND status = 'done'));
