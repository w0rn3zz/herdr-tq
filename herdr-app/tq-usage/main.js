import { View, div } from "gpui-kit";
import { h_flex, v_flex, Popover, ScrollHandle } from "gpui-base";
import { checking, home, props, settings, shared, setShared, theme, watchFolder } from "herdr";
import { RU } from "./ru.js";
import { due, fetchUsage, finish, intervals } from "./metrics.js";

function tr(key, ...args) {
  const text = props()?.language === "ru" ? RU[key] ?? key : key;
  return text.replace(/\{(\d+)\}/g, (_, i) => args[i]);
}

function duration(ms) {
  const minutes = Math.max(0, Math.floor(ms / 60000));
  if (!minutes) return tr("{0}s", Math.max(0, Math.floor(ms / 1000)));
  if (minutes < 60) return tr("{0}m", minutes);
  const hours = Math.floor(minutes / 60);
  return hours < 24 ? tr("{0}h", hours) : tr("{0}d", Math.floor(hours / 24));
}

function stamp(ms) {
  const d = new Date(ms);
  const pad = n => String(n).padStart(2, "0");
  return `${pad(d.getDate())}.${pad(d.getMonth() + 1)} ${pad(d.getHours())}:${pad(d.getMinutes())}`;
}

function zone(ms) {
  const offset = -new Date(ms).getTimezoneOffset();
  const mins = Math.abs(offset) % 60;
  return "UTC" + (offset < 0 ? "−" : "+") + Math.floor(Math.abs(offset) / 60) + (mins ? ":" + String(mins).padStart(2, "0") : "");
}

function amount(n) {
  return n == null ? "—" : String(n).replace(/\B(?=(\d{3})+(?!\d))/g, " ");
}

function period(row) {
  if (!row.minutes) return tr("Unknown window");
  if (row.minutes % 60) return tr("{0}m", row.minutes);
  return row.minutes % 1440 ? tr("{0}h", row.minutes / 60) : tr("{0}d", row.minutes / 1440);
}

function status(source, now, interval, reset, expired) {
  const age = now - source.checked;
  const stale = source.checked != null && (expired || Boolean(source.error) || age >= 2 * interval * 60000 || (reset != null && reset <= now));
  const error = { auth: tr("Sign in required"), timeout: tr("Timed out"), rate_limited: tr("Rate limited"),
    unavailable: tr("Unavailable"), invalid_data: tr("Invalid data") };
  const problem = source.error ? error[source.error] ?? tr("Read error") : source.loading ? tr("Loading…") : source.partial ? tr("Partial") : "";
  const time = source.checked == null ? (source.error ? tr("No data") : "") : tr("{0} ago", duration(age));
  const label = [problem, stale && tr("Stale"), time].filter(Boolean).join(" · ") || tr("No data");
  return { label, fresh: !stale && source.checked != null, stale };
}

function summarize({ limits }, now) {
  const rows = (limits?.rows ?? []).map(row => ({
    ...row, state: status(limits, now, intervals.limits, row.reset, row.stale),
  }));
  const fresh = rows.filter(r => r.state.fresh);
  const next = fresh.filter(r => r.left != null && r.reset > now).sort((a, b) =>
    a.reset - b.reset || (a.left ?? Infinity) - (b.left ?? Infinity) ||
    a.name.localeCompare(b.name) || a.minutes - b.minutes)[0];
  const warnings = [];
  if (fresh.some(r => r.left === 0)) warnings.push(tr("Exhausted windows"));
  if (limits?.error) warnings.push(tr("Error"));
  else if (limits?.partial) warnings.push(tr("Partial"));
  if (rows.some(r => r.state.stale)) warnings.push(tr("Stale"));
  const featured = fresh.find(r => r.left === 0) ?? next ?? fresh.find(r => r.left != null);
  return { rows, next, featured, warnings, alert: warnings.length > 0 };
}

const pinnedKey = "tq.usage.primary";
const names = { codex: "Codex", opencode: "OpenCode", claude: "Claude" };

function unavailable(agent) {
  return agent === "claude" ? tr("Source not connected") : tr("Quota unknown");
}

function resetText(reset, now) {
  if (reset == null) return tr("Unknown reset");
  const time = new Date(reset).toDateString() === new Date(now).toDateString() ? stamp(reset).slice(-5) : stamp(reset);
  return reset <= now ? tr("Reset passed · {0}", time) : tr("Reset {0}", time);
}

