package i18n

func init() {
	register("ru", map[string]string{
		"task %s not found, no tasks changed":           "задача %s не найдена, ни одна задача не изменена",
		"archive all listed Done tasks together":        "архивировать все перечисленные задачи из Done одной операцией",
		"restore archived tasks to Done":                "вернуть задачи из архива в Done",
		"Archived: %s":                                  "В архиве: %s",
		"Restored to Done: %s":                          "Возвращены в Done: %s",
		"No archived tasks":                             "Нет задач в архиве",
		"choose either --all or --archived":             "выберите либо --all, либо --archived",
		"task %s is archived, run tq restore first":     "задача %s в архиве, сначала выполните tq restore",
		"at least one task key is required":             "укажите хотя бы один ключ задачи",
		"task %s is not in Done, no tasks changed":      "задача %s не в Done, ни одна задача не изменена",
		"task %s is already archived, no tasks changed": "задача %s уже в архиве, ни одна задача не изменена",
		"task %s is not archived, no tasks changed":     "задача %s не в архиве, ни одна задача не изменена",
		"Archived": "В архиве",
	})
}
