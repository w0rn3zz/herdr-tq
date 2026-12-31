import { View, div } from "gpui-kit";
import { h_flex, v_flex } from "gpui-base";
import { checking, openOverlay, props, settings, shared, setShared, theme } from "herdr";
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
  if (!row.minutes) return "—";
  if (row.minutes % 60) return tr("{0}m", row.minutes);
  return row.minutes % 1440 ? tr("{0}h", row.minutes / 60) : tr("{0}d", row.minutes / 1440);
}

function status(source, now, interval, reset, expired) {
  const age = now - source.checked;
  const stale = source.checked != null && (expired || Boolean(source.error) || age >= 2 * interval * 60000 || (reset != null && reset <= now));
  const problem = source.error ? tr("Read error") : source.loading ? tr("Loading…") : source.partial ? tr("Partial") : "";
  const time = source.checked == null ? (source.error ? tr("No data") : "") : tr("{0} ago", duration(age));
  const label = [problem, stale && tr("Stale"), time].filter(Boolean).join(" · ") || tr("No data");
  return { label, fresh: !stale && source.checked != null, stale };
}

function summarize(data, now) {
  const sources = [data.limits, data.codex, data.opencode].filter(Boolean);
  const rows = (data.limits?.rows ?? []).map(row => ({
    ...row, state: status(data.limits, now, intervals.limits, row.reset, row.stale),
  }));
  const fresh = rows.filter(r => r.state.fresh);
  const next = fresh.filter(r => r.reset > now).sort((a, b) =>
    a.reset - b.reset || (a.left ?? Infinity) - (b.left ?? Infinity) ||
    a.name.localeCompare(b.name) || a.minutes - b.minutes)[0];
  const warnings = [];
  if (fresh.some(r => r.left === 0 && r !== next)) warnings.push(tr("Exhausted windows"));
  const errors = sources.filter(s => s.error).length;
  if (errors) warnings.push(errors === sources.length ? tr("Error") : tr("Partial"));
  else if (sources.some(s => s.partial)) warnings.push(tr("Partial"));
  if (rows.some(r => r.state.stale) || (data.codex && status(data.codex, now, intervals.codex).stale) ||
      (data.opencode && status(data.opencode, now, intervals.today).stale)) warnings.push(tr("Stale"));
  const delay = next && duration(next.reset - now);
  const title = next ? [next.name, period(next), next.left != null && tr("{0} left", next.left + "%"), tr("Resets in {0}", delay)]
    : [sources.some(s => s.loading) ? tr("Loading…") : tr("Usage")];
  const hint = [...title, ...warnings].filter(Boolean).join(" · ");
  return { rows, next, delay, warnings, hint, alert: warnings.length > 0 || next?.left === 0 };
}

const cache = "tq.usage.metrics";
const panel = "tq.usage.panel";

export default class Usage extends View {
  init(_props, cx) {
    this.isPanel = props()?.panel;
    this.days = 1;
    this.width = 268;
    if (checking()) return;
    if (this.isPanel) {
      this.select(1);
      cx.timer.every(1000, cx => cx.notify());
      return;
    }
    // Shared values survive restarts. Never show an earlier session before checking its owner.
    this.state = {};
    setShared(panel, null);
    setShared(cache, {});
    this.tick(cx);
    cx.timer.every(1000, cx => this.tick(cx));
  }

  close() {
    if (!checking() && this.isPanel) setShared(panel, null);
  }

  select(days, refresh = false) {
    this.days = days;
    this.opened ??= Date.now();
    if (refresh) this.refreshAt = Date.now();
    setShared(panel, { days, opened: this.opened, refreshAt: this.refreshAt });
  }

