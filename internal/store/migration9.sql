CREATE TABLE project_decisions (
    id INTEGER PRIMARY KEY,
    project TEXT NOT NULL REFERENCES projects(key),
    created_at TEXT NOT NULL,
    text TEXT NOT NULL
);
CREATE INDEX project_decisions_by_project ON project_decisions(project, id);
