package store

import "go.asvdev.tech/herdr-tq/internal/model"

func (t *Tx) TaskReaches(from, target int64) (bool, error) {
	var found bool
	err := t.queryRow(`WITH RECURSIVE ancestors(id) AS (
		SELECT ?
		UNION
		SELECT d.predecessor_id FROM task_dependencies d JOIN ancestors a ON d.task_id = a.id
	) SELECT EXISTS(SELECT 1 FROM ancestors WHERE id = ?)`, from, target).Scan(&found)
	return found, err
}

func (t *Tx) SetTaskDependency(task, predecessor int64, add bool) (bool, error) {
	q := `DELETE FROM task_dependencies WHERE task_id = ? AND predecessor_id = ?`
	if add {
		q = `INSERT INTO task_dependencies(task_id, predecessor_id) VALUES (?, ?) ON CONFLICT DO NOTHING`
	}
	result, err := t.exec(q, task, predecessor)
	if err != nil {
		return false, err
	}
	n, err := result.RowsAffected()
	return n > 0, err
}

func (t *Tx) TaskPredecessors(id int64) (all, blockedBy []string, err error) {
	rows, err := t.query(`SELECT coalesce(p.ticket, p.local_key), p.status
		FROM task_dependencies d JOIN tasks p ON p.id = d.predecessor_id
		WHERE d.task_id = ? ORDER BY 1`, id)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	all, blockedBy = []string{}, []string{}
	for rows.Next() {
		var key string
		var status model.TaskStatus
		if err := rows.Scan(&key, &status); err != nil {
			return nil, nil, err
		}
		all = append(all, key)
		if status != model.TaskDone {
			blockedBy = append(blockedBy, key)
		}
	}
	return all, blockedBy, rows.Err()
}
