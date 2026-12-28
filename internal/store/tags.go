package store

import (
	"database/sql"
	"errors"
)

type Tag struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

func (t *Tx) Tags() ([]Tag, error) {
	return t.tags("SELECT id,name,color FROM tags ORDER BY name")
}

func (t *Tx) TaskTags(taskID int64) ([]Tag, error) {
	return t.tags(`SELECT tags.id,name,color FROM task_tags JOIN tags ON tags.id=tag_id
 WHERE task_id=? ORDER BY name`, taskID)
}

func (t *Tx) tags(query string, args ...any) ([]Tag, error) {
	rows, err := t.query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Tag{}
	for rows.Next() {
		var tag Tag
		if err := rows.Scan(&tag.ID, &tag.Name, &tag.Color); err != nil {
			return nil, err
		}
		out = append(out, tag)
	}
	return out, rows.Err()
}

func (t *Tx) TagByName(name string) (Tag, error) {
	var tag Tag
	err := t.queryRow("SELECT id,name,color FROM tags WHERE name=?", name).Scan(&tag.ID, &tag.Name, &tag.Color)
	if errors.Is(err, sql.ErrNoRows) {
		return Tag{}, ErrNotFound
	}
	return tag, err
}

func (t *Tx) SaveTag(tag Tag) (Tag, error) {
	if tag.ID == 0 {
		err := t.queryRow("INSERT INTO tags(name,color) VALUES(?,?) RETURNING id", tag.Name, tag.Color).Scan(&tag.ID)
		return tag, err
	}
	_, err := t.exec("UPDATE tags SET name=?,color=? WHERE id=?", tag.Name, tag.Color, tag.ID)
	return tag, err
}

func (t *Tx) DeleteTag(id int64) error {
	_, err := t.exec("DELETE FROM tags WHERE id=?", id)
	return err
}

func (t *Tx) SetTaskTag(taskID, tagID int64, add bool) error {
	query := "DELETE FROM task_tags WHERE task_id=? AND tag_id=?"
	if add {
		query = "INSERT INTO task_tags(task_id,tag_id) VALUES(?,?) ON CONFLICT DO NOTHING"
	}
	_, err := t.exec(query, taskID, tagID)
	return err
}
