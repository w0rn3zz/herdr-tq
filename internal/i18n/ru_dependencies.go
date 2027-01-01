package i18n

func init() {
	register("ru", map[string]string{
		"<task> <predecessor>":                                        "<задача> <предшественник>",
		"task %s cannot depend on itself":                             "задача %s не может зависеть от самой себя",
		"making %s depend on %s would create a cycle":                 "зависимость %s от %s создаст цикл",
		"cannot start %s until these tasks are done: %s":              "нельзя начать %s, пока не закрыты задачи: %s",
		"require the predecessor to be done before starting the task": "разрешить старт задачи только после закрытия предшественника",
		"remove a task dependency":                                    "удалить зависимость между задачами",
		"predecessors: %s":                                            "предшественники: %s",
		"blocked by: %s":                                              "блокируют: %s",
	})
}
