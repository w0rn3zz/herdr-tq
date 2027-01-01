package store

type ProjectDefaults struct {
	Profile string `toml:"profile" json:"default_profile,omitempty"`
	Route   string `toml:"route" json:"default_route,omitempty"`
}

type Project struct {
	ProjectDefaults
	SessionVerifying bool     `json:"-"`
	SessionPending   bool     `json:"-"`
	SessionAgent     string   `json:"-"`
	SessionFolder    string   `json:"-"`
	SessionID        string   `json:"-"`
	SessionNonce     string   `json:"-"`
	SessionTerminal  string   `json:"-"`
	SessionSpace     string   `json:"session_space,omitempty"`
	SessionTab       string   `json:"session_tab,omitempty"`
	TaskPrefix       string   `json:"task_prefix,omitempty"`
	Key              string   `json:"key"`
	Name             string   `json:"name"`
	Path             string   `json:"path,omitempty"`
	Color            string   `json:"color,omitempty"`
	Archived         bool     `json:"archived"`
	Repos            []string `json:"repos"`
}

func (t *Tx) Projects() ([]Project, error) {
	rows, err := t.query(`SELECT p.key,p.name,p.path,p.color,p.archived,p.default_profile,p.default_route,p.task_prefix,p.session_terminal,p.session_space,p.session_agent,p.session_folder,p.session_id,p.session_nonce,p.session_pending,p.session_verifying,coalesce(r.path,'') FROM projects p
 LEFT JOIN project_repos r ON r.project=p.key ORDER BY p.name COLLATE NOCASE,p.key,r.path`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Project{}
	for rows.Next() {
		var p Project
		var path string
		if err := rows.Scan(&p.Key, &p.Name, &p.Path, &p.Color, &p.Archived, &p.Profile, &p.Route, &p.TaskPrefix, &p.SessionTerminal, &p.SessionSpace, &p.SessionAgent, &p.SessionFolder, &p.SessionID, &p.SessionNonce, &p.SessionPending, &p.SessionVerifying, &path); err != nil {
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

func (t *Tx) SetProjectSession(p Project) error {
	_, err := t.exec(`UPDATE projects SET session_terminal=?, session_space=?, session_agent=?,
 session_folder=?, session_id=?, session_nonce=?, session_pending=?, session_verifying=? WHERE key=?`, p.SessionTerminal, p.SessionSpace,
		p.SessionAgent, p.SessionFolder, p.SessionID, p.SessionNonce, p.SessionPending, p.SessionVerifying, p.Key)
	return err
}

func (t *Tx) SaveProject(p Project) error {
	_, err := t.exec(`INSERT INTO projects(key,name,path,color,archived,default_profile,default_route,task_prefix) VALUES(?,?,?,?,?,?,?,?)
 ON CONFLICT(key) DO UPDATE SET name=excluded.name,path=excluded.path, color=excluded.color, archived=excluded.archived,
 default_profile=excluded.default_profile, default_route=excluded.default_route, task_prefix=excluded.task_prefix`, p.Key, p.Name, p.Path, p.Color, p.Archived, p.Profile, p.Route, p.TaskPrefix)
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

func (t *Tx) ProjectCounts(key string) (active, done int, err error) {
	err = t.queryRow(`SELECT count(*) FILTER (WHERE status != 'done'), count(*) FILTER (WHERE status = 'done')
 FROM tasks WHERE project=?`, key).Scan(&active, &done)
	return
}

func (t *Tx) CloneID(path string) (int64, error) {
	if _, err := t.exec("INSERT INTO clone_ids(path) VALUES(?) ON CONFLICT(path) DO NOTHING", path); err != nil {
		return 0, err
	}
	var id int64
	err := t.queryRow("SELECT id FROM clone_ids WHERE path=?", path).Scan(&id)
	return id, err
}

func (t *Tx) ProjectRoute(key string) (string, error) {
	var route string
	err := t.queryRow("SELECT default_route FROM projects WHERE key=?", key).Scan(&route)
	return route, err
}