function bar(t, left, width) {
  return div().w(width).h(4).rounded(2).bg(t.border)
    .when(left > 0, el => el.child(div().w(left + "%").h(4).rounded(2).bg(t.accent)));
}

const row = () => h_flex().flex_none().items_center().gap(6);
const space = () => div().flex_1();
const label = (text, color) => div().text_size(12).text_color(color).child(text);

export default class Usage extends View {
  init(_props, cx) {
    this.state = {};
    this.width = 268;
    this.agents = [];
    this.days = 1;
    this.actions = [];
    this.scroll = ScrollHandle.new();
    this.detailScroll = ScrollHandle.new();
    this.handle = cx.focus_handle();
    if (checking()) return;
    cx.spawn(cx => this.watchConfig(cx));
    // TQ_CONFIG can point outside the watched directory, including when there is no visible trigger.
    cx.timer.every(300000, cx => this.reload(cx));
    cx.timer.every(1000, cx => this.tick(cx));
  }

  async watchConfig(cx) {
    const dir = home() + "/.config/tq";
    while (!this.closed) {
      try {
        this.watch = watchFolder(dir);
        this.reload(cx);
        for (;;) {
          const paths = await this.watch;
          if (!paths.length || this.closed) return;
          this.watch = watchFolder(dir);
          if (paths.includes(dir) || paths.includes(dir + "/config.toml")) this.reload(cx);
        }
      } catch {
        this.reload(cx);
        await cx.sleep(30000);
      }
    }
  }

  close() {
    this.closed = true;
    this.watch?.cancel();
  }

  reload(cx) {
    this.revision = (this.revision ?? 0) + 1;
    const revision = this.revision;
    cx.spawn(async cx => {
      const agents = await fetchUsage("agents");
      if (revision !== this.revision || this.closed) return;
      this.configure(agents);
      cx.notify();
    });
  }

  configure(agents) {
    this.configError = !agents;
    this.ready = true;
    if (this.agents.join() === (agents ?? []).join()) return;
    this.agents = agents ?? [];
    this.state = {};
    this.open = false;
    this.checkingOwner = false;
    this.pending = null;
    const saved = shared(pinnedKey);
    this.primary = this.agents.includes(saved) ? saved : this.agents[0];
  }

  pin(agent) {
    this.primary = agent;
    setShared(pinnedKey, agent);
    if (!this.details) this.agent = agent;
  }

  toggle(open, cx) {
    this.open = open;
    this.details = this.source = this.choosing = false;
    this.agent = this.primary;
    this.days = 1;
    this.provider = null;
    this.cursor = null;
    this.pending = null;
    if (open) {
      this.opening = (this.opening ?? 0) + 1;
      this.scroll.scroll_to_item(0);
      this.reload(cx);
      this.tick(cx);
    }
    cx.notify();
  }

  get active() {
    if (!this.details) return "limits";
    if (this.agent === "opencode") return this.days === 7 ? "week" : "today";
    return this.agent;
  }

  tick(cx) {
    const now = Date.now();
    const state = this.state;
    const requested = key => due(key, state, now, this.pending === key);
    if (this.agents.includes("codex") && !this.checkingOwner && !state.limits?.loading && !state.codex?.loading) {
      const keys = [];
      if (requested("limits")) keys.push("limits");
      if (this.open && this.active === "codex" && requested("codex")) keys.push("codex");
      const verify = this.open && this.opening !== state.checkedOpening;
      if (keys.length || verify) this.load(cx, keys, this.open ? this.opening : undefined);
    }
    if (this.open && this.details && this.agent === "opencode" && requested(this.active)) this.load(cx, [this.active]);
    cx.notify();
  }

  load(cx, keys, opened) {
    const state = this.state;
    const verify = opened != null && opened !== state.checkedOpening;
    if (verify) this.checkingOwner = true;
    for (const key of keys) {
      if (this.pending === key) this.pending = null;
      state[key] = { ...state[key], loading: true, started: Date.now() };
    }
    cx.spawn(async cx => {
      const report = await fetchUsage(keys.length === 2 ? "both" : keys[0] ?? "owner");
      if (state !== this.state) return;
      if (verify) {
        this.checkingOwner = false;
        state.checkedOpening = opened;
      }
      finish(state, keys, report, Date.now(), verify);
      if (keys.includes(this.active) && this.agent === "opencode" && !state[this.active].error) this.provider = null;
      cx.notify();
    });
  }

