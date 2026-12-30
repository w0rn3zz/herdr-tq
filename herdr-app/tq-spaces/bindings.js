import { exec, home, readTextFile } from "herdr";

function indexTasks(tasks) {
  const bySpace = new Map();
  for (const task of tasks) {
    const { key, project = "" } = task;
    if (task.session_space) bySpace.set(task.session_space, { key, project, role: "planner" });
    for (const sub of task.subtasks ?? []) {
      if (sub.space) bySpace.set(sub.space, { key, project, role: "subtask", suffix: sub.suffix });
    }
  }
  return bySpace;
}

export class TaskBindings {
  constructor() {
    this.bySpace = new Map();
    this.dataDir = `${home()}/.local/share/tq`;
    this.nextLoad = 0;
  }

  refresh(cx) {
    if (this.loading) return;
    this.loading = true;
    cx.spawn(async cx => {
      try {
        // Read before the snapshot so a concurrent write triggers another load.
        const marker = await readTextFile(`${this.dataDir}/changed`).catch(() => null);
        if (marker === this.marker && Date.now() < this.nextLoad) return;
        const saved = await readTextFile(`${home()}/.config/tq/bin`).catch(() => null);
        const bin = saved?.trim() || `${home()}/.local/bin/tq`;
        const result = await exec(bin, ["board", "--all"], { timeout: 15000 });
        if (result.code !== 0) return;
        const board = JSON.parse(result.stdout);
        this.bySpace = indexTasks(board.tasks);
        this.marker = board.data_dir === this.dataDir ? marker : undefined;
        this.dataDir = board.data_dir || this.dataDir;
        this.nextLoad = Date.now() + 60000;
        cx.notify();
      } catch {
        // Keep the last complete snapshot when tq is temporarily unavailable.
      } finally {
        this.loading = false;
      }
    });
  }
}
