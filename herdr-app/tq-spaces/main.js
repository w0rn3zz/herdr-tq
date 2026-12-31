import { ProjectFilter } from "./project-filter.js";
import { View, div, image, svg } from "gpui-kit";
import { h_flex, v_flex, ScrollHandle } from "gpui-base";
import { checking, exec, home, keys, layout, machines, notify, run, spaces, theme, window } from "herdr";
import { SpaceList } from "./spaces.js";

function formatShortcut(keys, mac) {
  const labels = mac
    ? { control: "⌃", alt: "⌥", shift: "⇧", platform: "⌘", function: "Fn" }
    : { control: "Ctrl", alt: "Alt", shift: "⇧", platform: "Super", function: "Fn" };
  const modifier = new Map([
    ["ctrl", "control"], ["alt", "alt"], ["shift", "shift"], ["fn", "function"],
    ["cmd", "platform"], ["super", "platform"], ["win", "platform"],
    ["secondary", mac ? "platform" : "control"],
  ]);
  const keyLabels = new Map([...Object.entries(labels), ["escape", "Esc"], ["pageup", "Page Up"], ["pagedown", "Page Down"]]);
  const lowerAscii = text => text.replace(/[A-Z]/g, letter => letter.toLowerCase());

  return (keys ?? "").split(/\p{White_Space}+/u).filter(Boolean).map(stroke => {
    const parts = stroke.split("-");
    const held = new Set();
    let key;
    for (let i = 0; i < parts.length; i++) {
      const part = parts[i];
      const lower = lowerAscii(part);
      const mod = modifier.get(lower);
      if (mod) {
        held.add(mod);
      } else if (i === parts.length - 1) {
        if (/^[A-Z]$/.test(part)) held.add("shift");
        key = lower;
      } else if (parts[i + 1] === "" && stroke.endsWith("-")) {
        key = "-";
        break;
      } else if (parts[i + 1].length > 1 && parts[i + 1].startsWith(">")) {
        key = part;
        i++;
      } else {
        return stroke;
      }
    }
    // A modifier-only stroke presses the first held key in GPUI's priority order.
    if (key === undefined) {
      key = ["shift", "control", "alt", "platform", "function"].find(mod => held.has(mod));
      if (key === undefined) return stroke;
      held.delete(key);
    }
    const first = [...key][0] ?? "";
    const label = keyLabels.get(key) ?? first.toUpperCase() + key.slice(first.length);
    return [...Object.keys(labels).filter(mod => held.has(mod)).map(mod => labels[mod]), label].join(mac ? "" : " ");
  }).join(", ");
}

function icon(name, size) {
  return svg(`mods/workspace-chrome/${name}.svg`).size(size).flex_none();
}

function sidebar(node) {
  if (node?.id === "sidebar") return node;
  for (const child of node?.children ?? []) {
    const found = sidebar(child);
    if (found) return found;
  }
}

export default class TQSpaces extends View {
  init(_props, cx) {
    this.spaces = new SpaceList(cx, !checking());
    this.scroll = ScrollHandle.new();
    if (!checking()) {
      this.projectFilter = new ProjectFilter(cx, (key, cx) => {
        if (this.spaces.bindings.project === key) return;
        this.spaces.bindings.project = key;
        this.spaces.pressed = this.spaces.over = null;
        cx.notify();
      });
    }
  }

  close() {
    this.projectFilter?.close();
  }

  openGlobal(cx) {
    if (this.opening) return;
    const id = this.spaces.globalID;
    if (spaces().some(s => s.id === id)) return run("space.select", { id });
    if (!machines().some(m => m.name === null && m.layout === "ready")) return;
    this.opening = true;
    cx.notify();
    cx.spawn(async cx => {
      try {
        const ask = async args => {
          const result = await exec("herdr-app", args);
          if (result.code !== 0) throw new Error(result.stderr || result.stdout);
          return JSON.parse(result.stdout);
        };
        // The view can lag behind a previous creation or a restored layout.
        if (id && (await ask(["ls"])).spaces.some(s => s.id === id)) {
          run("space.select", { id });
          return;
        }
        // run("space.new") returns no ID. Only the command response identifies our space.
        const { space } = await ask(["do", "space.new", "--name", "TQ", "--folder", home()]);
        if (typeof space !== "string" || !space) throw new Error("space.new");
        this.spaces.globalID = space;
        localStorage.setItem("tq.globalSpace", space);
      } catch (error) {
        notify({ title: "TQ", body: String(error.message), level: "error" });
      } finally {
        this.opening = false;
        cx.notify();
      }
    });
  }

  globalRow(t, narrow, space) {
    return h_flex().id("tq-global").flex_none().h(28).mx(narrow ? 0 : 8).mt(4).px(narrow ? 0 : 8)
      .items_center().rounded(6).cursor_pointer().font_medium().text_color(t.foreground)
      .when(narrow, el => el.justify_center())
      .when(Boolean(space?.active), el => el.bg(t.selected))
      .hover(s => s.bg(t.hover))
      .on_mouse_down("left", (_e, cx) => cx.stop_propagation())
      .on_click((_e, cx) => this.openGlobal(cx))
      .when(Boolean(space), el => el.on_mouse_down("right", () => this.spaces.menu(space)))
      .child(this.opening ? "TQ …" : "TQ");
  }

  pickProject(key, cx) {
    this.choosing = false;
    if (this.spaces.bindings.project !== key) {
      this.spaces.bindings.project = key;
      this.projectFilter.save(key, cx);
    }
    cx.notify();
  }

