import { exec, home, readTextFile } from "herdr";

export const intervals = { limits: 5, codex: 15, today: 1, week: 1 };
const timestamp = value => typeof value === "string" ? Date.parse(value) : null;
const token = m => ({ value: m.value, unconfirmed: m.unconfirmed_zero, stale: m.stale });

function validMetric(key, m) {
  if (!m || typeof m !== "object" || Array.isArray(m)) return false;
  if (m.value != null && (!Number.isFinite(m.value) || m.value < 0)) return false;
  if (key === "limits") {
    const minutes = m.period?.window_minutes;
    return (minutes == null || Number.isInteger(minutes) && minutes > 0) &&
      (m.value == null || m.value <= 100) && (m.reset_at == null || Number.isFinite(timestamp(m.reset_at)));
  }
  if (key === "codex") return typeof m.period?.date === "string" && /^\d{4}-\d{2}-\d{2}$/.test(m.period.date);
  return typeof m.provider === "string" && ["input", "output", "reasoning", "cache_read", "cache_write"].includes(m.category);
}

function reading(key, result) {
  const metrics = result.metrics;
  const data = { checked: timestamp(result.checked_at), partial: result.partial };
  if (key === "limits") {
    data.rows = metrics.map(m => {
      const name = !m.group || m.group === "codex" ? "Codex" : "Codex / " + m.group;
      return { name, group: name === "Codex" ? null : m.group,
        minutes: m.period?.window_minutes, left: m.unconfirmed_zero ? null : m.value, unconfirmed: m.unconfirmed_zero,
        reset: timestamp(m.reset_at), stale: m.stale };
    });
  } else if (key === "codex") {
    const dates = new Map(metrics.map(m => [m.period.date, token(m)]));
    data.rows = [...dates].sort(([a], [b]) => b.localeCompare(a)).slice(0, 7);
  } else {
    data.from = timestamp(result.period?.from);
    data.to = timestamp(result.period?.to);
    data.last = timestamp(result.event_at);
    const providers = new Map();
    for (const m of metrics) {
      if (!providers.has(m.provider)) providers.set(m.provider, {});
      providers.get(m.provider)[m.category] = token(m);
    }
    data.rows = [...providers];
  }
  return data;
}

export function due(key, state, now, force) {
  if (state.retries?.[key]?.until > now) return false;
  const source = state[key];
  if (!source) return true;
  if (source.loading) return false;
  if ((key === "today" || key === "week") && new Date(source.attempt).toDateString() !== new Date(now).toDateString()) return true;
  if (force || now >= source.next) return true;
  return key === "limits" && source.rows?.some(r => r.reset > source.attempt && r.reset <= now);
}

function rememberRetry(state, key, result, next) {
  state.retries ??= {};
  const until = Math.max(next, timestamp(result.retry_at) ?? 0, state.retries[key]?.until ?? 0);
  state.retries[key] = { owner: state.account, until };
}

export function finish(state, keys, report, now, verify = false) {
  const codex = verify || keys.includes("limits") || keys.includes("codex");
  if (codex && (report?.account_invalidated || !Number.isFinite(timestamp(report?.account_since)))) {
    delete state.account;
    for (const key of ["limits", "codex"]) {
      const next = now + intervals[key] * 60000;
      const result = key === "limits" ? report?.limits?.[0] : report?.usage?.[0];
      if (result?.error === "rate_limited") rememberRetry(state, key, result, next);
      state[key] = { error: report?.account_invalidated ? "auth" : result?.error || "read", next };
    }
    return;
  }
  const started = state[keys[0]]?.started ?? now;
  const results = keys.map(k => k === "limits" ? report?.limits?.[0] : report?.usage?.[0]);
  const changed = report?.account_since && report.account_since !== state.account;
  if (codex && changed) {
    state.account = report?.account_since;
    for (const key of ["limits", "codex"]) {
      delete state[key];
      const retry = state.retries?.[key];
      if (!retry) continue;
      if (retry.until <= now || (state.account && retry.owner && retry.owner !== state.account)) {
        delete state.retries[key];
      } else {
        state[key] = { error: "rate_limited", next: retry.until };
      }
    }
  }
  for (const [i, key] of keys.entries()) {
    const previous = state[key] ?? {};
    const result = results[i];
    const valid = Number.isFinite(timestamp(result?.checked_at)) && Array.isArray(result.metrics) &&
      result.metrics.every(m => validMetric(key, m));
    const error = result?.error || (valid ? null : "invalid_data");
    const data = error ? { ...previous, error } : reading(key, result);
    data.loading = false;
    data.attempt = started;
    data.failures = error ? (previous.failures ?? 0) + 1 : 0;
    data.next = data.attempt + intervals[key] * 60000 * Math.min(8, 2 ** Math.max(0, data.failures - 1));
    if (error === "rate_limited") {
      rememberRetry(state, key, result, data.next);
    } else {
      delete state.retries?.[key];
    }
    state[key] = data;
  }
}

export async function fetchUsage(source) {
  try {
    const saved = await readTextFile(home() + "/.config/tq/bin").catch(() => null);
    const bin = saved?.trim() || home() + "/.local/bin/tq";
    const result = await exec(bin, ["board-usage", source], { timeout: 15000 });
    if (result.code !== 0) return;
    const report = JSON.parse(result.stdout);
    if (source === "agents") {
      if (Array.isArray(report) && report.every(name => ["codex", "opencode", "claude"].includes(name))) return report;
      return;
    }
    if (Array.isArray(report.limits) && Array.isArray(report.usage)) return report;
  } catch {
    // Process diagnostics may contain credentials.
  }
}
