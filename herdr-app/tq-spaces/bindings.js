import { exec, home, readTextFile, spaces } from "herdr";

function indexSpaces(tasks, projects, orchestratorTitle = "Orchestrator") {
  const bySpace = new Map();
  let launching = false;
  for (const task of tasks) {
    const { key, title, project = "" } = task;
    if (task.session_space) bySpace.set(task.session_space, { key, title, project, role: "planner" });
    for (const sub of task.subtasks ?? []) {
      // Herdr can show a new Space before bindRun commits its ID and terminal together.
      const run = sub.run;
      if (run?.mode === "tab" && run.status === "running" && !run.terminal) launching = true;
      if (sub.space) bySpace.set(sub.space, { key, title, project, role: "subtask", suffix: sub.suffix });
    }
  }
  for (const p of projects) {
    if (p.session_space) bySpace.set(p.session_space, {
      project: p.key, role: "orchestrator", title: p.name + " · " + orchestratorTitle,
    });
  }
  return { bySpace, launching };
}

export class TaskBindings {
  constructor() {
    this.bySpace = new Map();
    this.checkedSpaces = new Set();
    this.projects = [];
    this.titles = {};
    this.project = "";
    this.dataDir = `${home()}/.local/share/tq`;
    this.nextLoad = 0;
  }

  currentProject() {
    return this.project === "*" || this.projects.some(p => p.key === this.project) ? this.project : "";
  }

  counts(spaces) {
    if (this.members?.size === spaces.length &&
        spaces.every(s => this.members.get(s.id) === (this.bySpace.get(s.id)?.project || "*"))) return this.totals;
    this.members = new Map();
    this.totals = new Map([["", spaces.length]]);
    for (const space of spaces) {
      const key = this.bySpace.get(space.id)?.project || "*";
      this.members.set(space.id, key);
      this.totals.set(key, (this.totals.get(key) ?? 0) + 1);
    }
    return this.totals;
  }

  covers(open) {
    return open.every(s => this.checkedSpaces.has(s.id));
  }

  async tq(args, timeout) {
    const saved = await readTextFile(`${home()}/.config/tq/bin`).catch(() => null);
    return exec(saved?.trim() || `${home()}/.local/bin/tq`, args, { timeout });
  }

  refresh(cx) {
    if (this.loading) return;
    // A Space that appears during the request needs its own snapshot before Git can reorder it.
    const open = spaces();
    const hasNewSpaces = !this.covers(open);
    const ids = open.map(s => s.id);
    this.loading = true;
    cx.spawn(async cx => {
      try {
        // Read before the snapshot so a concurrent write triggers another load.
        const marker = await readTextFile(`${this.dataDir}/changed`).catch(() => null);
        if (!hasNewSpaces && marker === this.marker && Date.now() < this.nextLoad) return;
        const result = await this.tq(["board", "--all"], 15000);
        if (result.code !== 0) return;
        const board = JSON.parse(result.stdout);
        const allProjects = board.projects ?? [];
        const { bySpace, launching } = indexSpaces(board.tasks, allProjects, board.orchestrator_title);
        const projects = allProjects.filter(p => !p.archived);
        const signature = JSON.stringify([[...bySpace], launching, projects, board.project_titles, board.planner_title, board.orchestrator_title]);
        this.marker = board.data_dir === this.dataDir ? marker : undefined;
        this.dataDir = board.data_dir || this.dataDir;
        this.nextLoad = launching ? 0 : Date.now() + 60000;
        this.checkedSpaces = new Set(ids);
        if (!hasNewSpaces && signature === this.signature) return;
        this.signature = signature;
        this.bySpace = bySpace;
        this.launching = launching;
        this.projects = projects;
        this.orchestratorTitle = board.orchestrator_title ?? "Orchestrator";
        this.plannerTitle = board.planner_title ?? "Planner";
        this.titles = board.project_titles ?? {};
        cx.notify();
      } catch {
        // Keep the last complete snapshot when tq is temporarily unavailable.
      } finally {
        this.loading = false;
      }
    });
  }
}