  visibleData() {
    const state = this.state;
    const verified = !this.open || this.opening === state.checkedOpening;
    const visible = key => verified && state[key] || { loading: true };
    return {
      limits: this.agents.includes("codex") ? visible("limits") : null,
      codex: visible("codex"),
      opencode: state[this.days === 7 ? "week" : "today"] ?? { loading: true },
    };
  }

  trigger(t, summary, limits, now) {
    const codex = this.primary === "codex";
    const item = codex && summary.featured;
    let problem = unavailable(this.primary);
    if (this.configError) problem = tr("Configuration error");
    else if (!this.ready) problem = tr("Loading…");
    else if (codex) {
      problem = summary.rows.some(r => r.state.stale) ? tr("Stale") : tr("No data");
      if (limits.loading || limits.error) problem = status(limits, now, intervals.limits).label;
    }
    const alert = this.configError || summary.alert;
    const rail = this.width < 120;
    const title = names[this.primary];
    const description = item ? [item.name, period(item), tr("{0} left", item.left + "%"), resetText(item.reset, now)] : [title, problem];
    const hint = [...description, !codex && summary.alert && "Codex", ...summary.warnings].filter(Boolean).join(" · ");
    const line = row().text_size(12);
    if (alert) line.child(label("!", t.blocked).font_semibold());
    if (title && !rail) line.child(div().font_semibold().child(title));
    if (item) {
      if (this.width >= 184 && item.minutes) line.child(label(period(item), t.muted));
      line.child(space()).child(label(item.left + "%", item.left === 0 ? t.blocked : t.foreground).font_semibold());
      if (this.width >= 222 && item.reset) line.child(label("↻ " + duration(item.reset - now), t.muted));
    } else {
      line.child(div().flex_1().min_w(0).truncate().child(rail ? "◔" : problem));
    }
    if (!rail) line.child(label(this.open ? "▾" : "▴", t.muted));
    return v_flex().id("usage").size_full().justify_center().px(rail ? 4 : 12).gap(3)
      .border_t(1).border_color(t.border).text_color(t.foreground).cursor_pointer()
      .hover(s => s.bg(t.hover)).tooltip(hint)
      .on_size_change((size, cx) => {
        this.width = size.width / (Number(settings()?.zoom) || 1);
        cx.notify();
      }).child(line).when(!!item, el => el.child(bar(t, item.left, "100%")));
  }

  render() {
    if (this.ready && !this.configError && !this.agents.length) return div();
    const now = Date.now();
    const data = this.visibleData();
    const t = theme();
    const summary = summarize(data, now);
    const trigger = this.trigger(t, summary, data.limits, now);
    return Popover.new("usage-menu").anchor("bottom_left").trigger(trigger).open(!!this.open)
      .track_focus(this.handle).on_open_change((open, cx) => this.toggle(open, cx))
      .when(!!this.open, el => el.content(this.panel(t, data, summary, now)));
  }

  action(t, id, text, run, selected = false) {
    const group = id.startsWith("agent-") ? "agent-" : id.startsWith("days-") ? "days-" : null;
    this.actions.push({ id, run, group, selected, item: this.bodyIndex });
    return div().id(id).px(6).py(4).rounded(5).cursor_pointer().text_size(12)
      .text_color(selected ? t.foreground : t.accent)
      .when(selected, el => el.bg(t.selected))
      .when(this.cursor === id, el => el.bg(t.hover))
      .hover(s => s.bg(t.hover)).on_click((_e, cx) => {
        cx.stop_propagation();
        run();
        this.tick(cx);
      }).child(text);
  }

  back() {
    this.details = this.choosing = false;
    this.cursor = "usage-link";
    this.source = false;
    this.pending = null;
  }

  key(e, cx) {
    const current = this.actions.find(a => a.id === this.cursor);
    if (e.key === "escape" && this.details) this.back();
    else if (e.key === "tab" && this.actions.length) {
      const stops = this.actions.filter(a => !a.group || a.selected);
      const index = stops.findIndex(a => a.id === this.cursor);
      const step = e.modifiers.shift ? -1 : 1;
      const start = index < 0 && step < 0 ? 0 : index;
      const target = stops[(start + step + stops.length) % stops.length];
      this.cursor = target.id;
      if (target.item != null) (this.details ? this.detailScroll : this.scroll).scroll_to_item(target.item);
    } else if (["enter", "space"].includes(e.key) && current) current.run();
    else if (["left", "right"].includes(e.key) && current?.group) {
      const tabs = this.actions.filter(a => a.group === current.group);
      const i = tabs.indexOf(current);
      const tab = tabs[(i + (e.key === "left" ? -1 : 1) + tabs.length) % tabs.length];
      tab.run();
      this.cursor = tab.id;
    } else return;
    cx.stop_propagation();
    this.tick(cx);
  }