  tick(cx) {
    const now = Date.now();
    const open = shared(panel);
    const manual = open?.refreshAt != null && open.refreshAt !== this.request;
    this.request = open?.refreshAt;
    const state = this.state;
    if (this.openedPanel !== open?.opened) this.pending = null;
    this.openedPanel = open?.opened;
    if (manual) {
      this.pending = new Set(["limits", "codex", open.days === 7 ? "week" : "today"]
        .filter(key => !state[key]?.loading));
    }
    const requested = key => due(key, state[key], now, this.pending?.has(key));
    if (!this.checkingOwner && !state.limits?.loading && !state.codex?.loading) {
      const keys = [];
      if (requested("limits")) keys.push("limits");
      if (open && requested("codex")) keys.push("codex");
      const verify = open && open.opened !== state.checkedOpening;
      if (keys.length || verify) this.load(cx, keys, open?.opened);
    }
    if (open) {
      const key = open.days === 7 ? "week" : "today";
      if (requested(key)) this.load(cx, [key]);
    }
    cx.notify();
  }

  load(cx, keys, opened) {
    const state = this.state;
    const verify = opened != null && opened !== state.checkedOpening;
    if (verify) this.checkingOwner = true;
    for (const key of keys) {
      this.pending?.delete(key);
      state[key] = { ...state[key], loading: true, started: Date.now() };
    }
    setShared(cache, state);
    cx.spawn(async cx => {
      const report = await fetchUsage(keys.length === 2 ? "both" : keys[0] ?? "owner");
      if (verify) {
        this.checkingOwner = false;
        state.checkedOpening = opened;
      }
      finish(state, keys, report, Date.now(), verify);
      setShared(cache, state);
      cx.notify();
    });
  }

  visibleData() {
    const state = this.state ?? shared(cache) ?? {};
    const open = shared(panel);
    if (!open && !this.isPanel) return { limits: state.limits };
    // A reply from a read started before this popup opened cannot verify its owner.
    const checked = open && open.opened === state.checkedOpening;
    return {
      limits: (checked && state.limits) || { loading: true },
      codex: (checked && state.codex) || { loading: true },
      opencode: state[open?.days === 7 ? "week" : "today"] ?? { loading: true },
    };
  }

  render() {
    const now = Date.now();
    const data = this.visibleData();
    const summary = summarize(data, now);
    const t = theme();
    if (this.isPanel) return this.panel(t, data, summary, now);
    const { next, delay, alert, hint } = summary;
    const compact = this.width < 238;
    const rail = this.width < 120;
    const text = !compact && next
      ? [next.name, period(next), next.left != null && next.left + "%", "↻ " + delay].filter(Boolean).join(" · ")
      : tr("Usage");
    return h_flex().id("usage").size_full().items_center().justify_center().gap(6).px(4)
      .border_t(1).border_color(t.border).text_size(12).text_color(t.foreground)
      .cursor_pointer().hover(s => s.bg(t.hover)).tooltip(hint)
      .on_size_change((size, cx) => {
        this.width = size.width / (Number(settings()?.zoom) || 1);
        cx.notify();
      })
      .on_click(() => openOverlay({ mod: "tq-usage", kind: "popup", width: 650, height: 460,
        props: { panel: true, language: props()?.language } }))
      .child(div().text_color(alert ? t.blocked : t.accent).font_semibold().child(alert ? "!" : "◔"))
      .when(!rail, el => el
        .child(div().min_w(0).truncate().child(text)).child("▴"));
  }

