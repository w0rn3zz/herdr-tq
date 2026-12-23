CREATE TABLE projects (
    key TEXT PRIMARY KEY NOT NULL,
    name TEXT NOT NULL,
    color TEXT NOT NULL DEFAULT '',
    archived INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE project_repos (
    path TEXT PRIMARY KEY NOT NULL,
    project TEXT NOT NULL REFERENCES projects(key)
);
ALTER TABLE tasks ADD COLUMN project TEXT REFERENCES projects(key);
CREATE INDEX tasks_project ON tasks(project);

-- Before projects, non-default profiles doubled as board groups.
INSERT INTO projects(key, name)
SELECT DISTINCT profile, profile FROM tasks WHERE profile NOT IN ('', 'personal');
UPDATE tasks SET project = profile WHERE profile NOT IN ('', 'personal');
