CREATE TABLE task_queue (
    task_id INTEGER PRIMARY KEY REFERENCES tasks(id) ON DELETE CASCADE,
    priority TEXT NOT NULL DEFAULT 'normal' CHECK (priority IN ('high', 'normal', 'low')),
    position INTEGER NOT NULL
);

CREATE TRIGGER dequeue_task AFTER UPDATE OF status, project ON tasks
WHEN NEW.status <> 'backlog' OR NEW.project IS NOT OLD.project
BEGIN
    DELETE FROM task_queue WHERE task_id = NEW.id;
END;
