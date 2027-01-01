import { ProjectFilter } from "./project-filter.js";
import { View, div } from "gpui-kit";
import { v_flex, h_flex, InputState, Input, TextareaState, Textarea, TextView } from "gpui-base";
import { checking, exec, pickFolder, home, props, theme, settings, notify, watchFolder, window, run, spaces, readTextFile, writeTextFile, closeOverlay } from "herdr";

// The board is only a view: data comes from `tq board`, actions are tq commands. Transition rules live in tq.

// Russian UI texts keyed by the English source string; {0}, {1}… are positional arguments of tr().
const RU = {
  "Board menu": "Меню доски",
  "Archive all": "Архивировать всё",
  "Archive tasks from Done ({0})?": "Архивировать задачи из Done ({0})?",
  "Project: {0}": "Проект: {0}",
  "Labels: {0}": "Метки: {0}",
  "State: {0}": "Состояние: {0}",
  "Search: {0}": "Поиск: {0}",
  "Task archive": "Архив задач",
  "Search archived tasks": "Поиск по архиву задач",
  "Restore to Done": "Вернуть в Done",
  "No archived tasks": "В архиве нет задач",
  "Could not verify the change after refreshing the board": "После обновления доски не удалось подтвердить изменение",
  "tq {0}: exit code {1}": "tq {0}: код {1}",
  "Labels": "Метки",
  "Labels for {0}": "Метки задачи {0}",
  "Filter by all selected labels": "Фильтр по всем выбранным меткам",
  "Find a label": "Найти метку",
  "Label name": "Название метки",
  "New label": "Новая метка",
  "+ New label": "+ Создать метку",
  "Edit label": "Изменить метку",
  "Delete “{0}” from all tasks?": "Удалить метку «{0}» из справочника и всех задач?",
  "Delete": "Удалить",
  "Reset": "Сбросить",
  "No project": "Без проекта",
  "Task prefix": "Префикс задач",
  "Optional prefix (up to 64 characters)": "Префикс (необязательно, до 64 символов)",
  "New project": "Новый проект",
  "+ New project": "+ Создать проект",
  "Edit project": "Настройки проекта",
  "Project name": "Название проекта",
  "Find a project": "Найти проект",
  "Repository path": "Путь к репозиторию",
  "Project folder": "Папка проекта",
  "Optional folder": "Путь к папке (необязательно)",
  "Browse": "Выбрать",
  "Linked repositories": "Привязанные вручную",
  "Repositories found: {0}": "Найдено репозиториев: {0}",
  "Could not read the folder": "Не удалось прочитать папку",
  "Archive": "В архив",
  "Archived projects": "Архив",
  "Restore": "Восстановить",
  "Choose a project": "Выберите проект",
  "All projects": "Все проекты",
  "Create": "Создать",
  "Could not open {0}": "Не удалось открыть {0}",
  "The subtask starts only after: {0}": "Подзадача начнётся только после: {0}",
  "You can wait or move it deliberately.": "Можно подождать или перенести осознанно.",
  "No PR is linked to the subtask — the review stage has nothing to wait for.": "К подзадаче не привязан PR — стадии ревью нечего ждать.",
  "Link a PR (tq link pr) or move it with a reason.": "Привяжите PR (tq link pr) или перенесите, указав причину.",
  "Nothing is set to check after release — the observation agent has nothing to do.": "Не задано, что проверить после релиза — агенту наблюдения нечего делать.",
  "Set a check in the subtask card, or move it if you will check yourself.": "Задайте проверку в карточке подзадачи или перенесите, если проверите сами.",
  "Files are left in the task folder: {0}": "В папке задачи остались файлы: {0}",
  "If they are no longer needed, give a reason and the folder will be removed along with them.": "Если они больше не нужны — укажите причину, и папка будет удалена вместе с ними.",
  "Remaining: {0}": "Осталось: {0}",
  "You can close it anyway — for example, if the rest was done outside the board.": "Закрыть всё равно можно — например, если остаток сделан вне доски.",
  "Close": "Закрыть",
  "Move": "Перенести",
  "Start": "Взять в работу",
  "To start, close these tasks first: {0}": "Чтобы начать, закройте задачи: {0}",
  "not closed": "не закрыта",
  "closed": "закрыта",
  "Run": "Запустить",
  "Stop": "Остановить",
  "Remove folder": "Убрать папку",
  "Cancel subtask": "Отменить подзадачу",
  "Save": "Сохранить",
  "Proceed": "Выполнить",
  "you": "вы",
  "agent": "агент",
  "Why": "Почему",
  "What to check: metrics, logs, observation window": "Что проверить: метрики, логи, окно наблюдения",
  "Title": "Заголовок",
  "Search": "Поиск",
  "Nothing found": "Ничего не найдено",
  "Answer to the agent": "Ответ агенту",
  "tq board: exit code {0}": "tq board: код {0}",
  "Left untouched: {0}": "Не тронуто: {0}",
  "could not export the task": "не удалось выгрузить задачу",
  "The file is open in the editor: {0}. Save it and apply; an error will point to the field, and the file will stay.": "Файл открыт в редакторе: {0}. Сохраните его и примените; ошибка покажет поле, файл останется.",
  "Cancel": "Отмена",
  "Apply": "Применить",
  "Start {0}": "Взять в работу {0}",
  "Close {0}": "Закрыть {0}",
  "Could not read the board: {0}": "Не удалось прочитать доску: {0}",
  "Loading…": "Загружаю…",
  "Tasks": "Задачи",
  "Subtasks": "Подзадачи",
  "Expand": "Развернуть",
  "DEMO DATA": "ДЕМО-ДАННЫЕ",
  "watcher has not run yet": "watcher не запускался",
  "tq {0} is out — click to update": "вышла tq {0} — нажми, чтобы обновить",
  "Updating tq…": "Обновляю tq…",
  "just now": "только что",
  "{0} min ago": "{0} мин назад",
  "{0} h ago": "{0} ч назад",
  "errors: {0}": "ошибок {0}",
  "ERRORS FROM THE LAST WATCHER PASS": "ОШИБКИ ПОСЛЕДНЕГО ПРОХОДА WATCHER",
  "not cleaned up after agent": "не убрано за агентом",
  "paused until {0}": "пауза до {0}",
  "and {0} more": "и ещё {0}",
  "TASK": "ЗАДАЧА",
  "No tasks with subtasks": "Нет задач с подзадачами",
  "← task": "← задача",
  "could not start the agent": "не удалось запустить агента",
  "agent question": "вопрос агента",
  "adapter notice": "уведомление адаптера",
  "agent is waiting": "агент ждёт",
  "agent stopped": "агент остановился",
  "stage failed": "стадия не удалась",
  "degradation after release": "деградация после релиза",
  "review round limit": "лимит кругов ревью",
  "result to accept": "результат на приёмку",
  "CI failed": "CI упал",
  "automated review": "автоматическое ревью",
  "ready to merge": "можно вливать",
  "release is late": "релиз задерживается",
  "no post-release check": "нет проверки после релиза",
  "check it yourself": "проверьте сами",
  "dependency broken": "нарушена зависимость",
  "tracker": "трекер",
  "no image": "нет образа",
  "PR conflict": "конфликт в PR",
  "changes requested": "просят правки",
  "release failed": "релиз упал",
  "no repository": "нет репозитория",
  "event went wrong": "событие сорвалось",
  "Event": "Событие",
  "Event {0} happened": "Событие {0} произошло",
  "{0}: event {1}": "{0}: событие {1}",
  "Waits for the event {0} from the signals adapter; by hand or from a script: tq signal {1} {0}": "Ждёт события {0} от адаптера сигналов; руками или из скрипта: tq signal {1} {0}",
  "Reply": "Ответить",
  "Reply in the tab": "Ответить во вкладке",
  "Resolved": "Разобрался",
  "Open agent tab": "Открыть вкладку агента",
  "Ticket: {0}": "Тикет: {0}",
  "Agent": "Агент",
  "{0}: gather context, discuss the solution, create subtasks": "{0}: собрать контекст, обсудить решение, завести подзадачи",
  "Task": "Задача",
  "Subtask": "Подзадача",
  "Task folder": "Папка задачи",
  "Open": "Открыть",
  "Remove folder {0}": "Убрать папку {0}",
  "Paused: {0}": "Пауза: {0}",
  "Waiting for me": "Ждёт меня",
  "Left before closing": "Что осталось до закрытия",
  "Nothing — ready to close": "Ничего — можно закрывать",
  "No subtasks or items": "Нет подзадач и пунктов",
  "Description": "Описание",
  "Checklist": "Чек-лист",
  "Unpause": "Снять паузу",
  "Pause 3 days": "Пауза 3 дня",
  "Reopen": "Переоткрыть",
  "Edit": "Изменить",
  "route {0}": "маршрут {0}",
  "What was decided": "Что решили",
  "Stages": "Стадии",
  "skipped": "пропущена",
  "Move to {0}?": "Перенести в {0}?",
  "Depends on": "Зависит от",
  "{0} until {1}": "{0} до {1}",
  "ready": "готово",
  "waiting": "ждём",
  "merged": "влит",
  "declined": "отклонён",
  "open": "открыт",
  "CI: {0} · comments: {1}": "CI: {0} · замечаний: {1}",
  "None yet — they appear when the watcher finds them or someone links them": "Пока нет — появятся, когда watcher их найдёт или их привяжут",
  "working · stage {0} · {1}": "работает · стадия {0} · {1}",
  "in background": "фоном",
  "in a tab": "во вкладке",
  "The agent session is open, but tq is not driving it now": "Сессия агента открыта, но tq её сейчас не ведёт",
  "Continue in the open session": "Продолжить в открытой сессии",
  "New session": "Новая сессия",
  "Agent {0}": "Агент {0}",
  "The stage agent has not been started yet": "Агент стадии ещё не запущен",
  "Start agent": "Запустить агента",
  "Next: {0}": "Дальше: {0}",
  "Code": "Код",
  "Open in {0}": "Открыть в {0}",
  "Orchestrator": "Оркестратор",
  "Open instructions": "Открыть инструкции",
  "Open in IDE": "Открыть в IDE",
  "custom text": "свой текст",
  "not set": "не задано",
  "WHAT TO CHECK AFTER RELEASE": "ЧТО ПРОВЕРИТЬ ПОСЛЕ РЕЛИЗА",
  "checked by you": "проверяете вы",
  "checked by agent": "проверяет агент",
  "Check {0}": "Проверка {0}",
  "Not set — the observation agent has nothing to check": "Не задано — агенту наблюдения нечего проверять",
  "Template:": "Шаблон:",
  "Start the agent for {0}?": "Запустить агента для {0}?",
  "Stage {0}: tq will create a worktree, assemble the brief and open the agent tab in Herdr app.": "Стадия {0}: tq создаст worktree, соберёт задание и откроет вкладку агента в Herdr app.",
  "Not now": "Не сейчас",
  "Action against a rule": "Действие против правила",
  "If you are doing this deliberately, write why — it goes into the task history.": "Если делаете осознанно — напишите почему, это попадёт в историю задачи.",
  "Stops the agent's work": "Остановит работу агента",
  "Agents are working in the worktree: {0}": "В worktree работают агенты: {0}",
  "Agent tabs are open: {0}": "Открыты вкладки агента: {0}",
  "worktree {0} will be removed, the branch stays; if anything in it is unsaved, it will not be removed": "worktree {0} будет удалён, ветка останется; если в нём что-то не сохранено — не удалится",
  "worktrees {0} will be removed, the branches stay; if anything in any of them is unsaved, none will be removed": "worktree {0} будут удалены, ветки останутся; если в каком-то что-то не сохранено — не удалится ни один",
  "Tab {0}": "Вкладка {0}",
  "Close agent": "Закрыть агента",
  "Delete worktree": "Удалить worktree",
  "Agent {0} closed": "Агент {0} закрыт",
  "Closes the task session together with its workspace": "Закроет сессию по задаче вместе с её пространством",
  "Cleans up after closed subtasks {0}: agents and worktrees, the branches stay; anything unsaved is left alone": "Приберёт за закрытыми подзадачами {0}: агенты и worktree, ветки останутся; где что-то не сохранено — не тронет",
  "Agents of {0} closed": "Агенты {0} закрыты",
};

// The language comes with the board from tq; until it loads, the board speaks English.
let lang = "en";
function tr(s, ...args) {
  const text = (lang === "ru" && RU[s]) || s;
  return text.replace(/\{(\d+)\}/g, (m, i) => (i < args.length ? String(args[i]) : m));
}

const TASK_COLUMNS = [
  { status: "backlog", title: "Backlog" },
  { status: "in_progress", title: "In progress" },
  { status: "done", title: "Done" },
];
const HANDLER = { human: "you", agent: "agent", watch: "watcher", terminal: "" };
const SWATCHES = ["#60A5FA", "#34D399", "#FBBF24", "#F87171", "#A78BFA", "#F472B6"];
const PANEL_W = 360;
const LANE_W = 200;
const COLLAPSED_W = 28;
const GAP = 8;
const GHOST_H = 56; // drag ghost: key and title on one line each
const TQ_TIMEOUT = 15000; // ms per tq command
// Starting an agent (worktree, git fetch, Herdr app tab) can take longer than a regular command.
const SLOW_COMMANDS = new Set(["run", "session", "selfupdate"]);
const SLOW_TIMEOUT = 120000;
const PAUSE_DEFAULT = "3d";
const SPINNER = ["⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"];

// Stage titles come from the tq config (route stage `title`).
let stageTitles = {};
const stageName = (s) => stageTitles[s] ?? s;