  projectPicker(t, narrow, spaces) {
    const bindings = this.spaces.bindings;
    const active = bindings.currentProject();
    const counts = bindings.counts(spaces);
    const all = { key: "", name: bindings.titles[""] ?? "All projects" };
    const none = { key: "*", name: bindings.titles["*"] ?? "No project" };
    const current = active === "*" ? none : bindings.projects.find(p => p.key === active) ?? all;
    const item = (p, header) => {
      const count = counts.get(p.key) ?? 0;
      return h_flex().id(header ? "project-filter" : "project-option-" + p.key)
        .flex_none().h(28).px(narrow ? 2 : 8).gap(5).items_center().rounded(6).cursor_pointer()
        .text_size(12).text_color(t.foreground).tooltip(p.name + " · " + count)
        .bg(header || active === p.key ? t.selected : t.chrome).hover(s => s.bg(t.hover))
        .on_mouse_down("left", (_e, cx) => cx.stop_propagation())
        .on_click((_e, cx) => {
          if (!header) return this.pickProject(p.key, cx);
          this.choosing = !this.choosing;
          cx.notify();
        })
        .when(!narrow, el => el.child(div().flex_1().min_w(0).truncate().child(p.name)))
        .when(narrow, el => el.justify_center().child(p.key === "*" ? "∅" : p.key ? [...p.name][0] : "∞"))
        .child(div().text_color(t.dim).child(String(count)))
        .when(header && !narrow, el => el.child(icon(this.choosing ? "chevron-right" : "chevron-down", 12)));
    };
    return v_flex().flex_none().px(narrow ? 0 : 8).mt(4).child(item(current, true))
      .when(this.choosing, el => el.child(v_flex().id("project-options").max_h(180).overflow_y_scrollbar()
        .children([all, none, ...bindings.projects].map(p => item(p, false)))));
  }

  button(t, id, glyph, label, action) {
    return h_flex().id(id).size(26).flex_none().items_center().justify_center().rounded(7)
      .text_color(t.dim).hover(s => s.bg(t.hover).text_color(t.foreground)).cursor_pointer().tooltip(label)
      .on_mouse_down("left", (_e, cx) => cx.stop_propagation()).on_click(action).child(icon(glyph, 15));
  }

  search(t, mac, width) {
    const hint = formatShortcut(keys().find(k => k.section === "global" && k.action === "app.palette")?.keys, mac);
    return h_flex().id("sheet-search").h(28).flex_1().min_w(0).items_center().px(9).gap(8).rounded(7)
      .bg(t.hover).text_color(t.dim).hover(s => s.bg(t.selected).text_color(t.foreground)).cursor_pointer()
      .on_mouse_down("left", (_e, cx) => cx.stop_propagation()).on_click(() => run("app.palette"))
      .child(image("frame/welcome/herdr.png").size(16).rounded(4).flex_none())
      .child(div().flex_1().min_w(0).truncate().text_size(12.5).child("Search or run"))
      .when(Boolean(hint) && width >= 210, el => el.child(div().flex_none().text_size(11).child(hint)));
  }

  heading(t, title) {
    return h_flex().h(30).flex_none().px(8).items_center().justify_between()
      .text_size(11.5).font_medium().text_color(t.dim).child(title);
  }

  revealSpace() {
    if (this.spaces.activeAt >= 0) this.scroll.scroll_to_item(this.spaces.activeAt);
  }

  cancelSpaceDrag(cx) {
    if (this.spaces.pressed === null) return;
    this.spaces.pressed = this.spaces.over = null;
    cx.notify();
  }

  spaceList(t, narrow, mac, width) {
    const searchRow = mac && !narrow && !window()?.fullscreen;
    const allSpaces = spaces();
    const global = allSpaces.find(s => s.id === this.spaces.globalID);
    const ordinary = this.spaces.ordinary(allSpaces);
    const project = this.spaces.bindings.projects.find(p => p.key === this.spaces.bindings.currentProject());
    const spaceRows = this.spaces.rows(t, narrow, ordinary, allSpaces);
    const active = allSpaces.find(s => s.active)?.id;
    if (active !== this.revealed || this.spaces.activeAt !== this.revealedAt || this.narrow !== narrow) {
      this.revealed = active;
      this.revealedAt = this.spaces.activeAt;
      this.narrow = narrow;
      this.revealSpace();
    }
    return v_flex().size_full().min_h(0).text_size(13)
      .on_window_mouse_move((e, cx) => {
        if (e.pressed_button !== "left") this.cancelSpaceDrag(cx);
      })
      .when(searchRow, el => el.child(h_flex().flex_none().px(8).child(this.search(t, mac, width))))
      .child(this.projectPicker(t, narrow, ordinary))
      .child(this.globalRow(t, narrow, global))
      .child(this.heading(t, narrow ? "" : "Spaces").mt(1).mx(narrow ? 0 : 8)
        .when(narrow, el => el.justify_center().px(0))
        .child(this.button(t, "sheet-new-space", "plus", "New space", () => run("space.new"))))
      .when(Boolean(project), el => el.child(this.spaces.orchestrator(project,
        ordinary.find(s => s.id === project.session_space), t, narrow).mx(narrow ? 0 : 8)))
      .child(v_flex().id("sheet-spaces").flex_1().min_h(0).px(narrow ? 0 : 8)
        .overflow_y_scrollbar().mode("hover").track_scroll(this.scroll)
        .on_size_change((_size, cx) => {
          if (this.spaces.activeAt < 0) return;
          this.revealSpace();
          cx.notify();
        })
        .on_mouse_up("left", (_e, cx) => this.cancelSpaceDrag(cx))
        .children(spaceRows));
  }

  render() {
    const width = sidebar(layout())?.size?.px ?? 268;
    return this.spaceList(theme(), width < 160, window()?.platform === "macos", width);
  }
}
