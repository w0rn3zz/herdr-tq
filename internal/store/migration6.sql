ALTER TABLE projects ADD COLUMN task_prefix TEXT NOT NULL DEFAULT '';

CREATE TABLE task_counters (
  prefix TEXT PRIMARY KEY,
  last_number INTEGER NOT NULL
);
INSERT INTO task_counters(prefix, last_number)
SELECT 'L', COALESCE(MAX(CAST(substr(local_key, 3) AS INTEGER)), 0)
FROM tasks WHERE local_key GLOB 'L-[0-9]*';

CREATE INDEX tasks_ticket_upper ON tasks(upper(ticket));