// Panel text goes through TextView (selectable, copyable), so markup is escaped — except links,
// which would otherwise show with backslashes.
const md = (text) => String(text ?? "").split(/(https?:\/\/[^\s)>\]]+)/).map((part, i) =>
  i % 2 ? part : part.replace(/[\\`*_{}\[\]()#+\-.!|<>~]/g, "\\$&")).join("");

const tildePath = (p) => (p.startsWith(home()) ? "~" + p.slice(home().length) : p);
const capital = (s) => s.charAt(0).toUpperCase() + s.slice(1);

function closeBoard() {
  try { closeOverlay(props()?.overlay ?? "tq-board"); } catch { /* board is open as a tab, not an overlay */ }
}

// An overlay board must close, otherwise it hides the agent tab we switch to.
function goToTab(terminal) {
  run("pane.focus", { terminal });
  closeBoard();
}

function openUrl(url) {
  const opener = window()?.platform === "macos" ? "open" : "xdg-open";
  exec(opener, [url]).catch(() => notify({ title: "tq", body: tr("Could not open {0}", url), level: "error" }));
}

// "closable" is green and "stale" yellow, taken from the theme's terminal palette. Requests to me are
// colored by tone (tq's tone field): broken red, answer yellow, ok cyan — green is already "closable".
function palette(t) {
  const stale = t.ansi3 ?? t.unknown;
  return { ...t, closable: t.ansi2 ?? t.done, stale, broken: t.blocked, answer: stale, ok: t.ansi6 ?? t.accent };
}

const toneColor = (t, tone) => t[tone] ?? t.answer;
// An answer to these goes to the agent: its question, or what to do after the review round limit.
const answerable = (r) => r.kind === "question" || r.kind === "rounds";
// Request kinds as the person reads them; a kind from a newer tq shows as is.
const kindTitles = {
  question: () => tr("agent question"),
  agent_blocked: () => tr("agent is waiting"),
  stalled: () => tr("agent stopped"),
  failure: () => tr("stage failed"),
  degradation: () => tr("degradation after release"),
  rounds: () => tr("review round limit"),
  result: () => tr("result to accept"),
  ci_failed: () => tr("CI failed"),
  auto_review: () => tr("automated review"),
  merge_ready: () => tr("ready to merge"),
  release_late: () => tr("release is late"),
  check_missing: () => tr("no post-release check"),
  check_me: () => tr("check it yourself"),
  dep_violated: () => tr("dependency broken"),
  ticket: () => tr("tracker"),
  no_image: () => tr("no image"),
  conflict: () => tr("PR conflict"),
  changes_requested: () => tr("changes requested"),
  release_failed: () => tr("release failed"),
  no_repo: () => tr("no repository"),
  signal_failed: () => tr("event went wrong"),
};
const kindTitle = (kind) => (kind.startsWith("notice_") ? tr("adapter notice") : kindTitles[kind]?.() ?? kind);
// Signal names and paths have no spaces: let them wrap at _ . / - instead of in the middle of a word.
const breakable = (text) => text.replace(/([_./-])/g, "$1\u200b");
const found = (q, ...texts) => texts.some((x) => x && x.toLowerCase().includes(q));
// What a subtask card shows; the search also looks into the note, which it does not.
const cardText = (task, s) => [`${task.key}/${s.suffix}`, s.title, s.state?.text];

function startBlocked(task) {
  return task?.status === "backlog" && task.blocked_by?.length > 0;
}

function startBlockReason(task) {
  return startBlocked(task) ? tr("To start, close these tasks first: {0}", task.blocked_by.join(", ")) : "";
}

function tint(color, alpha) {
  if (typeof color !== "string" || !/^#[0-9a-f]{6}$/i.test(color)) return color;
  return color + Math.round(alpha * 255).toString(16).padStart(2, "0");
}

// Explanations of rule violations, by tq's codes.
function explain(v) {
  switch (v.code) {
    case "dep": return { what: tr("The subtask starts only after: {0}", (v.items ?? []).join(", ")), hint: tr("You can wait or move it deliberately.") };
    case "pr": return { what: tr("No PR is linked to the subtask — the review stage has nothing to wait for."), hint: tr("Link a PR (tq link pr) or move it with a reason.") };
    case "check": return { what: tr("Nothing is set to check after release — the observation agent has nothing to do."), hint: tr("Set a check in the subtask card, or move it if you will check yourself.") };
    case "dir_not_empty": return { what: tr("Files are left in the task folder: {0}", (v.items ?? []).join(", ")), hint: tr("If they are no longer needed, give a reason and the folder will be removed along with them.") };
    case "not_closable": return { what: tr("Remaining: {0}", (v.items ?? []).join("; ")), hint: tr("You can close it anyway — for example, if the rest was done outside the board.") };
  }
  return { what: v.message, hint: "" };
}

// The confirm button in the reason dialog names the action itself, not "do it anyway".
function okLabel(args) {
  const verbs = { close: "Close", move: "Move", start: "Start", run: "Run", stop: "Stop" };
  if (args[0] === "dir") return tr("Remove folder");
  if (args[0] === "sub") return tr({ cancel: "Cancel subtask", stop: "Stop", update: "Save" }[args[1]] ?? "Proceed");
  return tr(verbs[args[0]] ?? "Proceed");
}

// ⌘1 and ⌘2 switch tasks and subtasks while the board has the keyboard: bound to the board's own key context,
// they win over Herdr app's global ⌘-digit tab switching there and leave it alone everywhere else.
const VIEW_HINTS = { tasks: "⌘1", lanes: "⌘2" };

export default class Board extends View {
  init(_props, cx) {
    cx.bind_keys([
      { keystroke: "cmd-1", action: "tq_board::show_tasks", context: "TqBoard" },
      { keystroke: "cmd-2", action: "tq_board::show_subtasks", context: "TqBoard" },
      { keystroke: "cmd-f", action: "tq_board::search", context: "TqBoard" },
      { keystroke: "escape", action: "tq_board::escape", context: "TqBoard" },
    ]);
    const p = props() ?? {};
    this.demo = p.demo === true;
    this.dataDir = `${home()}/.local/share/${this.demo ? "tq-demo" : "tq"}`;
    this.bin = null; // see binPath
    this.manageProject = p.manageProject;
    this.view = p.view ?? "tasks";
    this.fullCols = false;
    this.rowH = new Map();
    this.uiFile = `${home()}/.config/tq/board-ui.json`;
    this.uiText = null;
    this.filter = null;
    this.project = "";
    this.tagFilter = new Set();
    this.query = ""; // lowercased search text
    this.searching = false; // the search field has the keyboard
    this.sel = p.selected ? { key: p.selected, suffix: p.suffix } : null;
    this.board = null;
    this.error = null;
    this.press = this.drag = this.target = this.modal = this.pendingStage = null;
    this.busy = new Set(); // buttons whose tq command is still running
    this.handle = cx.focus_handle();
    this.size = null;
    this.editing = null;
    this.picking = null;
    this.renaming = null;
    this.drafts = new Map();
    this.makeInputs();
    if (checking()) return;
    if (!this.demo) {
      const requested = this.sel;
      let restoring = true;
      this.projectFilter = new ProjectFilter(cx, (key, cx) => {
        const initial = restoring;
        restoring = false;
        if (this.project === key) return;
        this.linkedSelection = initial ? requested : null;
        this.project = key;
        this.clearHiddenSelection(cx);
        cx.notify();
      });
    }
    this.loadUi(cx, p.view);
    this.reload(cx);
    this.watch(cx);
    cx.timer.every(60000, (cx) => this.reload(cx));
  }

  // gpui takes a placeholder only at creation, so inputs are rebuilt when the language changes. The old ones are
  // not released: Herdr app draws one more frame with them, and a released state fails that render.
  makeInputs() {
    this.findArchived = InputState.new({ placeholder: tr("Search archived tasks"), value: this.findArchived?.value() ?? "" });
    this.findArchived.on("change", (_e, cx) => cx.notify());
    this.findTag = InputState.new({ placeholder: tr("Find a label"), value: this.findTag?.value() ?? "" });
    this.findTag.on("change", (_e, cx) => cx.notify());
    this.tagName = InputState.new({ placeholder: tr("Label name"), value: this.tagName?.value() ?? "" });
    this.tagName.on("submit", (_e, cx) => this.saveTag(cx));
    this.findProject = InputState.new({ placeholder: tr("Find a project") });
    this.findProject.on("change", (_e, cx) => cx.notify());
    this.projectPrefix = InputState.new({ placeholder: tr("Optional prefix (up to 64 characters)") });
    this.projectPrefix.on("submit", (_e, cx) => this.saveProject(cx));
    this.projectTitle = InputState.new({ placeholder: tr("Project name") });
    this.projectTitle.on("submit", (_e, cx) => this.saveProject(cx));
    this.projectFolder = InputState.new({ placeholder: tr("Optional folder") });
    this.projectFolder.on("submit", (_e, cx) => this.saveProject(cx));
    this.projectFolder.on("change", (_e, cx) => cx.notify());
    this.repoPath = InputState.new({ placeholder: tr("Repository path") });
    this.repoPath.on("submit", (_e, cx) => this.linkRepo(cx));
    this.reason = InputState.new({ placeholder: tr("Why") });
    this.reason.on("submit", (_e, cx) => this.confirmModal(cx));
    this.obsEdit = TextareaState.new({ rows: 3, placeholder: tr("What to check: metrics, logs, observation window") });
    this.titleEdit = InputState.new({ placeholder: tr("Title") });
    this.titleEdit.on("submit", (_e, cx) => this.saveTitle(cx));
    this.search = InputState.new({ placeholder: `${tr("Search")}  ⌘F`, value: this.search?.value() ?? "" });
    this.search.on("change", (_e, cx) => { this.query = this.search.value().trim().toLowerCase(); cx.notify(); });
    this.search.on("submit", () => this.handle.focus());
    this.search.on("focus", () => { this.searching = true; });
    this.search.on("blur", () => { this.searching = false; });
    this.answers = null;
  }

  // Board view kept between openings: which tab, and whether empty columns are expanded.
  loadUi(cx, forcedView) {
    cx.spawn(async (cx) => {
      try {
        this.uiText = await readTextFile(this.uiFile);
        const ui = JSON.parse(this.uiText ?? "{}");
        if (!forcedView && (ui.view === "tasks" || ui.view === "lanes")) this.view = ui.view;
        this.fullCols = ui.fullCols === true;
        cx.notify();
      } catch { /* no file or a broken one: default view */ }
    });
  }

  saveUi(cx) {
    const ui = { view: this.view, fullCols: this.fullCols };
    cx.spawn(async () => {
      let previous = this.uiText;
      for (let attempt = 0; attempt < 2; attempt++) {
        // The demo and boards still loading the filter must leave migration possible.
        let project;
        if (!this.projectFilter?.ready) {
          try { project = JSON.parse(previous)?.project; } catch { /* Ignore broken settings. */ }
        }
        const text = JSON.stringify({ ...ui, project }) + "\n";
        try {
          await writeTextFile(this.uiFile, text, previous);
          this.uiText = text;
          return;
        } catch {
          previous = await readTextFile(this.uiFile).catch(() => null);
        }
      }
    });
  }

  async close() {
    this.projectFilter?.close();
    this.watching?.cancel();
  }

  // tq setup writes its own path to ~/.config/tq/bin: go install, brew and hand builds put tq in different places.
  async binPath() {
    if (!this.bin) {
      const saved = await readTextFile(`${home()}/.config/tq/bin`).catch(() => null);
      this.bin = saved?.trim() || `${home()}/.local/bin/tq`;
    }
    return this.bin;
  }

  async tq(args) {
    await this.binPath();
    const argv = this.demo ? ["env", `TQ_HOME=${this.dataDir}`, `TQ_CONFIG=${this.dataDir}/config.toml`, this.bin, ...args] : [this.bin, ...args];
    const slow = SLOW_COMMANDS.has(args[0]) || (args[0] === "project" && args[1] === "session");
    const r = await exec(argv[0], argv.slice(1), { timeout: slow ? SLOW_TIMEOUT : TQ_TIMEOUT });
    let body = null;
    try { body = JSON.parse(r.stdout); } catch { /* text output or empty */ }
    return { code: r.code, body, stdout: r.stdout, stderr: r.stderr };
  }

  reload(cx) {
    cx.spawn((cx) => this.refresh(cx));
  }

  async readBoard(flag) {
    const r = await this.tq(["board", flag]);
    if (r.code !== 0 || !r.body) throw new Error(r.body?.error?.message || r.stderr || tr("tq board: exit code {0}", r.code));
    return r.body;
  }

  async refresh(cx) {
    const generation = this.boardGeneration;
    try {
      const board = await this.readBoard("--all");
      if (generation !== this.boardGeneration) return;
      const previous = this.linkedSelection && this.task(this.linkedSelection.key);
      this.board = board;
      if (previous && previous.project !== this.task(previous.key)?.project) this.linkedSelection = null;
      this.clearHiddenSelection(cx);
      for (const id of this.tagFilter) {
        if (!this.board.tags?.some((tag) => tag.id === id)) this.tagFilter.delete(id);
      }
      const picker = this.picker;
      if (picker?.mode === "tags" && !picker.sent && picker.edit?.id &&
          !this.board.tags?.some((tag) => tag.id === picker.edit.id && tag.name === picker.edit.name)) {
        this.editTag(cx, null);
      }
      this.loadDescription(cx);
      const was = lang;
      lang = this.board.language === "ru" ? "ru" : "en";
      if (lang !== was) this.makeInputs();
      if (this.manageProject) {
        const project = this.projects().find(p => p.key === this.manageProject && !p.archived);
        this.manageProject = null;
        if (project) {
          this.openPicker(cx, "filter");
          this.editProject(cx, project);
        }
      }
      this.syncAnswers();
      if (board.data_dir && board.data_dir !== this.dataDir) {
        this.dataDir = board.data_dir; // TQ_HOME may have moved the data; follow what tq reports
        this.watching?.cancel();
        this.watch(cx);
      }
      stageTitles = {};
      for (const route of Object.values(board.routes ?? {})) for (const st of route) if (st.title) stageTitles[st.name] ??= st.title;
      this.error = null;
    } catch (e) {
      if (generation !== this.boardGeneration) return;
      this.error = String(e.message ?? e);
    }
    cx.notify();
  }

  // An awaitable cx.spawn so a button spins until the work ends; spawn still reports the error, but the
  // promise always resolves so the button never stays locked.
  later(cx, body) {
    return new Promise((done) => cx.spawn(async (cx) => { try { await body(cx); } finally { done(); } }));
  }

  watch(cx) {
    const gen = (this.watchGen = (this.watchGen ?? 0) + 1); // a new watch loop retires the previous one
    cx.spawn(async (cx) => {
      for (;;) {
        if (gen !== this.watchGen) return;
        try {
          this.watching = watchFolder(this.dataDir);
          const paths = await this.watching;
          if (!paths.length) return;
          if (this.projectFilter && paths.every(path => path === this.projectFilter.file)) continue;
        } catch {
          await cx.sleep(5000);
        }
        this.reload(cx);
      }
    });
  }

  // On "reason required" act opens the dialog and retries with --reason. `answered` runs after
  // tq replies, not before, so the originating prompt stays until the command is through.
  act(cx, args, title, answered) {
    return this.later(cx, async (cx) => {
      const r = await this.tq([...args, "--json"]);
      answered?.(r, cx);
      if (r.code === 3 && r.body?.error) {
        this.modal = { title, args, violations: r.body.error.violations ?? [] };
        this.reason.focus?.();
        cx.notify();
        return;
      }
      if (r.code !== 0) notify({ title: "tq", body: r.body?.error?.message || r.stderr, level: "error" });
      if (r.code === 0 && r.body?.kept?.length) notify({ title: "tq", body: tr("Left untouched: {0}", r.body.kept.join("; ")), level: "error" });
      // Moved into an agent stage: ask whether to start the agent now.
      if (r.code === 0 && args[0] === "move" && (r.body?.effects ?? []).includes("start_agent")) {
        this.startAsk = { ref: args[1], stage: r.body.to };
      }
      await this.refresh(cx);
    });
  }

  confirmModal(cx) {
    const m = this.modal;
    const reason = this.reason.value().trim();
    if (!reason || !m || m.sent) return;
    m.sent = true; // Enter in the reason field while running must not send the command twice
    return this.act(cx, [...m.args, "--reason", reason], m.title, () => { if (this.modal === m) this.closeModal(); });
  }

  closeModal() {
    this.modal = null;
    this.reason.blur?.();
    this.handle.focus();
  }

  showView(cx, view) {
    if (this.modal) return;
    this.view = view;
    this.saveUi(cx);
    cx.notify();
  }

  onKey(e, cx) {
    if (!this.demo && this.board && !this.modal && !this.startAsk && !this.picker && this.handle.is_focused()) {
      if (e.keystroke === "p" || e.keystroke === "/") return this.openPicker(cx, "filter");
    }
    if (e.key === "escape") this.escape(cx);
  }

  clearSearch() {
    this.search.set_value("");
    this.query = "";
    this.handle.focus();
  }

  // Esc closes in order: warning dialog, move confirmation, search being typed, panel, the search, then the board.
  // Bound in the board's key context, like ⌘1, so that it wins over the overlay dialog closing on Esc.
  escape(cx) {
    if (this.picker?.mode === "tags" && this.picker.edit) this.backFromTag(cx);
    else if (this.picker) this.closePicker(cx);
    else if (this.startAsk) this.startAsk = null;
    else if (this.modal) this.closeModal();
    else if (this.searching) this.clearSearch();
    else if (this.editing) { this.editing = null; this.handle.focus(); }
    else if (this.renaming) { this.renaming = null; this.handle.focus(); }
    else if (this.picking) this.picking = null;
    else if (this.pendingStage) this.pendingStage = null;
    else if (this.sel) this.sel = null;
    else if (this.query) this.clearSearch();
    else closeBoard();
    cx.stop_propagation();
    cx.notify();
  }

  task(key) {
    return this.board?.tasks.find((x) => x.key === key) ?? null;
  }

  loadDescription(cx) {
    const task = this.sel && !this.sel.suffix && this.task(this.sel.key);
    const path = task?.dir && !task.ticket ? task.dir + "/DESCRIPTION.md" : null;
    const request = this.descriptionRequest = {};
    if (path !== this.descriptionPath) this.description = "";
    this.descriptionPath = path;
    if (!path) return;
    cx.spawn(async (cx) => {
      const text = await readTextFile(path).catch(() => null);
      if (request !== this.descriptionRequest) return;
      const lines = (text ?? "").trim().split(/\r?\n/);
      if (lines[0] === "# " + task.title) lines.shift();
      this.description = lines.join("\n").trim();
      cx.notify();
    });
  }

  clearHiddenSelection(cx) {
    if (!this.sel || !this.board) return;
    const project = this.currentProject();
    // A direct link opens its panel without changing the shared filter on startup.
    if (!project || (this.task(this.sel.key)?.project || "*") === project) this.linkedSelection = null;
    else if (this.sel !== this.linkedSelection) this.hidePanel(cx);
  }

  beginEdit(kind, ref, field, original) {
    const key = `${kind}:${ref}`;
    field.set_value(this.drafts.get(key)?.text ?? original);
    this.drafts.delete(key);
    return { key, ref, original };
  }

  hidePanel(cx) {
    for (const [edit, field] of [[this.renaming, this.titleEdit], [this.editing, this.obsEdit]]) {
      if (!edit) continue;
      const text = field.value();
      if (text !== edit.original) this.drafts.set(edit.key, { edit, text });
    }
    this.select(cx, null, false);
  }

  finishEdit(kind, edit, submitted, result, field) {
    if (result.code !== 0) {
      edit.sent = false;
      return;
    }
    // A response can arrive after the panel was hidden or another editor opened.
    const draft = this.drafts.get(edit.key);
    if (draft?.edit === edit && draft.text === submitted) this.drafts.delete(edit.key);
    if (this[kind] !== edit) return;
    if (field.value() !== submitted) {
      edit.sent = false;
      return;
    }
    this[kind] = null;
    this.handle.focus();
  }

  select(cx, sel, redraw = true) {
    this.linkedSelection = null;
    this.sel = sel;
    this.loadDescription(cx);
    this.pendingStage = null;
    this.editing = null;
    this.picking = null;
    this.renaming = null;
    if (redraw) cx.notify();
  }

  // Whole task as TOML (tq edit): tq opens the file in the configured IDE, "Apply" hands it back to tq.
  async exportDoc(key) {
    const r = await this.tq(["edit", key, "--export", "--json"]);
    if (r.code !== 0 || !r.body?.path) {
      notify({ title: "tq", body: r.body?.error?.message || r.stderr || tr("could not export the task"), level: "error" });
      return;
    }
    this.bulk = { key, path: r.body.path };
    if (!r.body.editor) openUrl(r.body.path); // no IDE configured: whatever the system opens .toml with
  }

  bulkRow(t, key) {
    const { path } = this.bulk;
    return v_flex().gap(6).p(8).rounded(6).bg(t.background).border_1().border_color(t.accent)
      .child(div().text_size(12).text_color(t.muted).whitespace_normal()
        .child(tr("The file is open in the editor: {0}. Save it and apply; an error will point to the field, and the file will stay.", tildePath(path))))
      .child(h_flex().gap(8).justify_end()
        .child(this.button(t, "bulk-cancel", tr("Cancel"), "", (cx) => { this.bulk = null; cx.notify(); }))
        .child(this.button(t, "bulk-apply", tr("Apply"), "primary", (cx) =>
          this.act(cx, ["edit", key, "--file", path], "", (r) => { if (r.code === 0) this.bulk = null; }))));
  }

  saveTitle(cx) {
    const r = this.renaming;
    const submitted = this.titleEdit.value();
    const title = submitted.trim();
    if (!r || !title || r.sent) return;
    r.sent = true; // Enter while running must not send the command twice
    return this.act(cx, [...r.args, title], "", result =>
      this.finishEdit("renaming", r, submitted, result, this.titleEdit));
  }

  // Pencil next to the title: fix a typo in a task or subtask without leaving the board.
  titleRow(t, ref, title, args) {
    if (this.renaming?.ref !== ref) {
      return h_flex().gap(6).items_start()
        .child(div().flex_1().min_w(0).child(this.text(`title-${ref}`, title, 16, t.foreground).font_semibold()))
        .child(div().id(`rename-${ref}`).px(6).h(22).flex().items_center().rounded(4).cursor_pointer().text_size(12).text_color(t.muted)
          .hover((s) => s.bg(t.hover).text_color(t.foreground))
          .on_click((_e, cx) => {
            cx.stop_propagation();
            this.renaming = { ...this.beginEdit("title", ref, this.titleEdit, title), args };
            this.titleEdit.focus();
            cx.notify();
          })
          .child("✎"));
    }
    return v_flex().gap(6)
      .child(div().id("title-field").on_mouse_down("left", (_e, cx) => { cx.stop_propagation(); this.titleEdit.focus(); })
        .child(this.input(t, this.titleEdit)))
      .child(h_flex().gap(8).justify_end()
        .child(this.button(t, "title-cancel", tr("Cancel"), "", (cx) => { this.renaming = null; this.handle.focus(); cx.notify(); }))
        .child(this.button(t, "title-save", tr("Save"), "primary", (cx) => this.saveTitle(cx))));
  }

  async openInIde(args) {
    const r = await this.tq(["open", ...args, "--json"]);
    if (r.code !== 0) notify({ title: "tq", body: r.body?.error?.message || r.stderr, level: "error" });
  }

  // Order does not depend on recency, otherwise a lane jumps away from the cursor after a move.
  tasks() {
    const all = this.projectTasks();
    const pos = new Map(all.map((x, i) => [x.key, i])); // tq's own order
    const group = (x) => (x.labels.needs_me ? 0 : x.labels.closable ? 1 : x.labels.stale ? 2 : 3);
    const filtered = this.filter ? all.filter((t) => t.labels[this.filter]) : [...all];
    return this.view === "tasks" ? filtered.sort((a, b) => group(a) - group(b) || pos.get(a.key) - pos.get(b.key)) : filtered;
  }

  // ---- drag and drop ---------------------------------------------------------------------------

  zoom() {
    return Number(settings()?.zoom) || 1;
  }

  onPress(e, item) {
    const z = this.zoom();
    this.press = {
      ...item, x: e.position.x, y: e.position.y,
      w: (e.bounds?.width ?? 220 * z) / z,
    };
  }

  onMove(e, cx) {
    if (!this.press) return;
    if (e.pressed_button !== "left") {
      this.press = this.drag = this.target = null;
      cx.notify();
      return;
    }
    if (!this.drag && Math.hypot(e.position.x - this.press.x, e.position.y - this.press.y) > 5) this.drag = this.press;
    if (this.drag) {
      const z = this.zoom();
      this.pos = { x: (e.position.x - e.bounds.x) / z, y: (e.position.y - e.bounds.y) / z };
      cx.notify();
    }
  }

  onRelease(cx) {
    const { drag, target } = this;
    this.press = this.drag = this.target = null;
    if (!drag) return;
    this.dropped = true;
    cx.notify();
    if (!target || !this.canDrop(drag, target)) return;
    if (drag.kind === "task") {
      if (target.status === "in_progress") this.act(cx, ["start", drag.key], tr("Start {0}", drag.key));
      if (target.status === "done") this.act(cx, ["close", drag.key], tr("Close {0}", drag.key));
    } else {
      this.act(cx, ["move", `${drag.key}/${drag.suffix}`, target.stage], `${drag.key}/${drag.suffix} → ${stageName(target.stage)}`);
    }
  }

  canDrop(drag, zone) {
    if (drag.kind !== zone.kind) return false;
    if (drag.kind === "task") {
      if (zone.status === "done") return drag.status !== "done";
      return zone.status === "in_progress" && drag.status === "backlog" && !startBlocked(this.task(drag.key));
    }
    if (zone.key !== drag.key || zone.stage === drag.stage) return false;
    const route = this.board.routes[drag.route] ?? [];
    if (drag.stage === route[0]?.name && startBlocked(this.task(drag.key))) return false;
    return route.some((s) => s.name === zone.stage);
  }

  dropZone(el, zone, t) {
    const id = JSON.stringify(zone);
    el = el.on_hover((hovered, cx) => {
      if (hovered) this.target = zone;
      else if (JSON.stringify(this.target) === id) this.target = null;
      if (this.drag) cx.notify();
    });
    if (!this.drag) return el;
    if (!this.canDrop(this.drag, zone)) return el.opacity(0.4);
    const over = this.target && JSON.stringify(this.target) === id;
    return el.bg(tint(t.accent, over ? 0.18 : 0.06)).border_color(over ? t.accent : tint(t.accent, 0.5)).border_dashed();
  }

  // A card click must not also count as a click on the empty area below, which closes the panel.
  clickCard(cx, sel) {
    cx.stop_propagation();
    if (this.dropped) { this.dropped = false; return; }
    const same = this.sel && this.sel.key === sel.key && this.sel.suffix === sel.suffix;
    this.select(cx, same ? null : sel);
  }

  // ---- search ----------------------------------------------------------------------------------

  // On Tasks: null if the search misses the task, else its subtasks found by key or title, listed on the card.
  taskHits(task) {
    const q = this.query;
    if (!q) return [];
    const subs = task.subtasks.filter((s) => found(q, s.suffix, s.title));
    return subs.length || found(q, task.key, task.title, task.ticket) ? subs : null;
  }

  // On Subtasks: the cards the search keeps; a found task title keeps them all.
  laneSubs(task) {
    const q = this.query;
    if (!q || found(q, task.title)) return task.subtasks;
    return task.subtasks.filter((s) => found(q, ...cardText(task, s), s.note));
  }

  // When only the hidden note matched, a piece of it around the match shows why the card is here.
  noteHit(task, s) {
    const q = this.query;
    if (!q || !found(q, s.note) || found(q, ...cardText(task, s))) return "";
    const i = s.note.toLowerCase().indexOf(q);
    const from = Math.max(0, i - 40), to = Math.min(s.note.length, i + q.length + 40);
    return `${from ? "…" : ""}${s.note.slice(from, to).replace(/\s+/g, " ").trim()}${to < s.note.length ? "…" : ""}`;
  }

  // Found fragments get a background. gpui has no styled text runs, so the words become separate children:
  // the text still wraps between them. fmt is applied to each piece, as it would be to the whole text.
  mark(t, text, fmt = (x) => x) {
    const q = this.query;
    const low = (text ?? "").toLowerCase();
    if (!q || !low.includes(q) || low.length !== text.length) return text ? fmt(text) : text;
    const hits = [];
    for (let i = low.indexOf(q); i >= 0; i = low.indexOf(q, i + q.length)) hits.push(i);
    const bg = tint(t.accent, 0.45);
    const word = (a, b) => {
      const pieces = [];
      for (const h of hits) {
        const from = Math.max(a, h), to = Math.min(b, h + q.length);
        if (from >= to) continue;
        if (from > a) pieces.push(div().child(fmt(text.slice(a, from))));
        pieces.push(div().rounded(2).bg(bg).child(fmt(text.slice(from, to))));
        a = to;
      }
      if (a < b) pieces.push(div().child(fmt(text.slice(a, b))));
      return h_flex().children(pieces);
    };
    return h_flex().flex_wrap().gap_x(4).children([...text.matchAll(/\S+/g)].map((m) => word(m.index, m.index + m[0].length)));
  }

  // ---- rendering -------------------------------------------------------------------------------

  render(cx) {
    // The board opens without the keyboard (⌥1/⌥2, Esc need it): take it once the root tracks the handle.
    if (!this.focusTaken && !checking()) {
      this.focusTaken = true;
      cx.timer.after(0, () => { if (!this.modal) this.handle.focus(); });
    }
    const t = palette(theme());
    const root = v_flex().id("tq-root").size_full().relative().bg(t.canvas).text_color(t.foreground).text_size(13)
      .track_focus(this.handle)
      .key_context("TqBoard")
      .on_action("tq_board::show_tasks", (_e, cx) => this.showView(cx, "tasks"))
      .on_action("tq_board::show_subtasks", (_e, cx) => this.showView(cx, "lanes"))
      .on_action("tq_board::search", () => { if (!this.modal && !this.picker && !this.startAsk) this.search.focus(); })
      .on_action("tq_board::escape", (_e, cx) => this.escape(cx))
      .on_key_down((e, cx) => this.onKey(e, cx))
      .on_mouse_down("left", () => { if (!this.modal) this.handle.focus(); })
      .on_size_change((size, cx) => { this.size = { width: size.width / this.zoom(), height: size.height / this.zoom() }; cx.notify(); })
      .on_window_mouse_move((e, cx) => this.onMove(e, cx))
      .on_window_mouse_up("left", (_e, cx) => this.onRelease(cx));

    root.child(this.header(t));
    if (this.watchOpen && this.board?.watch?.errors?.length) root.child(this.watchErrors(t));
    if (this.error) root.child(div().p(16).text_color(t.blocked).child(tr("Could not read the board: {0}", this.error)));
    if (this.board) {
      const panel = this.drag ? null : this.panel(t);
      const body = h_flex().flex_1().min_h(0).w_full();
      body.child(v_flex().id("board-area").flex_1().min_w(0).h_full()
        .on_click((_e, cx) => { if (this.sel) this.select(cx, null); })
        .child(this.view === "tasks" ? this.taskBoard(t) : this.laneBoard(t, Boolean(panel))));
      if (panel) body.child(panel);
      root.child(body);
    } else if (!this.error) {
      root.child(div().p(16).text_color(t.muted).child(tr("Loading…")));
    }
    if (this.drag && this.pos) root.child(this.ghost(t));
    if (this.modal) root.child(this.modalView(t));
    if (this.picker) root.child(this.pickerView(t));
    if (this.startAsk) root.child(this.startAskView(t));
    return root;
  }

  pickerView(t) {
    const close = (cx) => this.closePicker(cx);
    switch (this.picker.mode) {
      case "tags": return this.tagPicker(t);
      case "menu": return this.dialog(t, "board-menu", 280, close, [
        div().font_semibold().child(tr("Board menu")),
        this.button(t, "open-archive", tr("Task archive"), "", (cx) => {
          this.findArchived.set_value("");
          const picker = this.picker = { mode: "archive" };
          this.findArchived.focus();
          cx.notify();
          return this.later(cx, (cx) => this.loadArchive(cx, picker));
        }),
      ]);
      case "archive": return this.archiveView(t, close);
      case "confirmArchive": return this.archiveConfirmation(t, close);
      default: return this.projectPicker(t);
    }
  }

  archiveButton(t, items) {
    const color = items.length ? t.muted : t.dim;
    return v_flex().id("archive-all").size(26).flex_none().items_center().justify_center().rounded(6)
      .tooltip(tr("Archive all"))
      .child(div().w(16).h(4).rounded(1).border_1().border_color(color))
      .child(v_flex().w(14).h(10).pt(2).items_center().border_1().border_color(color)
        .child(div().w(6).h(1).bg(color)))
      .when(!items.length, (el) => el.opacity(0.45))
      .when(items.length > 0, (el) => el.cursor_pointer().hover((s) => s.bg(t.surface))
        .on_click((_e, cx) => {
          cx.stop_propagation();
          const scope = [tr("Project: {0}", this.projectName(this.currentProject()))];
          const tags = this.board.tags?.filter((tag) => this.tagFilter.has(tag.id)) ?? [];
          if (tags.length) scope.push(tr("Labels: {0}", tags.map((tag) => tag.name).join(", ")));
          if (this.filter) scope.push(tr("State: {0}", this.board.label_titles?.[this.filter] ?? this.filter));
          if (this.query) scope.push(tr("Search: {0}", this.search.value().trim()));
          this.picker = { mode: "confirmArchive", keys: items.map((task) => task.key), scope };
          cx.notify();
        }));
  }

  archiveConfirmation(t, close) {
    const { keys, scope } = this.picker;
    return this.dialog(t, "confirm-archive", 440, close, [
      div().font_semibold().child(tr("Archive tasks from Done ({0})?", keys.length)),
      v_flex().id("archive-scope").min_h(0).overflow_y_scrollbar().gap(4)
        .children(scope.map((line) => div().flex_none().whitespace_normal().child(line))),
      h_flex().flex_none().gap(8).justify_end()
        .child(this.button(t, "archive-cancel", tr("Cancel"), "", close))
        .child(this.button(t, "archive-ok", tr("Archive all"), "primary", (cx) => this.changeArchive(cx, keys))),
    ]);
  }

  async loadArchive(cx, picker) {
    try {
      picker.tasks = (await this.readBoard("--archived")).tasks;
    } catch (e) {
      picker.error = String(e.message ?? e);
      if (!picker.sent) await this.refresh(cx);
    }
    cx.notify();
  }

  archiveView(t, close) {
    const { tasks, error } = this.picker;
    const q = this.findArchived.value().trim().toLowerCase();
    const rows = (tasks ?? []).filter((task) => !q || found(q, task.key, task.title, task.ticket, this.projectName(task.project || "*")))
      .map((task) => h_flex().flex_none().items_center().gap(8)
        .child(v_flex().flex_1().min_w(0).gap(2)
          .child(div().truncate().child(task.key + " · " + task.title))
          .child(div().truncate().text_size(11).text_color(t.muted).child(this.projectName(task.project || "*"))))
        .child(this.button(t, "restore-" + task.key, tr("Restore to Done"), "", (cx) => this.changeArchive(cx, [task.key]))));
    if (!rows.length) rows.push(div().text_color(error ? t.blocked : t.muted)
      .child(error || (!tasks ? tr("Loading…") : tasks.length ? tr("Nothing found") : tr("No archived tasks"))));
    return this.dialog(t, "task-archive", 560, close, [
      div().font_semibold().child(tr("Task archive")),
      this.input(t, this.findArchived),
      v_flex().id("archive-list").min_h(0).max_h(340).overflow_y_scrollbar().gap(8).children(rows),
      h_flex().justify_end().child(this.button(t, "archive-close", tr("Close"), "", close)),
    ]).on_scroll_wheel((_e, cx) => cx.stop_propagation());
  }

  changeArchive(cx, keys) {
    const picker = this.picker;
    if (!picker || picker.sent) return;
    picker.sent = true;
    const restore = picker.mode === "archive";
    const command = restore ? "restore" : "archive";
    return this.later(cx, async (cx) => {
      let error;
      try {
        const r = await this.tq([command, ...keys, "--json"]);
        if (r.code !== 0) error = r.body?.error?.message || r.stderr || tr("tq {0}: exit code {1}", command, r.code);
      } catch (e) {
        error = String(e.message ?? e);
      }
      // A watch refresh started before the command must not overwrite the verified board.
      this.boardGeneration = {};
      await this.refresh(cx);
      if (restore) await this.loadArchive(cx, picker);
      picker.sent = false;
      if (!restore || picker.error) this.closePicker(cx);
      error ||= this.error || picker.error;
      if (!error) {
        const visible = new Map(this.board.tasks.map((task) => [task.key, task.status]));
        const verified = restore
          ? visible.get(keys[0]) === "done" && !picker.tasks.some((task) => task.key === keys[0])
          : keys.every((key) => !visible.has(key));
        if (!verified) error = tr("Could not verify the change after refreshing the board");
      }
      if (error) notify({ title: "tq", body: error, level: "error" });
      cx.notify();
    });
  }

  projects() {
    return this.board?.projects ?? [];
  }

  currentProject() {
    return this.project === "*" || this.projects().some((p) => p.key === this.project && !p.archived) ? this.project : "";
  }

  projectName(key) {
    if (!key) return tr("All projects");
    if (key === "*") return tr("No project");
    return this.projects().find((p) => p.key === key)?.name ?? key;
  }

  projectTasks() {
    const tasks = this.board?.tasks ?? [];
    const key = this.currentProject();
    const ids = [...(this.tagFilter ?? [])];
    if (!key && !ids.length) return tasks;
    return tasks.filter((task) => (!key || (task.project || "*") === key)
      && ids.every((id) => task.tags?.some((tag) => tag.id === id)));
  }

  tagPills(t, task, scope) {
    return h_flex().flex_wrap().gap(4).children(task.tags.map(({ id, name, color }) =>
      h_flex().id(`${scope}-tag-${task.key}-${id}`).max_w(168).items_center().gap(4).px(6).py(2).rounded(8)
        .bg(tint(color, 0.16)).border_1().border_color(this.tagFilter.has(id) ? color : tint(color, 0.35))
        .cursor_pointer().tooltip(name).hover((s) => s.border_color(color))
        .on_mouse_down("left", (_e, cx) => cx.stop_propagation())
        .on_click((_e, cx) => { cx.stop_propagation(); this.tagFilter.add(id); cx.notify(); })
        .child(this.dot(color)).child(div().min_w(0).truncate().text_size(11).child(name))));
  }

  openTags(cx, key) {
    this.picker = { mode: "tags", key };
    this.findTag.set_value("");
    this.findTag.focus();
    cx.notify();
  }

  editTag(cx, tag) {
    if (this.picker.sent) return;
    this.picker.edit = tag;
    this.picker.color = tag?.color ?? "#3478FF";
    this.picker.deleting = false;
    this.tagName.set_value(tag?.name ?? "");
    if (tag) this.tagName.focus();
    else this.findTag.focus();
    cx.notify();
  }

  backFromTag(cx) {
    if (this.picker.sent) return;
    if (!this.picker.deleting) return this.editTag(cx, null);
    this.picker.deleting = false;
    this.tagName.focus();
    cx.notify();
  }

  saveTag(cx) {
    const { edit, color, deleting } = this.picker ?? {};
    const name = this.tagName.value().trim();
    if (!edit || !name || deleting) return;
    if (!edit.id) return this.changeTags(cx, [["new", "--color", color, "--", name]]);
    const commands = [];
    if (name !== edit.name) commands.push(["rename", "--", edit.name, "--", name]);
    if (color !== edit.color) commands.push(["color", "--", name, color]);
    return this.changeTags(cx, commands);
  }

  changeTags(cx, commands) {
    const picker = this.picker;
    if (picker.sent) return;
    picker.sent = true;
    return this.later(cx, async (cx) => {
      try {
        for (const args of commands) {
          const r = await this.tq(["label", ...args, "--json"]);
          if (r.code !== 0) {
            notify({ title: "tq", body: r.body?.error?.message || r.stderr, level: "error" });
            return;
          }
          if (args[0] === "rename") picker.edit = r.body;
        }
        picker.edit = null;
        this.findTag.focus();
      } finally {
        await this.refresh(cx);
        picker.sent = false;
        cx.notify();
      }
    });
  }

  tagEditor(t) {
    const { edit, deleting, color } = this.picker;
    const back = (cx) => this.backFromTag(cx);
    if (deleting) return this.dialog(t, "delete-tag", 400, back, [
      div().font_semibold().child(tr("Delete “{0}” from all tasks?", edit.name)),
      h_flex().gap(8).justify_end()
        .child(this.button(t, "cancel-delete", tr("Cancel"), "", back))
        .child(this.button(t, "confirm-delete", tr("Delete"), "danger", (cx) => this.changeTags(cx, [["delete", "--", edit.name]]))),
    ]);
    const colors = [...new Set([...SWATCHES, "#3478FF", edit.color].filter(Boolean))];
    return this.dialog(t, "tag-editor", 400, back, [
      div().font_semibold().child(edit.id ? tr("Edit label") : tr("New label")),
      this.input(t, this.tagName),
      h_flex().gap(10).children(colors.map((value) =>
        div().id("tag-color-" + value).size(22).rounded(11).bg(value).cursor_pointer().border_2()
          .border_color(color === value ? t.foreground : t.popover)
          .on_click((_e, cx) => { this.picker.color = value; cx.notify(); }))),
      h_flex().gap(8)
        .when(Boolean(edit.id), (el) => el.child(this.button(t, "delete-tag-button", tr("Delete"), "danger", (cx) => {
          this.picker.deleting = true;
          cx.notify();
        })))
        .child(div().flex_1()).child(this.button(t, "tag-cancel", tr("Cancel"), "", back))
        .child(this.button(t, "tag-save", edit.id ? tr("Save") : tr("Create"), "primary", (cx) => this.saveTag(cx))),
    ]);
  }

  tagPicker(t) {
    const { key, edit } = this.picker;
    if (edit) return this.tagEditor(t);
    const selected = key ? new Set(this.task(key)?.tags?.map((tag) => tag.id)) : this.tagFilter;
    const query = this.findTag.value().trim().toLowerCase();
    const visible = (this.board.tags ?? []).filter((tag) => tag.name.toLowerCase().includes(query));
    const close = (cx) => this.closePicker(cx);
    const rows = visible.map((tag) => {
      const on = selected.has(tag.id);
      return h_flex().flex_none().gap(6).items_center()
        .child(h_flex().id("tag-option-" + tag.id).flex_1().min_w(0).gap(8).px(8).h(30).rounded(6).items_center()
          .bg(on ? t.selected : t.surface).cursor_pointer().hover((s) => s.bg(t.hover))
          .on_click((_e, cx) => {
            if (key) return this.changeTags(cx, [[on ? "remove" : "add", key, "--", tag.name]]);
            if (on) selected.delete(tag.id);
            else selected.add(tag.id);
            cx.notify();
          })
          .child(this.dot(tag.color)).child(div().flex_1().truncate().child(tag.name))
          .when(on, (el) => el.child("✓")))
        .child(this.button(t, "edit-tag-" + tag.id, "…", "", (cx) => this.editTag(cx, tag)));
    });
    if (!rows.length) rows.push(div().text_color(t.muted).child(tr("Nothing found")));
    return this.dialog(t, "tag-picker", 420, close, [
      div().font_semibold().child(key ? tr("Labels for {0}", key) : tr("Filter by all selected labels")),
      this.input(t, this.findTag),
      v_flex().id("tag-options").max_h(260).overflow_y_scroll().gap(4).children(rows),
      h_flex().gap(8)
        .child(this.button(t, "new-tag", tr("+ New label"), "", (cx) => this.editTag(cx, {})))
        .child(div().flex_1())
        .when(!key && selected.size > 0, (el) => el.child(this.button(t, "reset-tags", tr("Reset"), "", (cx) => {
          selected.clear();
          cx.notify();
        })))
        .child(this.button(t, "close-tags", tr("Close"), "", close)),
    ]).on_scroll_wheel((_e, cx) => cx.stop_propagation());
  }

  projectBadge(t, key) {
    const p = this.projects().find((p) => p.key === key);
    return h_flex().gap(4).items_center().min_w(0).max_w(130)
      .child(this.dot(p?.color || t.accent))
      .child(div().truncate().text_size(11).text_color(t.muted).child(this.projectName(key)));
  }

  projectButton(t, id, key, pick) {
    return this.button(t, id, h_flex().gap(6).items_center()
      .child(div().max_w(140).truncate().child(this.projectName(key))).child("▾"), "", pick);
  }

  openPicker(cx, mode, task) {
    this.picker = { mode, task };
    this.findProject.set_value("");
    this.findProject.focus();
    cx.notify();
  }

  closePicker(cx) {
    if (this.picker?.sent) return;
    this.picker = null;
    this.handle.focus();
    cx.notify();
  }

  pickProject(cx, key) {
    const picker = this.picker;
    if (!picker || picker.sent) return;
    if (picker.mode === "move") {
      picker.sent = true;
      return this.act(cx, ["project", "move", picker.task.key, key === "*" ? "--no-project" : key], "", (r, cx) => {
        picker.sent = false;
        if (r.code !== 0) return;
        this.closePicker(cx);
        if (this.sel?.key === picker.task.key && this.currentProject() && this.currentProject() !== key) this.hidePanel(cx);
      });
    }
    if (this.project !== key) {
      this.project = key;
      this.projectFilter?.save(key, cx);
      this.hidePanel(cx);
    }
    this.closePicker(cx);
  }

  editProject(cx, project) {
    this.picker.edit = project || {};
    this.projectPrefix.set_value(project?.task_prefix ?? "");
    this.projectTitle.set_value(project?.name ?? "");
    this.projectFolder.set_value(project?.path ?? "");
    this.countRepos(cx);
    this.repoPath.set_value("");
    this.projectTitle.focus();
    cx.notify();
  }

  countRepos(cx) {
    const picker = this.picker;
    const project = picker.edit;
    if (!project.key) return;
    picker.count = null;
    cx.spawn(async (cx) => {
      const r = await this.tq(["project", "repos", project.key, "--json"]);
      if (this.picker !== picker || picker.edit !== project) return;
      picker.count = r.code === 0 && Array.isArray(r.body) ? r.body.length : -1;
      cx.notify();
    });
  }

  browseProject(cx) {
    const picker = this.picker;
    cx.spawn(async (cx) => {
      const folder = await pickFolder({ prompt: tr("Browse") });
      if (folder && this.picker === picker) {
        this.projectFolder.set_value(folder);
        cx.notify();
      }
    });
  }

  changeProject(cx, args) {
    const picker = this.picker;
    if (!picker || picker.sent) return;
    picker.sent = true;
    return this.act(cx, ["project", ...args], "", (r, cx) => {
      picker.sent = false;
      if (r.code !== 0) return;
      if (args[0] === "new" || args[0] === "init") return this.pickProject(cx, r.body.key);
      if (args[0] === "archive" && this.project === r.body.key) {
        this.project = "";
        this.projectFilter?.save("", cx);
      }
      if (["color", "repo"].includes(args[0])) {
        picker.edit = r.body;
        this.countRepos(cx);
        this.repoPath.set_value("");
      } else this.closePicker(cx);
    });
  }

  saveProject(cx) {
    const name = this.projectTitle.value().trim();
    const key = this.picker?.edit?.key;
    const folder = this.projectFolder.value().trim();
    const prefix = this.projectPrefix.value().trim();
    const flags = prefix === (this.picker.edit.task_prefix ?? "") ? [] : ["--prefix", prefix];
    if (!key && folder) return this.changeProject(cx, ["init", ...flags, ...(name ? ["--name", name] : []), "--", folder]);
    const args = key ? ["rename", key] : ["new"];
    if (folder !== (this.picker.edit.path ?? "")) args.push(...(folder ? ["--path", folder] : ["--clear"]));
    if (name) return this.changeProject(cx, [...args, ...flags, "--", name]);
  }

  linkRepo(cx) {
    const path = this.repoPath.value().trim();
    if (path) return this.changeProject(cx, ["repo", "add", this.picker.edit.key, path.replace(/^~\//, home() + "/")]);
  }

  projectEditor(t) {
    const p = this.picker.edit;
    const close = (cx) => this.closePicker(cx);
    const rows = [
      div().text_size(16).font_semibold().child(p.key ? tr("Edit project") : tr("New project")),
      this.input(t, this.projectTitle),
      div().text_color(t.muted).child(tr("Task prefix")),
      this.input(t, this.projectPrefix),
      div().text_color(t.muted).child(tr("Project folder")),
      h_flex().gap(6).items_center()
        .child(div().flex_1().min_w(0).child(this.input(t, this.projectFolder)))
        .child(this.button(t, "browse-project", tr("Browse"), "", (cx) => this.browseProject(cx))),

    ];
    if (p.key) {
      if (this.picker.count != null && this.projectFolder.value() === (p.path ?? "")) {
        rows.push(div().text_size(12).text_color(t.muted).child(this.picker.count < 0
          ? tr("Could not read the folder") : tr("Repositories found: {0}", this.picker.count)));
      }
      if (p.path && this.projectFolder.value() === p.path) {
        rows.push(h_flex().gap(6).flex_wrap()
          .child(this.button(t, "open-project", tr("Open in IDE"), "", (cx) => this.act(cx, ["project", "open", p.key], "")))
          .child(this.button(t, "open-instructions", tr("Open instructions"), "", (cx) => this.act(cx, ["project", "context", p.key, "--edit"], ""))));
      }
      rows.push(h_flex().gap(10).children(SWATCHES.map((color) =>
        div().id("color-" + color).size(20).rounded(10).bg(color).cursor_pointer().border_2()
          .border_color(p.color === color ? t.foreground : t.popover)
          .on_click((_e, cx) => this.changeProject(cx, ["color", p.key, color])))));
      rows.push(div().text_color(t.muted).child(tr("Linked repositories")));
      if (p.repos.length) rows.push(v_flex().id("repos").max_h(128).overflow_y_scrollbar().gap(4).children(p.repos.map((path, i) =>
        h_flex().items_center().gap(6).child(div().flex_1().min_w(0).truncate().child(tildePath(path)))
          .child(this.button(t, "unlink-" + i, "×", "", (cx) => this.changeProject(cx, ["repo", "remove", p.key, path]))))));
      rows.push(h_flex().gap(6).items_center().child(div().flex_1().min_w(0).child(this.input(t, this.repoPath)))
        .child(this.button(t, "link-repo", "+", "", (cx) => this.linkRepo(cx))));
    }
    rows.push(h_flex().gap(8)
      .when(Boolean(p.key), (el) => el.child(this.button(t, "archive", tr("Archive"), "danger", (cx) => this.changeProject(cx, ["archive", p.key]))))
      .child(div().flex_1()).child(this.button(t, "project-cancel", tr("Cancel"), "", close))
      .child(this.button(t, "project-save", p.key ? tr("Save") : tr("Create"), "primary", (cx) => this.saveProject(cx))));
    return this.dialog(t, "project-editor", 440, close, rows);
  }

  projectPicker(t) {
    const { mode, task, edit, archived } = this.picker;
    if (edit) return this.projectEditor(t);
    const active = task ? task.project || "*" : this.currentProject();
    const query = this.findProject.value().trim().toLowerCase();
    const items = archived ? [] : [...(mode === "filter" ? [{ key: "" }] : []), { key: "*" }];
    items.push(...this.projects().filter((p) => Boolean(p.archived) === Boolean(archived)));
    const visible = items.filter((p) => this.projectName(p.key).toLowerCase().includes(query));
    return this.dialog(t, "project-picker", 400, (cx) => this.closePicker(cx), [
      div().font_semibold().child(archived ? tr("Archived projects") : tr("Choose a project")),
      this.input(t, this.findProject),
      v_flex().id("project-options").max_h(260).overflow_y_scrollbar().gap(4).children(visible.map((p, i) =>
        h_flex().gap(6).items_center().flex_none()
          .child(h_flex().id("pick-" + i).flex_1().min_w(0).items_center().px(10).h(32).gap(8).rounded(6)
            .bg(active === p.key ? t.selected : t.surface).cursor_pointer().hover((s) => s.bg(t.hover))
            .when(Boolean(p.name) && !archived && mode === "filter", (el) => el.on_mouse_down("right", (_e, cx) => {
              cx.stop_propagation();
              this.editProject(cx, p);
            }))
            .on_click((_e, cx) => archived ? this.changeProject(cx, ["restore", p.key]) : this.pickProject(cx, p.key))
            .child(this.dot(p.color || (p.name ? t.accent : t.dim)))
            .child(div().flex_1().min_w(0).truncate().child(this.projectName(p.key)))
            .child(archived ? tr("Restore") : active === p.key ? "✓" : ""))
          .when(Boolean(p.name) && !archived && mode === "filter", (el) => el.child(this.button(t, "manage-" + i, "…", "", (cx) => this.editProject(cx, p)))))),
      h_flex().gap(8)
        .child(this.button(t, "add-project", tr("+ New project"), "", (cx) => this.editProject(cx)))
        .when(mode === "filter" && this.projects().some((p) => p.archived), (el) => el.child(this.button(t, "archived",
          archived ? tr("All projects") : tr("Archived projects"), "", (cx) => {
            this.picker.archived = !archived;
            this.findProject.set_value("");
            cx.notify();
          }))),
    ]);
  }

  orchestratorButton(t, project) {
    const open = project.session_space && spaces().some(s => s.id === project.session_space);
    const label = h_flex().gap(6).items_center()
      .child(div().size(8).rounded(4).border_1().border_color(open ? t.closable : t.dim)
        .when(Boolean(open), el => el.bg(t.closable)))
      .child(this.board.orchestrator_title ?? tr("Orchestrator"));
    return this.button(t, "project-session-" + project.key, label, "",
      () => this.openSession(["project", "session", project.key]));
  }

  header(t) {
    const key = this.currentProject();
    const project = this.projects().find(p => p.key === key);
    const tabs = [["tasks", tr("Tasks")], ["lanes", tr("Subtasks")]];
    const counts = { needs_me: 0, closable: 0, stale: 0, paused: 0 };
    for (const x of this.projectTasks()) {
      if (x.status === "done") continue;
      for (const k of Object.keys(counts)) if (x.labels[k]) counts[k]++;
    }
    const filters = this.labels(t).map(([id, color]) => [id, capital(this.board?.label_titles?.[id] ?? id), color]);
    return h_flex().px(16).h(48).flex_none().gap(12).items_center().border_b(1).border_color(t.border).bg(t.chrome)
      .child(div().id("board-menu-button").text_size(15).font_semibold().child("tq ▾").tooltip(tr("Board menu"))
        .when(Boolean(this.board), (el) => el.cursor_pointer().on_click((_e, cx) => {
          this.picker = { mode: "menu" };
          cx.notify();
        })))
      .when(Boolean(this.board) && !this.demo, (el) => el
        .child(this.projectButton(t, "projects", key, (cx) => this.openPicker(cx, "filter")))
        .when(Boolean(project), el => el.child(this.orchestratorButton(t, project))))
      .child(h_flex().p(2).gap(2).rounded(8).bg(t.surface).border_1().border_color(t.border).children(tabs.map(([id, label]) =>
        div().id(`view-${id}`).px(10).h(24).flex().items_center().rounded(6).cursor_pointer()
          .bg(this.view === id ? t.selected : t.surface).text_color(this.view === id ? t.foreground : t.muted)
          .hover((s) => s.text_color(t.foreground))
          .on_click((_e, cx) => { this.view = id; this.saveUi(cx); cx.notify(); })
          .child(label)
          .child(div().pl(6).text_size(11).text_color(t.dim).child(VIEW_HINTS[id])))))
      .child(div().w(1).h(20).bg(t.border))
      .child(h_flex().id("status-filters").flex_1().min_w(0).h(32).items_center().overflow_x_scroll().gap(6).children(filters.map(([id, label, color]) => {
        const on = this.filter === id;
        return h_flex().id(`filter-${id}`).flex_none().px(10).h(24).gap(6).items_center().rounded(12).cursor_pointer()
          .border_1().border_color(on ? color : t.border).bg(on ? tint(color, 0.15) : t.surface)
          .hover((s) => s.border_color(color))
          .on_click((_e, cx) => { this.filter = on ? null : id; cx.notify(); })
          .child(div().size(7).rounded(4).bg(color))
          .child(div().text_color(on ? t.foreground : t.muted).child(label))
          .child(div().text_color(counts[id] ? t.foreground : t.dim).font_semibold().child(String(counts[id])));
      })))
      .when(this.view === "lanes", (el) => el.child(div().w(1).h(20).bg(t.border)).child(
        h_flex().id("full-cols").gap(8).items_center().cursor_pointer()
          .on_click((_e, cx) => { this.fullCols = !this.fullCols; this.saveUi(cx); cx.notify(); })
          .child(h_flex().w(28).h(16).p(2).rounded(8).bg(this.fullCols ? t.accent : t.input)
            .when(this.fullCols, (el) => el.justify_end())
            .child(div().size(12).rounded(6).bg(t.background)))
          .child(div().text_color(this.fullCols ? t.foreground : t.muted).child(tr("Expand")))))
      .child(div().id("search-field").w(220).flex_none()
        .on_mouse_down("left", (_e, cx) => { cx.stop_propagation(); this.search.focus(); })
        .child(this.input(t, this.search).h(28)))
      .when(Boolean(this.board), (el) => el.child(this.button(t, "filter-tags", tr("Labels") + " · " + this.tagFilter.size,
        this.tagFilter.size ? "primary" : "", (cx) => this.openTags(cx))))
      .when(this.board?.update && !this.demo, (el) => el.child(this.updateButton(t)))
      .child(this.watchStatus(t))
      .when(this.demo, (el) => el.child(div().px(8).h(20).flex().items_center().rounded(4).bg(tint(t.unknown, 0.2)).text_color(t.unknown).text_size(11).child(tr("DEMO DATA"))));
  }

  updateButton(t) {
    const hint = this.updating ? tr("Updating tq…") : tr("tq {0} is out — click to update", this.board.update);
    return h_flex().id("tq-update").size(20).flex_none().items_center().justify_center().rounded(10).text_size(12)
      .bg(tint(t.accent, 0.15)).text_color(t.accent).tooltip(hint)
      .when(!this.updating, (el) => el.cursor_pointer().hover((s) => s.bg(tint(t.accent, 0.3)))
        .on_click((_e, cx) => { cx.stop_propagation(); this.selfUpdate(cx); }))
      .child(this.updating ? "…" : "↑");
  }

  // tq setup from the new binary reinstalls this mod, and Herdr app reloads the board with it.
  selfUpdate(cx) {
    this.updating = true;
    cx.notify();
    return this.later(cx, async (cx) => {
      try {
        const r = await this.tq(["selfupdate"]);
        notify({ title: "tq", body: (r.code === 0 ? r.stdout : r.stderr || r.stdout).trim(), level: r.code === 0 ? "success" : "error" });
      } finally {
        this.updating = false;
        await this.refresh(cx);
      }
    });
  }

  // When the watcher last looked at PRs and releases; stale or failing is visible at a glance.
  watchStatus(t) {
    const w = this.board?.watch;
    if (!w) return div().text_size(11).text_color(t.dim).child(tr("watcher has not run yet"));
    const mins = Math.round((Date.now() - new Date(w.finished_at).getTime()) / 60000);
    const ago = mins < 1 ? tr("just now") : mins < 60 ? tr("{0} min ago", mins) : tr("{0} h ago", Math.round(mins / 60));
    const bad = w.errors?.length > 0, old = mins * 60 > (this.board?.watch_stale_after ?? 1800);
    return h_flex().id("watch-status").gap(6).items_center()
      .when(bad, (el) => el.cursor_pointer().on_click((_e, cx) => { cx.stop_propagation(); this.watchOpen = !this.watchOpen; cx.notify(); }))
      .child(this.dot(bad ? t.blocked : old ? t.unknown : t.closable))
      .child(div().text_size(11).text_color(bad ? t.blocked : t.muted)
        .child(`watcher: ${ago}${bad ? ` · ${tr("errors: {0}", w.errors.length)} ${this.watchOpen ? "▴" : "▾"}` : ""}`));
  }

  // Errors of the last watcher pass, toggled by clicking its status in the header.
  watchErrors(t) {
    const errs = this.board?.watch?.errors ?? [];
    return v_flex().id("watch-errors").px(16).py(10).gap(6).flex_none().max_h(240).overflow_y_scrollbar()
      .bg(tint(t.blocked, 0.06)).border_b(1).border_color(t.border)
      .child(div().text_size(11).font_semibold().text_color(t.dim).child(tr("ERRORS FROM THE LAST WATCHER PASS")))
      .children(errs.map((e, i) => this.text(`watch-err-${i}`, e, 12, t.foreground)));
  }

  pill(text, color) {
    return div().px(6).h(18).flex().flex_none().items_center().rounded(9).text_size(11).bg(tint(color, 0.16)).text_color(color).child(text);
  }

  // Task labels and their colors; captions come from tq (label_titles).
  labels(t) {
    return [["needs_me", t.blocked], ["closable", t.closable], ["stale", t.stale], ["paused", t.idle]];
  }

  labelPills(t, task) {
    const out = [];
    const l = task.labels;
    for (const [id, color] of this.labels(t).slice(0, 3)) {
      if (l[id]) out.push(this.pill(this.board?.label_titles?.[id] ?? id, id === "needs_me" ? toneColor(t, task.tone) : color));
    }
    if (task.agents_left_open) out.push(this.pill(tr("not cleaned up after agent"), t.stale));
    if (l.paused && task.paused_until) {
      const d = new Date(task.paused_until);
      out.push(this.pill(tr("paused until {0}", `${String(d.getDate()).padStart(2, "0")}.${String(d.getMonth() + 1).padStart(2, "0")}`), t.idle));
    }
    return out;
  }

  progress(t, l, width) {
    const pct = l.total ? l.done / l.total : 0;
    return h_flex().gap(8).items_center()
      .child(div().w(width).h(4).rounded(2).bg(t.raised).child(div().h(4).rounded(2).w(Math.max(pct ? 4 : 0, Math.round(width * pct))).bg(pct === 1 ? t.closable : t.accent)))
      .child(div().text_size(11).text_color(t.muted).child(`${l.done}/${l.total}`));
  }

  text(id, value, size, color) {
    return TextView.markdown(id, md(value)).selectable(true).text_size(size).text_color(color);
  }

  chip(t, text) {
    return div().px(5).h(16).flex().flex_none().items_center().rounded(4).bg(t.raised).text_size(11).font_semibold().child(text);
  }

  dot(color) {
    return div().size(6).flex_none().rounded(3).bg(color);
  }

  // ---- task board --------------------------------------------------------------------------------

  taskBoard(t) {
    const hits = new Map(this.tasks().map((x) => [x, this.taskHits(x)]).filter(([, h]) => h));
    const tasks = [...hits.keys()];
    return h_flex().flex_1().min_h(0).gap(12).p(16).children(TASK_COLUMNS.map((col) => {
      const items = tasks.filter((x) => x.status === col.status);
      const zone = { kind: "task", status: col.status };
      const column = v_flex().id(`col-${col.status}`).flex_1().min_w(0).h_full().rounded(10).bg(t.chrome).border_1().border_color(t.border);
      return this.dropZone(column, zone, t)
        .child(h_flex().px(12).h(40).flex_none().gap(8).items_center()
          .child(div().font_semibold().child(col.title))
          .child(div().text_color(t.dim).child(String(items.length)))
          .when(col.status === "done", (el) => el.child(div().flex_1()).child(this.archiveButton(t, items))))
        .child(v_flex().id(`list-${col.status}`).flex_1().min_h(0).px(8).pb(8).gap(8).overflow_y_scrollbar()
          .children(items.map((task) => this.taskCard(t, task, hits.get(task)))));
    }));
  }

  taskSummary(task) {
    const { total, done, remaining } = task.labels;
    const checks = task.checklist.filter((c) => !c.promoted_to);
    const checked = checks.filter((c) => c.done).length;
    // ComputeLabels lists open subtasks, unchecked items, then PRs in that order.
    const open = total - done;
    const rest = remaining.slice(0, open).concat(remaining.slice(open + checks.length - checked));
    return { rest, progress: checks.length ? checked + "/" + checks.length : "" };
  }

  taskCard(t, task, subs) {
    const sel = this.sel?.key === task.key && !this.sel.suffix;
    const dragging = this.drag?.kind === "task" && this.drag.key === task.key;
    const { rest, progress } = this.taskSummary(task);
    const card = v_flex().id(`task-${task.key}`).p(10).gap(6).rounded(8).bg(t.background).border_1()
      .border_color(sel ? t.accent : t.border).cursor_pointer().hover((s) => s.border_color(sel ? t.accent : t.input))
      .when(dragging, (el) => el.opacity(0.3))
      .on_mouse_down("left", (e) => this.onPress(e, { kind: "task", key: task.key, status: task.status, title: task.title }))
      .on_click((_e, cx) => this.clickCard(cx, { key: task.key }))
      .child(h_flex().gap(6).items_center()
        .child(div().text_size(11).text_color(t.muted).font_semibold().child(this.mark(t, task.key)))
        .when(!this.currentProject() && Boolean(task.project), (el) => el.child(this.projectBadge(t, task.project)))
        .child(div().flex_1())
        .children(this.labelPills(t, task)))
      .child(div().text_size(13).font_semibold().child(this.mark(t, task.title)));
    const reason = startBlockReason(task);
    if (reason) card.child(div().text_size(12).text_color(t.blocked).whitespace_normal().child(reason));
    if (task.tags?.length) card.child(this.tagPills(t, task, "card"));
    if (subs.length) {
      card.child(v_flex().gap(4).children(subs.map((s) => h_flex().gap(6).items_start().text_size(12).text_color(t.muted)
        .child(this.chip(t, this.mark(t, s.suffix)))
        .child(div().flex_1().min_w(0).child(this.mark(t, s.title))))));
    }
    if (task.labels.total > 0) card.child(this.progress(t, task.labels, 120));
    if (progress) card.child(div().text_size(12).text_color(t.muted).child(tr("Checklist") + " · " + progress));
    if (task.status !== "done" && rest.length) {
      card.child(v_flex().gap(2).children(rest.slice(0, 2).map((r) => div().text_size(12).text_color(t.muted).truncate().child(r))));
      if (rest.length > 2) card.child(div().text_size(11).text_color(t.dim).child(tr("and {0} more", rest.length - 2)));
    }
    return card;
  }

  // ---- subtask board -----------------------------------------------------------------------------

  columns(tasks) {
    const used = new Set();
    for (const task of tasks) for (const s of task.subtasks) for (const st of this.board.routes[s.route] ?? []) used.add(st.name);
    return this.board.columns.filter((c) => used.has(c));
  }

  // Occupied columns share the width and empty ones collapse to strips; while dragging or with
  // "Expand" all are open.
  columnWidths(cols, busy, withPanel) {
    const total = (this.size?.width ?? 1400) - (withPanel ? PANEL_W : 0) - LANE_W - 32 - GAP;
    const i = this.drag?.kind === "sub" && this.lastWidths ? cols.indexOf(this.drag.stage) : -1;
    if (i >= 0) return this.dragWidths(cols, i, total);
    const open = (c) => this.drag?.kind === "sub" || this.fullCols || busy.has(c);
    const wide = cols.filter(open);
    const narrow = cols.length - wide.length;
    const each = Math.floor((total - narrow * (COLLAPSED_W + GAP)) / Math.max(1, wide.length)) - GAP;
    // While dragging, columns shrink to the window so the target never scrolls off sideways.
    const w = Math.max(this.drag?.kind === "sub" ? 56 : 96, Math.min(180, each));
    return new Map(cols.map((c) => [c, open(c) ? w : COLLAPSED_W]));
  }

  // The dragged card's column keeps its place and width: columns left of it share the old space, right ones the rest.
  dragWidths(cols, i, total) {
    const was = this.lastWidths;
    const left = cols.slice(0, i).reduce((sum, c) => sum + (was.get(c) ?? COLLAPSED_W) + GAP, 0);
    const lw = i ? left / i - GAP : 0;
    const cw = was.get(cols[i]) ?? 96, n = cols.length - i - 1;
    const rw = n ? Math.max(56, Math.min(180, Math.floor((total - left - cw - GAP) / n) - GAP)) : 0;
    return new Map(cols.map((c, j) => [c, j < i ? lw : j === i ? cw : rw]));
  }

  laneBoard(t, withPanel) {
    const subs = new Map(this.tasks().filter((x) => x.status !== "done").map((x) => [x, this.laneSubs(x)]).filter(([, l]) => l.length));
    const tasks = [...subs.keys()];
    const cols = this.columns(tasks);
    const busy = new Set(tasks.flatMap((x) => subs.get(x).filter((s) => s.status !== "cancelled").map((s) => s.stage)));
    const widths = this.columnWidths(cols, busy, withPanel);
    if (!this.drag) this.lastWidths = widths;
    const d = this.drag?.kind === "sub" ? this.drag : null;
    const header = () => h_flex().h(36).gap(GAP).items_center().px(16).border_b(1).border_color(t.border).bg(t.canvas)
      .child(div().w(LANE_W).flex_none().text_color(t.dim).text_size(11).child(tr("TASK")))
      .children(cols.map((c) => {
        const w = widths.get(c);
        const target = d && this.canDrop(d, { kind: "sub", key: d.key, stage: c });
        return div().w(w).flex_none().text_color(target ? t.accent : busy.has(c) ? t.muted : t.dim).text_size(11).font_semibold().truncate()
          .when(Boolean(target), (el) => el.px(4).py(2).rounded(4).bg(tint(t.accent, 0.18)))
          .child(w >= 56 ? stageName(c) : stageName(c).slice(0, 2));
      }));
    const grid = v_flex();
    for (const task of tasks) {
      const sel = this.sel?.key === task.key;
      const lane = h_flex().id(`lanerow-${task.key}`).gap(GAP).px(16).py(8).items_start().border_b(1).border_color(t.border)
        .bg(sel ? tint(t.accent, 0.05) : t.canvas).cursor_pointer().hover((x) => x.bg(sel ? tint(t.accent, 0.08) : tint(t.hover, 0.5)))
        .on_click((_e, cx) => this.clickCard(cx, { key: task.key }));
      const dragRow = this.drag?.kind === "sub" && this.drag.key === task.key;
      if (dragRow) lane.items_stretch(); // target cells span the full row height next to the card
      // Dragging changes column widths and card wrapping; row heights freeze so the row stays under the pointer.
      lane.on_size_change((size) => { if (!this.drag) this.rowH.set(task.key, size.height / this.zoom()); });
      if (d && this.rowH.has(task.key)) lane.h(this.rowH.get(task.key)).overflow_hidden();
      lane.child(v_flex().w(LANE_W).flex_none().gap(4)
        .child(h_flex().gap(6).items_center()
          .child(div().text_size(11).text_color(t.muted).font_semibold().child(this.mark(t, task.key)))
          .children(this.labelPills(t, task)))
        .child(div().font_semibold().child(this.mark(t, task.title)))
        .when(Boolean(task.tags?.length), (el) => el.child(this.tagPills(t, task, "lane")))
        .child(this.progress(t, task.labels, 90)));
      for (const c of cols) {
        const zone = { kind: "sub", key: task.key, stage: c };
        const cell = v_flex().id(`cell-${task.key}-${c}`).w(widths.get(c)).flex_none().min_h(56).gap(6).p(4).rounded(8).border_1()
          .border_color("#00000000").when(!busy.has(c) && this.drag?.kind !== "sub", (el) => el.bg(tint(t.raised, 0.4)));
        const target = dragRow && this.canDrop(this.drag, zone);
        lane.child((target || !dragRow ? this.dropZone(cell, zone, t) : cell)
          .children(subs.get(task).filter((s) => s.stage === c && s.status !== "cancelled").map((s) => this.subCard(t, task, s))));
      }
      grid.child(lane);
    }
    if (!tasks.length) grid.child(div().p(16).text_color(t.muted).child(this.query ? tr("Nothing found") : tr("No tasks with subtasks")));
    // Header sits outside vertical scroll but inside horizontal: stages stay visible above their columns.
    return div().id("lanes-x").flex_1().min_h(0).overflow_x_scroll()
      .child(v_flex().h_full().child(header().flex_none())
        .child(v_flex().id("lanes").flex_1().min_h(0).overflow_y_scrollbar().child(grid)));
  }

  subCard(t, task, s) {
    const st = s.state;
    const sel = this.sel?.key === task.key && this.sel.suffix === s.suffix;
    const dragging = this.drag?.kind === "sub" && this.drag.key === task.key && this.drag.suffix === s.suffix;
    const note = this.noteHit(task, s);
    return v_flex().id(`sub-${task.key}-${s.suffix}`).p(8).gap(4).rounded(8).bg(t.background).border_1()
      .border_color(sel ? t.accent : s.needs_me ? toneColor(t, s.tone) : s.left_open ? t.stale : t.border).cursor_grab().hover((x) => x.border_color(sel ? t.accent : t.input))
      .when(dragging, (el) => el.opacity(0.3))
      .on_mouse_down("left", (e) => this.onPress(e, { kind: "sub", key: task.key, suffix: s.suffix, stage: s.stage, route: s.route, title: s.title }))
      .on_click((_e, cx) => this.clickCard(cx, { key: task.key, suffix: s.suffix }))
      .child(h_flex().gap(6).items_center()
        .child(div().text_size(11).text_color(t.dim).font_semibold().child(String(s.order)))
        .child(this.chip(t, this.mark(t, s.suffix)))
        .when(!this.currentProject() && Boolean(task.project), (el) => el.child(this.projectBadge(t, task.project))))
      .child(div().text_size(12).child(this.mark(t, s.title)))
      .child(h_flex().gap(6).items_start()
        .child(div().pt(4).child(this.dot(t[st.tone] ?? t.muted)))
        .child(div().flex_1().min_w(0).text_size(11).text_color(s.needs_me ? toneColor(t, s.tone) : t.muted).whitespace_normal().child(this.mark(t, st.text, breakable))))
      .when(Boolean(note), (el) => el.child(div().text_size(11).text_color(t.dim).child(this.mark(t, note))));
  }

  // The drag ghost is centered under the pointer wherever the card was grabbed.
  ghost(t) {
    const d = this.drag;
    return v_flex().absolute().left(this.pos.x - d.w / 2).top(this.pos.y - GHOST_H / 2).w(d.w).h(GHOST_H).px(10).gap(4).justify_center().rounded(8)
      .bg(t.popover).border_1().border_color(t.accent).shadow_lg().opacity(0.92)
      .child(div().text_size(11).text_color(t.muted).font_semibold().child(d.kind === "sub" ? `${d.key}/${d.suffix}` : d.key))
      .child(div().text_size(12).font_semibold().truncate().child(d.title));
  }

  // ---- detail panels -----------------------------------------------------------------------------

  // A button whose onClick returns a promise is locked and spinning until it settles, so nobody clicks twice.
  // The key includes the selected card, so "Close" of another task does not spin along.
  button(t, id, label, kind, onClick) {
    const primary = kind === "primary", danger = kind === "danger";
    const key = `${this.sel?.key}/${this.sel?.suffix ?? ""}:${id}`;
    const el = div().id(id).px(12).h(28).flex().flex_none().items_center().gap(6).rounded(6).text_size(12)
      .bg(primary ? t.solid : t.surface).text_color(primary ? t.solid_foreground : danger ? t.blocked : t.foreground)
      .border_1().border_color(primary ? t.solid : t.border);
    if (this.busy.has(key)) {
      return el.opacity(0.6).on_click((_e, cx) => cx.stop_propagation())
        .child(div().w(12).frames(SPINNER, 80)).child(label);
    }
    return el.cursor_pointer().hover((s) => s.opacity(0.85)).child(label)
      .on_click((_e, cx) => {
        cx.stop_propagation();
        const work = onClick(cx);
        if (typeof work?.then === "function") this.working(cx, key, work);
      });
  }

  working(cx, key, work) {
    this.busy.add(key);
    cx.notify();
    cx.spawn(async (cx) => {
      try { await work; } finally { this.busy.delete(key); cx.notify(); }
    });
  }

  // Action groups by what they act on, each in its own box. The agent group goes on top of a panel, as it is
  // needed most; the task's or subtask's own actions wait at the bottom.
  actions(t, panel, groups) {
    const shown = groups.filter(Boolean).map((g) => ({ ...g, buttons: g.buttons.flat().filter(Boolean) })).filter((g) => g.buttons.length);
    if (!shown.length) return;
    panel.child(v_flex().gap(8).children(shown.map((g) => v_flex().p(8).gap(6).rounded(8).bg(tint(t.background, 0.35)).border_1().border_color(tint(t.border, 0.6))
      .child(div().text_size(10).font_semibold().text_color(t.dim).child(g.title.toUpperCase()))
      .child(h_flex().gap(8).flex_wrap().children(g.buttons))
      .when(Boolean(g.note), (el) => el.child(div().text_size(11).text_color(t.muted).whitespace_normal().child(g.note))))));
  }

  // One agent button for every panel: open its tab if there is one, otherwise start it.
  agentButton(t, terminal, start, kind = "") {
    return terminal
      ? this.button(t, "agent-open", tr("Open agent tab"), "", () => goToTab(terminal))
      : this.button(t, "agent-start", tr("Start agent"), kind, start);
  }

  section(t, title) {
    return div().pt(8).text_size(11).font_semibold().text_color(t.dim).child(title.toUpperCase());
  }

  panelFrame(t, heading, onBack) {
    const panel = v_flex().id("detail").w(PANEL_W).flex_none().h_full().p(16).gap(10).bg(t.chrome).border_l(1).border_color(t.border).overflow_y_scrollbar()
      .on_click((_e, cx) => cx.stop_propagation());
    panel.child(h_flex().items_center().gap(8)
      .when(Boolean(onBack), (el) => el.child(div().id("detail-back").px(6).h(22).flex().items_center().rounded(4).cursor_pointer().text_size(12).text_color(t.muted)
        .hover((s) => s.bg(t.hover).text_color(t.foreground)).on_click((_e, cx) => onBack(cx)).child(tr("← task"))))
      .child(div().text_color(t.muted).font_semibold().child(heading))
      .child(div().flex_1())
      .child(div().id("detail-close").px(6).rounded(4).cursor_pointer().text_color(t.muted).hover((s) => s.bg(t.hover))
        .on_click((_e, cx) => this.select(cx, null)).child("✕")));
    return panel;
  }



  async openSession(args) {
    const r = await this.tq([...args, "--json"]);
    if (r.code !== 0 || !r.body?.terminal) notify({ title: "tq", body: r.body?.error?.message || r.stderr || tr("could not start the agent"), level: "error" });
    else goToTab(r.body.terminal);
  }

  // Answer fields: InputState cannot be created during render, so it happens after load.
  syncAnswers() {
    const open = new Set();
    for (const task of this.board?.tasks ?? []) for (const r of task.requests ?? []) if (answerable(r)) open.add(r.id);
    this.answers ??= {};
    for (const id of open) {
      if (this.answers[id]) continue;
      const st = InputState.new({ placeholder: tr("Answer to the agent") });
      st.on("submit", (_e, cx) => this.answer(cx, id));
      this.answers[id] = st;
    }
    for (const id of Object.keys(this.answers)) if (!open.has(Number(id))) delete this.answers[id];
  }

  answer(cx, id) {
    const st = this.answers?.[id];
    const text = st?.value().trim();
    if (!text) return;
    return this.act(cx, ["resolve", String(id), "--answer", text], "");
  }

  requestBox(t, task, r) {
    const sub = r.sub && task.subtasks.find((s) => s.suffix === r.sub);
    // No run after the round limit: the stage's open session is where to answer in the tab.
    const terminal = sub?.run?.status === "running" ? sub.run.terminal : sub?.session_tab ?? "";
    const color = toneColor(t, r.tone);
    const box = v_flex().p(8).gap(6).rounded(6).bg(tint(color, 0.1)).border_1().border_color(tint(color, 0.4))
      .child(div().text_size(11).text_color(color).child(r.sub ? `${r.sub} · ${kindTitle(r.kind)}` : kindTitle(r.kind)))
      .child(this.text(`req-${r.id}`, r.text, 12, t.foreground));
    const st = answerable(r) ? this.answers?.[r.id] : null;
    if (st) {
      box.child(div().id(`answer-${r.id}`).on_mouse_down("left", (_e, cx) => { cx.stop_propagation(); st.focus(); })
        .child(this.input(t, st)));
      box.child(h_flex().gap(6)
        .child(this.button(t, `answer-send-${r.id}`, tr("Reply"), "primary", (cx) => this.answer(cx, r.id)))
        .when(Boolean(terminal), (el) => el.child(this.button(t, `answer-tab-${r.id}`, tr("Reply in the tab"), "", () => goToTab(terminal)))));
      return box;
    }
    return box.child(h_flex().gap(6)
      .child(this.button(t, `resolve-${r.id}`, tr("Resolved"), "", (cx) => this.act(cx, ["resolve", String(r.id)], "")))
      .when(Boolean(terminal), (el) => el.child(this.button(t, `req-tab-${r.id}`, tr("Open agent tab"), "", () => goToTab(terminal)))));
  }

  panel(t) {
    const task = this.sel && this.task(this.sel.key);
    if (!task) return null;
    const sub = this.sel.suffix && task.subtasks.find((s) => s.suffix === this.sel.suffix);
    return sub ? this.subPanel(t, task, sub) : this.taskPanel(t, task);
  }

  taskPanel(t, task) {
    const panel = this.panelFrame(t, task.local_key !== task.key ? `${task.key} · ${task.local_key}` : task.key);
    panel.child(this.titleRow(t, task.key, task.title, ["rename", task.key]));
    panel.child(h_flex().gap(6).items_center().flex_wrap()
      .child(this.pill(task.status_title, t.muted))
      .when(!this.demo, (el) => el.child(this.projectButton(t, "move-project", task.project || "*", (cx) => this.openPicker(cx, "move", task))))
      .when(Boolean(task.ticket_status), (el) => el.child(this.pill(tr("Ticket: {0}", task.ticket_status), t.muted)))
      .when(Boolean(task.ticket_url), (el) => el.child(this.button(t, "ticket", tr("{0} ↗", task.ticket), "", () => openUrl(task.ticket_url))))
      .children(this.labelPills(t, task)));
    panel.child(h_flex().gap(6).items_center().flex_wrap()
      .child(this.button(t, "task-tags", tr("Labels") + " ▾", "", (cx) => this.openTags(cx, task.key)))
      .when(Boolean(task.tags?.length), (el) => el.child(this.tagPills(t, task, "panel"))));
    if (task.predecessors?.length) {
      panel.child(this.section(t, tr("Depends on")));
      const blocked = new Set(task.blocked_by);
      for (const key of task.predecessors) {
        const waiting = blocked.has(key);
        const status = this.task(key)?.status_title || (waiting ? tr("not closed") : tr("closed"));
        panel.child(h_flex().gap(6).items_center()
          .child(this.dot(waiting ? t.unknown : t.closable))
          .child(div().text_size(12).child(key))
          .child(div().text_size(11).text_color(t.muted).child(status)));
      }
    }
    if (this.description) {
      panel.child(this.section(t, tr("Description")));
      panel.child(TextView.markdown("description-" + task.key, this.description).selectable(true).text_size(12).text_color(t.foreground));
    }
    this.actions(t, panel, [this.taskAgentGroup(t, task)]);

    if (task.requests.length) {
      panel.child(this.section(t, tr("Waiting for me")));
      for (const r of task.requests) panel.child(this.requestBox(t, task, r));
    }

    const { rest, progress } = this.taskSummary(task);
    if (task.status !== "done" && (rest.length || !task.labels.remaining.length)) {
      panel.child(this.section(t, tr("Left before closing")));
      if (rest.length) {
        panel.child(v_flex().gap(4).children(rest.map((r) => h_flex().gap(6).items_start()
          .child(div().pt(6).child(this.dot(t.muted)))
          .child(div().flex_1().min_w(0).child(this.text(`rest-${r}`, r, 12, t.foreground))))));
      } else {
        panel.child(div().text_size(12).text_color(task.labels.closable ? t.closable : t.muted)
          .child(task.labels.closable ? tr("Nothing — ready to close") : tr("No subtasks or items")));
      }
    }

    if (task.subtasks.length) {
      panel.child(this.section(t, tr("Subtasks")));
      for (const s of task.subtasks) {
        const st = s.state;
        panel.child(v_flex().id(`row-${s.suffix}`).p(8).gap(4).rounded(6).bg(t.background).border_1().border_color(t.border)
          .cursor_pointer().hover((x) => x.border_color(t.input))
          .on_click((_e, cx) => { cx.stop_propagation(); this.select(cx, { key: task.key, suffix: s.suffix }); })
          .child(h_flex().gap(6).items_center()
            .child(this.chip(t, s.suffix))
            .child(div().flex_1().min_w(0).text_size(12).truncate().child(s.title))
            .child(this.pill(stageName(s.stage), t.accent)))
          .child(h_flex().gap(6).items_start()
            .child(div().pt(4).child(this.dot(t[st.tone] ?? t.muted)))
            .child(div().flex_1().min_w(0).text_size(11).text_color(t.muted).whitespace_normal().child(st.text))));
      }
    }

    if (task.checklist.length) {
      panel.child(this.section(t, tr("Checklist") + (progress ? " · " + progress : "")));
      for (const c of task.checklist) {
        const promoted = Boolean(c.promoted_to);
        const key = `${task.key}:check-${c.n}`;
        const busy = this.busy.has(key);
        panel.child(h_flex().id(`check-${c.n}`).gap(8).items_start().px(4).py(2).rounded(4)
          .when(!promoted && !busy && task.status !== "done", (el) => el.cursor_pointer().hover((s) => s.bg(t.hover))
            .on_click((_e, cx) => this.working(cx, key, this.act(cx, ["check", c.done ? "undo" : "done", task.key, String(c.n)], ""))))
          .child(busy ? div().w(14).flex_none().text_size(12).text_color(t.muted).frames(SPINNER, 80)
            : div().size(14).flex_none().rounded(3).border_1().border_color(c.done ? t.closable : t.input).bg(c.done ? t.closable : t.background)
              .flex().items_center().justify_center().text_size(10).text_color(t.background).child(c.done ? "✓" : ""))
          .child(div().flex_1().min_w(0).text_size(12).whitespace_normal().text_color(c.done || promoted ? t.muted : t.foreground)
            .child(promoted ? `${c.text} → ${c.promoted_to}` : c.text)));
      }
    }

    this.actions(t, panel, [
      task.dir && { title: tr("Task folder"), note: tildePath(task.dir), buttons: [
        this.button(t, "dir-open", tr("Open"), "", () => openUrl(task.dir)),
        this.button(t, "dir-rm", tr("Remove folder"), "danger", (cx) => this.act(cx, ["dir", "rm", task.key], tr("Remove folder {0}", task.key)))] },
      { title: tr("Task"), buttons: this.taskActions(t, task), note:
        [startBlockReason(task), task.pause_reason && tr("Paused: {0}", task.pause_reason)].filter(Boolean).join(" · ") },
    ]);
    if (this.bulk?.key === task.key) panel.child(this.bulkRow(t, task.key));
    return panel;
  }

  taskActions(t, task) {
    const close = (kind) => this.button(t, "act-close", tr("Close"), kind, (cx) => this.act(cx, ["close", task.key], tr("Close {0}", task.key)));
    const edit = this.button(t, "act-edit", tr("Edit"), "", () => this.exportDoc(task.key));
    switch (task.status) {
      case "backlog":
        return [!startBlocked(task) && this.button(t, "act-start", tr("Start"), "primary", (cx) => this.act(cx, ["start", task.key], "")), close(""), edit];
      case "in_progress":
        return [close(task.labels.closable ? "primary" : ""), task.labels.paused
          ? this.button(t, "act-unpause", tr("Unpause"), "", (cx) => this.act(cx, ["unpause", task.key], ""))
          : this.button(t, "act-pause", tr("Pause 3 days"), "", (cx) => this.act(cx, ["pause", task.key, "--until", PAUSE_DEFAULT], "")), edit];
      case "done":
        return [this.button(t, "act-reopen", tr("Reopen"), "", (cx) => this.act(cx, ["reopen", task.key], "")), edit];
    }
    return [edit];
  }

  subPanel(t, task, s) {
    const ref = `${task.key}/${s.suffix}`;
    const st = s.state;
    const route = this.board.routes[s.route] ?? [];
    const cur = route.findIndex((x) => x.name === s.stage);
    const panel = this.panelFrame(t, ref, (cx) => this.select(cx, { key: task.key }));
    panel.child(this.titleRow(t, ref, s.title, ["sub", "update", ref, "--title"]));
    panel.child(h_flex().gap(6).items_center()
      .child(this.dot(t[st.tone] ?? t.muted))
      .child(div().flex_1().min_w(0).text_size(12).text_color(s.needs_me ? toneColor(t, s.tone) : t.muted).whitespace_normal().child(breakable(st.text)))
      .child(div().text_size(11).text_color(t.dim).child(tr("route {0}", s.route))));
    const active = s.status === "active" && task.status !== "done";
    const r = s.run;
    const agentLive = r && r.status === "running";
    const ready = active && s.handler === "agent" && s.phase === "ready";
    const signal = active && s.until === "signal" && { title: tr("Event"),
      note: tr("Waits for the event {0} from the signals adapter; by hand or from a script: tq signal {1} {0}", s.signal, ref),
      buttons: [this.button(t, "act-signal", tr("Event {0} happened", s.signal), "primary",
        (cx) => this.act(cx, ["signal", ref, s.signal], tr("{0}: event {1}", ref, s.signal)))] };
    this.actions(t, panel, [this.subAgentGroup(t, ref, s, active && agentLive, ready), signal]);

    const reqs = task.requests.filter((r) => r.sub === s.suffix);
    if (reqs.length) {
      panel.child(this.section(t, tr("Waiting for me")));
      for (const r of reqs) panel.child(this.requestBox(t, task, r));
    }

    if (s.note) {
      panel.child(this.section(t, tr("What was decided")));
      panel.child(this.text("sub-note", s.note, 12, t.foreground));
    }

    panel.child(this.section(t, tr("Stages")));
    const reason = active && cur === 0 && startBlockReason(task);
    if (reason) panel.child(div().text_size(12).text_color(t.blocked).whitespace_normal().child(reason));
    const pending = !reason && this.pendingStage?.ref === ref ? this.pendingStage.stage : null;
    panel.child(v_flex().gap(2).children(route.flatMap((stage, i) => {
      const skipped = s.skipped.includes(stage.name);
      const passed = i < cur || s.status === "done";
      const here = i === cur && s.status !== "done";
      const chosen = pending === stage.name;
      const mark = here ? "●" : passed && !skipped ? "✓" : "○";
      const color = here ? t.accent : passed ? t.closable : t.dim;
      const row = h_flex().id(`stage-${stage.name}`).gap(8).items_center().px(6).h(26).rounded(5)
        .bg(here ? tint(t.accent, 0.12) : chosen ? t.selected : t.chrome)
        .when(active && !here && !reason, (el) => el.cursor_pointer().hover((x) => x.bg(t.hover))
          .on_click((_e, cx) => { cx.stop_propagation(); this.pendingStage = chosen ? null : { ref, stage: stage.name }; cx.notify(); }))
        .child(div().w(12).text_size(11).text_color(color).child(mark))
        .child(div().flex_1().text_size(12).text_color(skipped ? t.dim : here ? t.foreground : t.muted).child(stageName(stage.name) + (skipped ? ` · ${tr("skipped")}` : "")))
        .child(div().text_size(11).text_color(t.dim).child(tr(HANDLER[stage.handler] ?? "")));
      if (!chosen) return [row];
      return [row, h_flex().gap(8).items_center().px(6).py(4)
        .child(div().flex_1().text_size(12).child(tr("Move to {0}?", stageName(stage.name))))
        .child(this.button(t, "stage-no", tr("Cancel"), "", (cx) => { this.pendingStage = null; cx.notify(); }))
        .child(this.button(t, "stage-yes", tr("Move"), "primary", (cx) =>
          this.act(cx, ["move", ref, stage.name], `${ref} → ${stageName(stage.name)}`, () => { this.pendingStage = null; })))];
    })));

    if (s.deps.length) {
      panel.child(this.section(t, tr("Depends on")));
      for (const d of s.deps) {
        panel.child(h_flex().gap(6).items_center()
          .child(this.dot(d.satisfied ? t.closable : t.unknown))
          .child(div().text_size(12).child(tr("{0} until {1}", d.on, stageName(d.until))))
          .child(div().text_size(11).text_color(t.dim).child(d.satisfied ? tr("ready") : tr("waiting"))));
      }
    }

    // A route without code has no PRs: the section would only say "none yet".
    if (s.with_code || s.prs.length) {
      panel.child(this.section(t, "PR"));
      if (s.prs.length) {
        for (const p of s.prs) {
          panel.child(v_flex().id(`pr-${p.repo}-${p.number}`).p(8).gap(2).rounded(6).bg(t.background).border_1().border_color(t.border)
            .when(Boolean(p.url), (el) => el.cursor_pointer().hover((x) => x.border_color(t.accent))
              .on_click((_e, cx) => { cx.stop_propagation(); openUrl(p.url); }))
            .child(h_flex().gap(6).items_center()
              .child(div().text_size(12).font_semibold().text_color(t.accent).child(`${p.repo} #${p.number} ↗`))
              .child(div().flex_1())
              .child(this.pill(tr(p.state === "merged" ? "merged" : p.state === "declined" ? "declined" : "open"), p.state === "merged" ? t.closable : t.muted)))
            .child(div().text_size(11).text_color(p.ci === "failed" ? t.blocked : t.muted)
              .child(tr("CI: {0} · comments: {1}", p.ci, p.open_threads))));
        }
      } else {
        panel.child(div().text_size(12).text_color(t.dim).child(tr("None yet — they appear when the watcher finds them or someone links them")));
      }
    }

    if (s.worktrees?.length) panel.child(this.code(t, ref, s));

    const checkAt = route.findIndex((x) => x.requires === "check");
    if (checkAt >= 0 && s.status === "active" && cur <= checkAt) panel.child(this.check(t, ref, s));
    this.actions(t, panel, [{ title: tr("Subtask"), buttons: [
      active && !reason && s.next && this.button(t, "act-next", tr("Next: {0}", stageName(s.next)), "primary",
        (cx) => this.act(cx, ["move", ref, s.next], `${ref} → ${stageName(s.next)}`)),
      active && this.button(t, "act-cancel", tr("Cancel subtask"), "danger", (cx) => this.act(cx, ["sub", "cancel", ref], ""))] }]);
    return panel;
  }

  // The task session: open or start it; closing also cleans up after closed subtasks, active ones are not touched.
  taskAgentGroup(t, task) {
    if (task.status === "done" && !task.session_tab && !task.agents_left_open) return null;
    const left = task.subtasks.filter((s) => s.left_open).map((s) => s.suffix);
    const note = [
      !task.session_tab && task.status !== "done" ? tr("{0}: gather context, discuss the solution, create subtasks", this.board?.profiles?.[task.profile]?.agent_name ?? tr("Agent")) : "",
      task.session_tab ? tr("Closes the task session together with its workspace") : "",
      left.length ? tr("Cleans up after closed subtasks {0}: agents and worktrees, the branches stay; anything unsaved is left alone", left.join(", ")) : "",
    ].filter(Boolean).join(". ");
    return { title: tr("Agent"), note, buttons: [
      task.status !== "done" && this.agentButton(t, task.session_tab, () => this.openSession(["session", task.key])),
      (task.session_tab || task.agents_left_open) && this.button(t, "task-agent-stop", tr("Close agent"), "danger", (cx) => this.act(cx, ["stop", task.key], tr("Agents of {0} closed", task.key)))] };
  }

  subAgentGroup(t, ref, s, live, ready) {
    const run = (...flags) => (cx) => this.act(cx, ["run", ref, ...flags], tr("Agent {0}", ref));
    const r = s.run;
    const buttons = [];
    let state = "";
    if (live) {
      state = tr("working · stage {0} · {1}", stageName(r.stage), tr(r.mode === "background" ? "in background" : "in a tab"));
      buttons.push(r.terminal && this.agentButton(t, r.terminal));
    } else if (ready && s.session_tab) {
      state = tr("The agent session is open, but tq is not driving it now");
      buttons.push(this.button(t, "agent-attach", tr("Continue in the open session"), "primary", run("--attach")),
        this.button(t, "agent-new", tr("New session"), "", run("--new")), this.agentButton(t, s.session_tab));
    } else if (ready) {
      state = tr("The stage agent has not been started yet");
      buttons.push(this.agentButton(t, "", run(), "primary"));
    }
    const tabs = s.agent_tabs ?? [];
    const trees = s.status !== "active" ? s.worktrees ?? [] : [];
    if (tabs.length || s.left_open) {
      // Before closing you may need to ask the agent what it left in the worktree.
      const shown = new Set([live ? r.terminal : "", s.session_tab].filter(Boolean));
      const other = tabs.filter((x) => !shown.has(x));
      buttons.push(...other.map((x, i) => this.button(t, `agent-goto-${i}`, other.length > 1 ? tr("Tab {0}", i + 1) : tr("Open agent tab"), "", () => goToTab(x))),
        this.button(t, "agent-stop", tabs.length ? tr("Close agent") : tr("Delete worktree"), "danger", (cx) => this.act(cx, ["sub", "stop", ref], tr("Agent {0} closed", ref))));
    }
    const note = [state,
      tabs.length && live ? tr("Stops the agent's work") : "",
      tabs.length && !live ? tr(s.worktrees?.length ? "Agents are working in the worktree: {0}" : "Agent tabs are open: {0}", tabs.join(", ")) : "",
      trees.length === 1 ? tr("worktree {0} will be removed, the branch stays; if anything in it is unsaved, it will not be removed", tildePath(trees[0])) : "",
      trees.length > 1 ? tr("worktrees {0} will be removed, the branches stay; if anything in any of them is unsaved, none will be removed", trees.map(tildePath).join(", ")) : "",
    ].filter(Boolean).join(". ");
    return { title: tr("Agent"), note, buttons };
  }

  code(t, ref, s) {
    const ide = this.board.editor;
    return v_flex().gap(4)
      .child(this.section(t, tr("Code")))
      .children(s.worktrees.map((w, i) => h_flex().gap(8).items_center()
        .child(div().flex_1().min_w(0).text_size(12).text_color(t.muted).whitespace_normal().child(tildePath(w)))
        .child(this.button(t, `open-ide-${i}`, ide ? tr("Open in {0}", ide) : tr("Open in IDE"), "", () => this.openInIde([ref, w])))));
  }

  // "What to check after release" is shown until observation is reached and while it runs.
  check(t, ref, s) {
    const box = v_flex().gap(8);
    const checks = this.board.checks ?? {};
    const current = s.check_template ? checks[s.check_template]?.title ?? s.check_template : s.check_text ? tr("custom text") : tr("not set");
    // Custom text is checked by the agent; "you" only when the template says so.
    const byMe = checks[s.check_template]?.by === "me";
    box.child(h_flex().pt(8).gap(8).items_center()
      .child(div().text_size(11).font_semibold().text_color(t.dim).child(tr("WHAT TO CHECK AFTER RELEASE")))
      .child(div().flex_1())
      .when(Boolean(s.check_text), (el) => el.child(this.pill(tr(byMe ? "checked by you" : "checked by agent"), byMe ? t.idle : t.accent))));

    if (this.editing?.ref === ref) {
      const field = div().id("check-edit").on_mouse_down("left", (_e, cx) => { cx.stop_propagation(); this.obsEdit.focus(); })
        .child(Textarea.new(this.obsEdit).px(8).py(6).rounded(6).border(1).border_color(t.input).bg(t.background).text_size(12).text_color(t.foreground));
      box.child(field).child(h_flex().gap(8).justify_end()
        .child(this.button(t, "check-cancel", tr("Cancel"), "", (cx) => { this.editing = null; this.handle.focus(); cx.notify(); }))
        .child(this.button(t, "check-save", tr("Save"), "primary", (cx) => {
          const edit = this.editing;
          if (!edit || edit.sent) return;
          edit.sent = true;
          const text = this.obsEdit.value();
          return this.act(cx, ["sub", "update", ref, "--check-text", text], tr("Check {0}", ref), result =>
            this.finishEdit("editing", edit, text, result, this.obsEdit));
        })));
      return box;
    }

    box.child(s.check_text ? this.text("check-text", s.check_text, 12, t.foreground) : div().text_size(12).text_color(t.unknown).child(tr("Not set — the observation agent has nothing to check")));
    const picking = this.picking === ref;
    box.child(h_flex().gap(8).items_center().flex_wrap()
      .child(h_flex().id("check-pick").px(8).h(26).items_center().gap(6).rounded(6).border_1().border_color(picking ? t.accent : t.border)
        .bg(t.surface).cursor_pointer().hover((x) => x.border_color(t.input))
        .on_click((_e, cx) => { cx.stop_propagation(); this.picking = picking ? null : ref; cx.notify(); })
        .child(div().text_size(12).text_color(t.muted).child(tr("Template:")))
        .child(div().text_size(12).child(current))
        .child(div().text_size(10).text_color(t.dim).child(picking ? "▲" : "▼")))
      .child(this.button(t, "check-edit-btn", tr("Edit"), "", (cx) => {
        this.editing = this.beginEdit("check", ref, this.obsEdit, s.check_text ?? "");
        this.picking = null;
        cx.notify();
      })));
    if (picking) {
      box.child(v_flex().gap(4).children(Object.entries(checks).map(([name, c]) =>
        v_flex().id(`check-${name}`).p(8).gap(2).rounded(6).bg(t.background).border_1()
          .border_color(name === s.check_template ? t.accent : t.border).cursor_pointer().hover((x) => x.border_color(t.accent))
          .on_click((_e, cx) => { cx.stop_propagation(); this.picking = null; this.act(cx, ["sub", "update", ref, "--check-template", name], tr("Check {0}", ref)); })
          .child(h_flex().gap(6).items_center()
            .child(div().text_size(12).font_semibold().child(c.title || name))
            .child(div().text_size(11).text_color(t.dim).child(`· ${tr(c.by === "me" ? "checked by you" : "agent")}`)))
          .child(div().text_size(11).text_color(t.muted).child(c.text.trim())))));
    }
    return box;
  }

  startAskView(t) {
    const { ref, stage } = this.startAsk;
    const close = (cx) => { this.startAsk = null; cx.notify(); };
    return this.dialog(t, "start-ask", 420, close, [
      div().text_size(15).font_semibold().child(tr("Start the agent for {0}?", ref)),
      div().text_size(12).text_color(t.muted).child(tr("Stage {0}: tq will create a worktree, assemble the brief and open the agent tab in Herdr app.", stageName(stage))),
      h_flex().gap(8).justify_end()
        .child(this.button(t, "start-no", tr("Not now"), "", close))
        .child(this.button(t, "start-yes", tr("Run"), "primary", (cx) =>
          this.act(cx, ["run", ref], tr("Agent {0}", ref), () => { if (this.startAsk?.ref === ref) this.startAsk = null; }))),
    ]);
  }

  modalView(t) {
    const m = this.modal;
    const items = m.violations.map(explain);
    const hints = [...new Set(items.map((x) => x.hint).filter(Boolean))];
    const close = (cx) => { this.closeModal(); cx.notify(); };
    return this.dialog(t, "modal", 460, close, [
      div().flex_none().text_size(15).font_semibold().child(m.title || tr("Action against a rule")),
      // Closing a task lists every open subtask: the list scrolls so the reason field and buttons stay on screen.
      v_flex().id("modal-items").min_h(0).gap(6).overflow_y_scrollbar().children(items.map((x) => h_flex().gap(8).items_start()
        .child(div().pt(6).child(this.dot(t.blocked)))
        .child(div().flex_1().min_w(0).child(this.text(`what-${x.what}`, x.what, 13, t.foreground))))),
      div().flex_none().w_full().text_size(12).text_color(t.muted).whitespace_normal().child([...hints, tr("If you are doing this deliberately, write why — it goes into the task history.")].join(" ")),
      div().id("reason-field").flex_none().on_mouse_down("left", (_e, cx) => { cx.stop_propagation(); this.reason.focus(); }).child(this.input(t, this.reason)),
      h_flex().flex_none().gap(8).justify_end()
        .child(this.button(t, "modal-cancel", tr("Cancel"), "", close))
        .child(this.button(t, "modal-ok", okLabel(m.args), "primary", (cx) => this.confirmModal(cx))),
    ]);
  }

  // Dialog over the board: a click outside closes it, clicks inside do not reach the board.
  dialog(t, id, width, onClose, children) {
    return div().id(`${id}-backdrop`).absolute().left(0).top(0).size_full().flex().items_center().justify_center().p(24).bg("#00000066")
      .on_click((_e, cx) => { cx.stop_propagation(); onClose(cx); })
      .child(v_flex().id(id).w(width).max_h_full().p(20).gap(12).rounded(12).bg(t.popover).border_1().border_color(t.border).shadow_lg()
        .on_click((_e, cx) => cx.stop_propagation())
        .on_mouse_down("left", (_e, cx) => cx.stop_propagation())
        .children(children));
  }

  input(t, state) {
    return Input.new(state).h(32).px(10).items_center().rounded(6).border(1).border_color(t.input).bg(t.background).text_color(t.foreground);
  }
}
