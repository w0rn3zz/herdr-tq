ALTER TABLE projects ADD COLUMN path TEXT NOT NULL DEFAULT '';
CREATE UNIQUE INDEX project_path ON projects(path) WHERE path <> '';
