package i18n

func init() {
	register("ru", map[string]string{
		"Labels":            "Метки",
		"color HEX":         "color HEX",
		"label NAME":        "label НАЗВАНИЕ",
		"<name> <new-name>": "<название> <новое-название>",
		"<name> <hex>":      "<название> <hex>",
		"<task> <name>":     "<задача> <название>",
		"delete the label from all tasks and the catalog": "снять метку со всех задач и удалить из справочника",
		"repeat --label to require all selected labels":   "повторите --label для поиска задач со всеми выбранными метками",
		"unknown label %q":           "неизвестная метка %q",
		"unknown label operation %q": "неизвестная операция с меткой %q",
		"label %q already exists":    "метка %q уже существует",
		"enter a non-empty label without control characters or surrounding spaces": "введите непустое название метки без управляющих символов и пробелов по краям",
	})
}
