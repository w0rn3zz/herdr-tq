package i18n

func init() {
	register("ru", map[string]string{
		"local key prefix: --prefix, then project, then task_prefix (default TASK)":                             "префикс локального ключа: --prefix, затем проект, затем task_prefix (по умолчанию TASK)",
		"invalid task prefix %q: start with an ASCII letter and use only ASCII letters, digits and underscores": "недопустимый префикс задачи %q: начните с латинской буквы и используйте только латинские буквы, цифры и подчёркивания",
		"choose either --prefix or --ticket":                                                                    "выберите либо --prefix, либо --ticket",
		"ticket %s conflicts with an existing local task key":                                                   "ключ тикета %s совпадает с локальным ключом существующей задачи",
		"prefix PREFIX":        "prefix ПРЕФИКС",
		"<project> [<prefix>]": "<проект> [<префикс>]",
		"set or clear the prefix for future local tasks": "задать или сбросить префикс новых локальных задач",
		"Task prefix: %s": "Префикс задач: %s",
	})
}
