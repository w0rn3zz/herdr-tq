import { exec, home, readTextFile } from "herdr";

export const intervals = { limits: 5, codex: 15, today: 1, week: 1 };
const timestamp = value => value ? Date.parse(value) : null;

function reading(key, result) {
  const metrics = result.metrics;
  const data = { checked: timestamp(result.checked_at), partial: result.partial };
  if (key === "limits") {
    data.rows = metrics.map(m => {
      const name = !m.group || m.group === "codex" ? "Codex" : "Codex / " + m.group;
      return { name, group: name === "Codex" ? "ChatGPT / Codex" : name,
        minutes: m.period.window_minutes, left: m.value, reset: timestamp(m.reset_at), stale: m.stale };
    });
  } else if (key === "codex") {
    data.rows = metrics.map(m => [m.period.date, m.value]).sort(([a], [b]) => b.localeCompare(a)).slice(0, 7);
  } else {
    data.from = timestamp(result.period?.from);
    data.to = timestamp(result.period?.to);
    data.last = timestamp(result.event_at);
    const providers = new Map();
    for (const m of metrics) {
      if (!providers.has(m.provider)) providers.set(m.provider, {});
      providers.get(m.provider)[m.category] = m.unconfirmed_zero ? null : m.value;
    }
    data.unconfirmed = metrics.some(m => m.unconfirmed_zero);
    data.missing = metrics.some(m => !m.unconfirmed_zero && m.value == null);
    data.rows = Array.from(providers, ([name, v]) => [name, v.input, v.output, v.reasoning, v.cache_read, v.cache_write]);
  }
  return data;
}

export function due(key, state, now, force) {
  if (state.retries?.[key]?.until > now) return false;
  const source = state[key];
  if (!source) return true;
  if (source.loading) return false;
  if (force || now >= source.next) return true;
  return key === "limits" && source.rows?.some(r => r.reset > source.attempt && r.reset <= now);
}

function rememberRetry(state, key, result, next) {
  state.retries ??= {};
  const until = Math.max(next, timestamp(result.retry_at) ?? 0, state.retries[key]?.until ?? 0);
  state.retries[key] = { owner: state.account, until };
}

export function finish(state, keys, report, now, verify = false) {
  if (report?.account_invalidated || (verify && !report?.account_since)) {
    delete state.account;
    for (const key of ["limits", "codex"]) {
      const next = now + intervals[key] * 60000;
      const result = key === "limits" ? report?.limits?.[0] : report?.usage?.[0];
      if (result?.error === "rate_limited") rememberRetry(state, key, result, next);
      state[key] = { error: report?.account_invalidated ? "auth" : "read", next };
    }
    return;
  }
  const started = state[keys[0]]?.started ?? now;
  const results = keys.map(k => k === "limits" ? report?.limits?.[0] : report?.usage?.[0]);
  const changed = report?.account_since && report.account_since !== state.account;
  const signedOut = !report?.account_since && results.some(r => r?.error === "auth");
  if (changed || (signedOut && state.account)) {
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
    const error = result?.error || (!result?.checked_at ? "read" : null);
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
    if (Array.isArray(report.limits) && Array.isArray(report.usage)) return report;
  } catch {
    // Process diagnostics may contain credentials.
  }
}