  panel(t, data, summary, now) {
    this.actions = [];
    this.bodyIndex = null;
    const zoom = Number(settings()?.zoom) || 1;
    const viewport = window.viewport_size();
    const width = Math.min(this.width < 200 ? 264 : 360, viewport.width / zoom - 16);
    this.narrow = width < 300;
    const maxHeight = Math.max(100, viewport.height / zoom - 104);
    const box = v_flex().w(width).max_h(maxHeight).p(12).gap(8).rounded(10).shadow_lg()
      .border_1().border_color(t.border).bg(t.popover).text_color(t.foreground).text_size(13)
      .track_focus(this.handle).on_key_down((e, cx) => this.key(e, cx));
    if (!this.agents.length) return box.child(label(this.configError ? tr("Configuration error") : tr("Loading…"), t.muted));
    const list = v_flex().id(this.details ? "usage-scroll-" + this.active : "limits-scroll")
      .track_scroll(this.details ? this.detailScroll : this.scroll).min_h(0).overflow_y_scrollbar().gap(8).pr(6);
    const body = { child: element => {
      list.child(element);
      this.bodyIndex++;
    } };
    if (this.details) {
      this.usage(t, box, body, data[this.agent], now);
      return box.child(list);
    }
    box.child(row().child(div().font_semibold().child(tr("Limits remaining"))).child(space()).child(label(zone(now), t.muted)));
    this.bodyIndex = 0;
    for (const agent of this.agents) {
      const pinned = this.primary === agent;
      const star = this.action(t, "pin-" + agent, pinned ? "★" : "☆", () => this.pin(agent), pinned)
        .tooltip(pinned ? tr("Shown in sidebar") : tr("Show in sidebar"));
      const heading = row().border_t(1).border_color(t.border).pt(6).child(star).child(div().font_semibold().child(names[agent]));
      body.child(heading);
      if (agent !== "codex") {
        body.child(label(unavailable(agent), t.muted));
        continue;
      }
      const source = data.limits;
      this.check(t, body, source, now);
      if (!summary.rows.length && !source.error && !source.loading) body.child(label(tr("No data"), t.muted));
      for (const r of summary.rows) {
        const exhausted = r.state.fresh && r.left === 0;
        const value = r.unconfirmed ? tr("Zero unconfirmed") : r.left == null ? tr("No data") :
          r.state.stale ? tr("Previously {0}", r.left + "%") : exhausted ? tr("Exhausted · 0%") : r.left + "%";
        const title = r.group ? r.group + " · " + period(r) : period(r);
        const block = v_flex().gap(3).flex_none()
          .child(row().child(label(title, t.foreground)).child(space()).child(label(value, exhausted ? t.blocked : t.foreground).font_semibold()));
        const line = row();
        if (r.state.fresh && r.left != null) line.child(bar(t, r.left, width < 300 ? 64 : 112));
        if (r.state.stale && !status(source, now, intervals.limits).stale) line.child(label(tr("Stale"), t.blocked));
        block.child(line.child(space()).child(label(resetText(r.reset, now), t.muted)));
        body.child(block);
      }
    }
    this.bodyIndex = null;
    return box.child(list).child(this.action(t, "usage-link", row().child(tr("Token usage")).child(space()).child("›"), () => {
      this.details = true;
      this.cursor = "back";
      this.pending = null;
    }).border_t(1).border_color(t.border).py(8));
  }

  check(t, body, source, now) {
    const key = this.active;
    const info = status(source, now, intervals[key]);
    const line = row().child(label(info.label, info.stale || source.error ? t.blocked : t.muted).flex_1().min_w(0));
    const until = this.state.retries?.[key]?.until;
    if (until > now) line.child(label(tr("Retry {0}", stamp(until)), t.muted));
    else if (!source.loading) line.child(this.action(t, "refresh", source.error ? tr("Retry") : tr("Refresh"), () => {
      this.pending = key;
    }));
    body.child(line);
  }

