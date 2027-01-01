package i18n

func init() {
	register("ru", map[string]string{
		"invalid queue priority %q: expected high, normal or low": "недопустимый приоритет очереди %q: укажите high, normal или low",
		"only project backlog tasks can be queued: %s":            "в очередь можно добавить только задачу из бэклога проекта: %s",
		"task %s is already queued":                               "задача %s уже в очереди",
		"task %s is not queued":                                   "задача %s не в очереди",
		"cannot move a task before itself":                        "нельзя переместить задачу перед собой",
		"queued tasks must have the same project and priority":    "у задач в очереди должны совпадать проект и приоритет",
	})
}
