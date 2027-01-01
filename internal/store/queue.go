package store

type QueueItem struct {
	TaskID               int64
	Key, Title, Priority string
}

func (t *Tx) ProjectQueue(project string) ([]QueueItem, error) {
	rows, err := t.query(`SELECT task_id, coalesce(ticket, local_key), title, priority
		FROM task_queue JOIN tasks ON tasks.id = task_id WHERE project = ?
		ORDER BY CASE priority WHEN 'high' THEN 1 WHEN 'normal' THEN 2 ELSE 3 END, position`, project)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []QueueItem{}
	for rows.Next() {
		var item QueueItem
		if err := rows.Scan(&item.TaskID, &item.Key, &item.Title, &item.Priority); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (t *Tx) QueuePriority(id int64) (string, error) {
	var priority string
	err := t.queryRow(`SELECT coalesce((SELECT priority FROM task_queue WHERE task_id = ?), '')`, id).Scan(&priority)
	return priority, err
}

func (t *Tx) AppendQueue(task Task, priority string) error {
	_, err := t.exec(`INSERT INTO task_queue(task_id, priority, position)
		SELECT ?, ?, coalesce(max(position), 0) + 1 FROM task_queue JOIN tasks ON tasks.id = task_id
		WHERE project = ? AND priority = ?
		ON CONFLICT(task_id) DO UPDATE SET priority = excluded.priority, position = excluded.position
		WHERE task_queue.priority <> excluded.priority`, task.ID, priority, task.Project, priority)
	return err
}

func (t *Tx) RemoveQueue(id int64) error {
	_, err := t.exec(`DELETE FROM task_queue WHERE task_id = ?`, id)
	return err
}

func (t *Tx) MoveQueueBefore(task Task, beforeID int64, priority string) error {
	var position int64
	if err := t.queryRow(`SELECT position FROM task_queue WHERE task_id = ?`, beforeID).Scan(&position); err != nil {
		return err
	}
	_, err := t.exec(`UPDATE task_queue SET position = CASE WHEN task_id = ? THEN ? ELSE position + 1 END
		WHERE priority = ? AND task_id IN (SELECT id FROM tasks WHERE project = ?)
		AND (position >= ? OR task_id = ?)`, task.ID, position, priority, task.Project, position, task.ID)
	return err
}