  panel(t, data, summary, now) {
    const label = (text, color = t.muted) => div().text_size(12).text_color(color).child(text);
    const heading = text => div().text_size(15).font_semibold().child(text);
    const button = (id, text, active, action) => div().id(id).px(9).py(5).rounded(6).cursor_pointer()
      .bg(active ? t.selected : t.raised).hover(s => s.bg(t.hover)).text_size(12)
      .on_click((_e, cx) => { cx.stop_propagation(); action(cx); }).child(text);
    const row = () => h_flex().flex_none().items_center().gap(8);
    const space = () => div().flex_1();
    const table = (widths, headers, rows) => {
      const line = (values, color) => row().py(4).border_b(1).border_color(t.border)
        .children(values.map((value, i) => div().w(widths[i]).flex_none().text_size(12).text_color(color).child(value)));
      return v_flex().flex_none().child(line(headers, t.muted)).children(rows.map(values => line(values, t.foreground)));
    };
    const body = v_flex().id("usage-scroll").flex_1().min_h(0).overflow_y_scrollbar().gap(12).pr(10);
    const { limits, codex, opencode } = data;
    const loading = Object.values(data).some(s => s?.loading);
    if (limits) {
      body.child(row().child(heading(tr("Subscription limits"))).child(space()).child(label(zone(now))));
      if (!summary.rows.length) {
        const empty = limits.checked != null && !limits.error && !limits.loading;
        body.child(label(empty ? tr("No data") : status(limits, now, intervals.limits).label, limits.error ? t.blocked : t.muted));
      }
      if (summary.rows.length) {
        body.child(table([125, 53, 65, 155, 168],
          [tr("Provider / group"), tr("Window"), tr("Left"), tr("Reset"), tr("Checked")],
          summary.rows.map(r => [
            r.group, period(r), label(r.left == null ? "—" : r.left + "%", r.left === 0 ? t.blocked : t.foreground),
            label(r.reset == null ? tr("Unknown reset") : stamp(r.reset) + (r === summary.next ? " · " + tr("Next") : ""),
              r === summary.next ? t.accent : t.foreground),
            label(r.state.label, r.state.stale ? t.blocked : t.muted),
          ])));
        if (summary.rows.some(r => r.left == null)) body.child(label(tr("— no data")));
      }
    }
    const source = (name, data, interval) => {
      const state = status(data, now, interval);
      body.child(row().child(div().font_semibold().child(name)).child(space())
        .child(label(state.label, state.stale || data.error ? t.blocked : t.muted)));
      if (!data.rows?.length && data.checked != null) body.child(label(tr("No data")));
    };
    if (codex || opencode) body.child(heading(tr("Token usage")));
    if (codex) {
      source("Codex · " + tr("Account · service dates"), codex, intervals.codex);
      for (const [date, count] of codex.rows ?? []) {
        body.child(row().child(label(date).w(128)).child(count == null ? tr("— no data") : tr("{0} tokens", amount(count))));
      }
    }
    if (opencode) {
      source("OpenCode", opencode, intervals.today);
      const range = days => button("days-" + days, days === 1 ? tr("Today") : tr("7 days"), this.days === days,
        () => this.select(days));
      body.child(row().child(label(tr("This machine · all projects · recorded usage"))).child(space()).child(range(1)).child(range(7)));
      if (opencode.from != null && opencode.to != null) {
        const last = opencode.last == null ? "" : " · " + tr("Last step {0}", stamp(opencode.last));
        body.child(label(stamp(opencode.from) + " – " + stamp(opencode.to) + " " + zone(opencode.to) + last));
      }
      if (opencode.rows?.length) {
        body.child(table([130, 77, 77, 106, 170],
          [tr("Provider"), tr("Input"), tr("Output"), tr("Reasoning"), tr("Cache read / write")],
          opencode.rows.map(([provider, input, output, reasoning, read, write]) =>
            [provider, amount(input), amount(output), amount(reasoning), amount(read) + " / " + amount(write)])));
        if (opencode.missing) body.child(label(tr("— no data")));
        if (opencode.unconfirmed) body.child(label(tr("— zero unconfirmed")));
      }
    }
    if (!limits && !codex && !opencode) body.child(label(tr("No data")));
    return v_flex().size_full().p(16).gap(12).bg(t.popover).text_color(t.foreground).text_size(13)
      .child(row().child(heading(tr("Usage")))
        .child(label(summary.warnings.join(" · "), t.blocked)).child(space())
        .child(button("refresh", loading ? tr("Loading…") : tr("Refresh"), false, () => this.select(this.days, true))))
      .child(body);
  }
}
