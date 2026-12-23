package i18n

func init() {
	register("ru", map[string]string{
		"<project> [<path>]":                   "<проект> [<путь>]",
		"folder already belongs to project %q": "папка уже принадлежит проекту %q",
		"not a folder: %s":                     "это не папка: %s",
		"No project":                           "Без проекта",
		"Folder: %s":                           "Папка: %s",
		"Repositories: %d":                     "Репозитории: %d",
		"Active tasks: %d":                     "Активные задачи: %d",
		"Completed tasks: %d":                  "Завершённые задачи: %d",
		"multiple repositories named %q, use a full path":                  "несколько репозиториев с именем %q, укажите полный путь",
		"repository %q not found in project %s, use a full path or ./path": "репозиторий %q не найден в проекте %s, укажите полный путь или ./путь",
		"<project> <hex>":               "<проект> <hex>",
		"expected a color like #3478FF": "укажите цвет в формате #3478FF",
		"Projects":                      "Проекты",
		"<name>":                        "<название>",
		"<project>":                     "<проект>",
		"<project> <name>":              "<проект> <название>",
		"add|remove <project> <path>":   "add|remove <проект> <путь>",
		"<task> [<project>]":            "<задача> [<проект>]",
		"unknown project %q":            "неизвестный проект %q",
		"project %q is archived":        "проект %q в архиве",
		"enter a project name of 1 to 80 characters containing a letter or number": "введите название длиной до 80 символов с буквой или цифрой",
		"project %q already exists":               "проект %q уже существует",
		"repository already belongs to %q":        "репозиторий уже привязан к %q",
		"repository is not linked to %q":          "репозиторий не привязан к %q",
		"unknown project action %q":               "неизвестная операция с проектом %q",
		"not a Git working tree: %s":              "нет рабочего дерева Git по пути %s",
		"choose either --project or --no-project": "выберите --project или --no-project",
	})
}
