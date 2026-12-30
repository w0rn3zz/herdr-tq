import { home, readTextFile, writeTextFile, watchFolder } from "herdr";

const encode = project => JSON.stringify({ project }) + "\n";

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
      const key = JSON.parse(text)?.project;
      if (!this.closed && revision === this.revision && typeof key === "string") this.apply(key, cx);
    } catch { /* Keep the last selection through incomplete or unreadable files. */ }
  }

  save(key, cx) {
    this.revision++;
    this.next = key;
    if (this.writing) return;
    this.writing = true;
    cx.spawn(async cx => {
      try {
        while (this.next !== undefined) {
          const previous = await readTextFile(this.file);
          const text = encode(this.next);
          this.next = undefined;
          if (previous !== text) {
            try { await writeTextFile(this.file, text, previous); }
            catch { if (this.next === undefined) break; }
          }
        }
      } catch { /* The configuration directory may be unavailable. */ }
      finally {
        this.writing = false;
        await this.read(cx);
      }
    });
  }
}
