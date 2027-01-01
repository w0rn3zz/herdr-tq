package store

import "time"

type ProjectDecision struct {
	Project   string    `json:"project"`
	CreatedAt time.Time `json:"created_at"`
	Text      string    `json:"text"`
}

func (t *Tx) AddProjectDecision(key, text string) (ProjectDecision, error) {
	_, err := t.exec("INSERT INTO project_decisions(project,created_at,text) VALUES(?,?,?)", key, fmtTime(t.now), text)
	return ProjectDecision{Project: key, CreatedAt: t.now, Text: text}, err
}

func (t *Tx) ProjectDecisions(key string) ([]ProjectDecision, error) {
	rows, err := t.query("SELECT created_at,text FROM project_decisions WHERE project=? ORDER BY id", key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ProjectDecision{}
	for rows.Next() {
		var at, text string
		if err := rows.Scan(&at, &text); err != nil {
			return nil, err
		}
		out = append(out, ProjectDecision{Project: key, CreatedAt: parseTime(at), Text: text})
	}
	return out, rows.Err()
}
