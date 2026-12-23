package store

type Project struct {
	Key      string   `json:"key"`
	Name     string   `json:"name"`
	Color    string   `json:"color,omitempty"`
	Archived bool     `json:"archived"`
	Repos    []string `json:"repos"`
}

func (t *Tx) Projects() ([]Project, error) {
	rows, err := t.query(`SELECT p.key,p.name,p.color,p.archived,coalesce(r.path,'') FROM projects p
 LEFT JOIN project_repos r ON r.project=p.key ORDER BY p.name COLLATE NOCASE,p.key,r.path`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		var p Project
		var path string
		if err := rows.Scan(&p.Key, &p.Name, &p.Color, &p.Archived, &path); err != nil {
			return nil, err
		}
		if len(out) == 0 || out[len(out)-1].Key != p.Key {
			p.Repos = []string{}
			out = append(out, p)
		}
		if path != "" {
			last := &out[len(out)-1]
			last.Repos = append(last.Repos, path)
		}
	}
	return out, rows.Err()
}

func (t *Tx) SaveProject(p Project) error {
	_, err := t.exec(`INSERT INTO projects(key,name,color,archived) VALUES(?,?,?,?)
 ON CONFLICT(key) DO UPDATE SET name=excluded.name, color=excluded.color, archived=excluded.archived`, p.Key, p.Name, p.Color, p.Archived)
	return err
}
func (t *Tx) LinkRepo(key, path string, add bool) error {
	if add {
		_, err := t.exec("INSERT INTO project_repos(project,path) VALUES(?,?)", key, path)
		return err
	}
	_, err := t.exec("DELETE FROM project_repos WHERE project=? AND path=?", key, path)
	return err
}