  usage(t, box, body, source, now) {
    box.child(row().child(this.action(t, "back", "‹ " + tr("Limits"), () => this.back()))
      .child(space()).child(div().font_semibold().child(tr("Token usage"))));
    const compact = this.narrow && this.agents.length > 2;
    if (compact) {
      box.child(this.action(t, "choose", names[this.agent] + (this.choosing ? " ▴" : " ▾"), () => {
        this.choosing = !this.choosing;
      }));
    }
    this.bodyIndex = 0;
    if (this.agents.length > 1 && (!compact || this.choosing)) {
      if (!compact) this.bodyIndex = null;
      const tabs = compact ? v_flex().flex_none() : row();
      for (const agent of this.agents) {
        tabs.child(this.action(t, "agent-" + agent, names[agent], () => {
          this.agent = agent;
          if (compact) {
            this.choosing = false;
            this.cursor = "choose";
          }
          this.detailScroll.scroll_to_item(0);
          this.pending = this.provider = null;
          this.source = false;
        }, this.agent === agent));
      }
      if (compact) body.child(tabs);
      else {
        box.child(tabs);
        this.bodyIndex = 0;
      }
    } else if (this.agents.length === 1) box.child(names[this.agent]);
    const local = this.agent === "opencode";
    const scope = local ? tr("This machine · all projects") : tr("Account · service dates");
    if (this.agent === "claude") body.child(label(unavailable(this.agent), t.muted));
    else {
      body.child(label(scope, t.muted));
      if (local) {
        const periods = row();
        for (const days of [1, 7]) periods.child(this.action(t, "days-" + days, days === 1 ? tr("Today") : tr("7 days"), () => {
          this.days = days;
          this.provider = this.pending = null;
        }, this.days === days));
        body.child(periods);
        if (source.from != null && source.to != null) body.child(label(stamp(source.from) + " – " + stamp(source.to) + " " + zone(source.to), t.muted));
        this.providers(t, body, source);
      } else {
        for (const [date, reading] of source.rows ?? []) body.child(this.metric(t, date, reading));
      }
      if (!source.rows?.length && source.checked != null) body.child(tr("No records"));
      this.check(t, body, source, now);
    }
    body.child(this.action(t, "source", row().child(tr("Source")).child(space()).child(this.source ? "−" : "+"), () => {
      this.source = !this.source;
    }).border_t(1).border_color(t.border));
    if (!this.source) return;
    if (!source) {
      body.child(label(tr("Claude Code statistics are not connected."), t.muted));
      return;
    }
    const interval = intervals[this.active];
    if (local && source.rows?.some(([, values]) => Object.values(values).some(v => v.unconfirmed))) {
      body.child(label(tr("OpenCode may report missing counts as zero."), t.muted));
    }
    if (!local) body.child(label(tr("Up to seven dates. Missing days are skipped. Service time zone unknown."), t.muted));
    if (source.checked != null) body.child(label(tr("Checked {0}", stamp(source.checked) + " " + zone(source.checked)), t.muted));
    if (source.last != null) body.child(label(tr("Last step {0}", stamp(source.last)), t.muted));
    body.child(label(tr("Every {0} min · stale after {1} min", interval, interval * 2), t.muted));
  }

  metric(t, name, reading) {
    const value = reading?.unconfirmed ? tr("Zero unconfirmed") : reading?.value == null ? tr("No data") : amount(reading.value);
    const text = reading?.stale ? tr("Stale · {0}", value) : value;
    if (this.narrow && name.length + text.length > 23) {
      return v_flex().flex_none().gap(2).child(label(name, t.muted)).child(label(text, t.foreground));
    }
    return row().child(label(name, t.muted)).child(space()).child(label(text, t.foreground));
  }

  providers(t, body, source) {
    const categories = { input: tr("Input"), output: tr("Output"), reasoning: tr("Reasoning"),
      cache_read: tr("Cache read"), cache_write: tr("Cache write") };
    for (const [name, values] of source.rows ?? []) {
      const expanded = (this.provider ?? (source.rows.length === 1 ? name : "")) === name;
      body.child(this.action(t, "provider-" + name, row().child(name).child(space()).child(expanded ? "−" : "+"), () => {
        this.provider = expanded ? "" : name;
      }));
      if (expanded) for (const [key, title] of Object.entries(categories)) body.child(this.metric(t, title, values[key]));
    }
  }
}
