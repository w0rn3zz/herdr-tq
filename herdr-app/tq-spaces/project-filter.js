import { home, readTextFile, writeTextFile, watchFolder } from "herdr";

const encode = (project, selectedAt) => JSON.stringify({ project, selectedAt }) + "\n";

export class ProjectFilter {
  constructor(cx, apply) {
    this.dir = `${home()}/.config/tq`;
    this.file = `${this.dir}/project-filter.json`;
    this.apply = apply;
    this.revision = 0;
    cx.spawn(cx => this.watch(cx));
  }

  async watch(cx) {
    let changed = true;
    while (!this.closed) {
      try {
        this.pending = watchFolder(this.dir);
        if (changed) cx.spawn(cx => this.read(cx));
        const paths = await this.pending;
        if (!paths.length) return;
        changed = paths.includes(this.file) || paths.includes(this.dir);
      } catch {
        if (changed) await this.read(cx);
        await cx.sleep(5000);
        changed = true;
      }
    }
  }

  close() {
    this.closed = true;
    this.pending?.cancel();
  }

  async read(cx) {
    if (this.writing || this.closed) return;
    const revision = ++this.revision;
    try {
      let text = await readTextFile(this.file);
      if (text === null) {
        const legacy = JSON.parse(await readTextFile(`${this.dir}/board-ui.json`) ?? "{}");
        if (revision !== this.revision || this.closed) return;
        text = encode(typeof legacy.project === "string" ? legacy.project : "");
        // Both mods may start together. Only the first creator chooses the initial value.
        try { await writeTextFile(this.file, text, null); }
        catch { text = await readTextFile(this.file); }
      }
      const { project: key, selectedAt } = JSON.parse(text) ?? {};
      if (!this.closed && revision === this.revision && typeof key === "string") {
        this.ready = true;
        this.lastSelection = Number.isFinite(selectedAt) ? selectedAt : 0;
        this.apply(key, cx);
      }
    } catch { /* Keep the last selection through incomplete or unreadable files. */ }
  }

  save(key, cx) {
    this.revision++;
    // Order clicks before asynchronous reads and writes can reorder their completion.
    const clock = globalThis.performance;
    const now = clock?.timeOrigin ? clock.timeOrigin + clock.now() : Date.now();
    this.next = { key, selectedAt: Math.max(now, (this.lastSelection ?? 0) + 0.001) };
    if (this.writing) return;
    this.writing = true;
    cx.spawn(async cx => {
      try {
        let previous = await readTextFile(this.file);
        while (this.next) {
          const choice = this.next;
          let saved;
          try { saved = JSON.parse(previous); } catch { /* Replace invalid JSON on explicit selection. */ }
          const text = encode(choice.key, choice.selectedAt);
          if (saved?.selectedAt > choice.selectedAt || previous === text) break;
          try {
            await writeTextFile(this.file, text, previous);
            if (choice === this.next) break;
            previous = text;
          } catch {
            const current = await readTextFile(this.file);
            if (current === previous && choice === this.next) break;
            previous = current;
          }
        }
      } catch { /* The configuration directory may be unavailable. */ }
      finally {
        this.next = undefined;
        this.writing = false;
        await this.read(cx);
      }
    });
  }
}
