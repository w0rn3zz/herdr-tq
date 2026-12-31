import { View, div } from "gpui-kit";
import { h_flex, v_flex } from "gpui-base";
import { checking, openOverlay, props, settings, shared, setShared, theme, window } from "herdr";
import { RU } from "./ru.js";
import { demo } from "./demo.js";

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
  return row.hours % 24 ? tr("{0}h", row.hours) : tr("{0}d", row.hours / 24);
}

function status(source, now, interval, reset) {
  const age = now - source.checked;
  const stale = source.checked != null && (Boolean(source.error) || age >= 2 * interval * 60000 || (reset != null && reset <= now));
  const problem = source.error ? tr("Read error") : source.loading ? tr("Loading…") : "";
  const time = source.checked == null ? (source.error ? tr("No data") : "") : tr("{0} ago", duration(age));
  const label = [problem, stale && tr("Stale"), time].filter(Boolean).join(" · ") || tr("No data");
  return { label, fresh: !stale && source.checked != null, stale };
}

function summarize(data, now) {
  const sources = [data.limits, data.codex, data.opencode].filter(Boolean);
  const rows = (data.limits?.rows ?? []).map(row => ({
    ...row, state: status(data.limits, now, 5, row.reset),
  }));
  const fresh = rows.filter(r => r.state.fresh);
  const next = fresh.filter(r => r.reset > now).sort((a, b) =>
    a.reset - b.reset || (a.left ?? Infinity) - (b.left ?? Infinity) ||
    a.name.localeCompare(b.name) || a.hours - b.hours)[0];
  const warnings = [];
  if (fresh.some(r => r.left === 0 && r !== next)) warnings.push(tr("Exhausted windows"));
  const errors = sources.filter(s => s.error).length;
  if (errors) warnings.push(errors === sources.length ? tr("Error") : tr("Partial"));
  if (rows.some(r => r.state.stale) || (data.codex && status(data.codex, now, 15).stale) ||
      (data.opencode && status(data.opencode, now, 1).stale)) warnings.push(tr("Stale"));
  const delay = next && duration(next.reset - now);
  const title = next ? [next.name, period(next), next.left != null && tr("{0} left", next.left + "%"), tr("Resets in {0}", delay)]
    : [sources.some(s => s.loading) ? tr("Loading…") : tr("Usage")];
  const hint = [tr("Demo data"), ...title, ...warnings].filter(Boolean).join(" · ");
  return { rows, next, delay, warnings, hint, alert: warnings.length > 0 || next?.left === 0 };
}

const refreshed = "tq.usage.demo.refreshed";

export default class Usage extends View {
  init(_props, cx) {
    this.days = 1;
    this.width = 268;
    this.started = props()?.started ?? Date.now();
    if (!checking()) cx.timer.every(30000, cx => { if (window()?.visible) cx.notify(); });
  }

  render() {
    const now = Date.now();
    const data = demo(Math.max(this.started, shared(refreshed) ?? 0), this.days);
    const summary = summarize(data, now);
    const t = theme();
    if (props()?.panel) return this.panel(t, data, summary, now);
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
        props: { panel: true, language: props()?.language, started: this.started } }))
      .child(div().text_color(alert ? t.blocked : t.accent).font_semibold().child(alert ? "!" : "◔"))
      .when(!rail, el => el.child(div().text_size(10).text_color(t.muted).child(tr("Demo")))
        .child(div().min_w(0).truncate().child(text)).child("▴"));
  }

  refresh(cx) {
    if (this.loading) return;
    this.loading = true;
    cx.notify();
    cx.timer.after(450, cx => {
      this.loading = false;
      setShared(refreshed, Date.now());
      cx.notify();
    });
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
    if (limits) {
      body.child(row().child(heading(tr("Subscription limits"))).child(space()).child(label(zone(now))));
      if (!summary.rows.length) {
        const empty = limits.checked != null && !limits.error && !limits.loading;
        body.child(label(empty ? tr("No data") : status(limits, now, 5).label, limits.error ? t.blocked : t.muted));
      }
      if (summary.rows.length) {
        body.child(table([136, 60, 70, 165, 135],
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
      source("Codex · " + tr("Account · service dates"), codex, 15);
      for (const [date, count] of codex.rows ?? []) {
        body.child(row().child(label(date).w(128)).child(count == null ? tr("— no data") : tr("{0} tokens", amount(count))));
      }
    }
    if (opencode) {
      source("OpenCode", opencode, 1);
      const range = days => button("days-" + days, days === 1 ? tr("Today") : tr("7 days"), this.days === days,
        cx => { this.days = days; cx.notify(); });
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
        if (opencode.rows.some(r => r.includes(null))) body.child(label(tr("— zero unconfirmed")));
      }
    }
    if (!limits && !codex && !opencode) body.child(label(tr("No data")));
    return v_flex().size_full().p(16).gap(12).bg(t.popover).text_color(t.foreground).text_size(13)
      .child(row().child(heading(tr("Usage"))).child(label(tr("Demo data")))
        .child(label(summary.warnings.join(" · "), t.blocked)).child(space())
        .child(button("refresh", this.loading ? tr("Loading…") : tr("Refresh"), false, cx => this.refresh(cx))))
      .child(body);
  }
}
