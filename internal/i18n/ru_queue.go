package i18n

func init() {
	register("ru", map[string]string{
		"Project queue":                     "Очередь проекта",
		"project KEY":                       "project КЛЮЧ",
		"priority LEVEL":                    "priority УРОВЕНЬ",
		"<task> LEVEL":                      "<задача> УРОВЕНЬ",
		"before OTHER":                      "before ДРУГАЯ_ЗАДАЧА",
		"show positions in execution order": "показать позиции в порядке исполнения",
		"queue a backlog task without starting it (high, normal by default, low)": "добавить задачу из бэклога без запуска (high, normal по умолчанию, low)",
		"move to the end of the new priority group":                               "перенести в конец группы с новым приоритетом",
		"reorder within the same project and priority":                            "изменить порядок в рамках одного проекта и приоритета",
		"queue is empty":       "очередь пуста",
		"queue updated for %s": "очередь для задачи %s обновлена",
		"invalid queue priority %q: expected high, normal or low": "недопустимый приоритет очереди %q: укажите high, normal или low",
		"only project backlog tasks can be queued: %s":            "в очередь можно добавить только задачу из бэклога проекта: %s",
		"task %s is already queued":                               "задача %s уже в очереди",
		"task %s is not queued":                                   "задача %s не в очереди",
		"cannot move a task before itself":                        "нельзя переместить задачу перед собой",
		"queued tasks must have the same project and priority":    "у задач в очереди должны совпадать проект и приоритет",
	})
}
