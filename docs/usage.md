# Usage JSON for the Herdr panel

Run the command asynchronously, separately from `tq board` and the watcher. No tq database
or configured project is required. Each invocation returns one snapshot and keeps no state.

```sh
tq usage --json
tq usage --json --only codex-limits
tq usage --json --only codex-usage
tq usage --json --only opencode-usage --days 7
tq usage --json --only codex-limits --only codex-usage
```

Omit `--only` for all three requests. Repeat it to select a set. Each selected request appears
once, even on failure. OpenCode uses `--days 0` (today, the default) or `--days 7` (seven
calendar days). Use the returned range. This flag has no effect on Codex.

Codex and OpenCode run concurrently with a ten-second timeout each. Codex shares one fresh
app-server across the selected calls. Allow time for process cleanup. Exit 0 means stdout
contains a report, even if every request failed. Exit 2 indicates invalid arguments and
exit 1 a write failure. Discard output on nonzero exit or invalid JSON.

## Reading the report

Both arrays are always present. Match by array and source, regardless of position.
Keep the three measurements separate. There is no cross-source total.

| Request | Array | source | scope | unit | Metric fields | Refresh / stale after |
|---|---|---|---|---|---|---|
| codex-limits | limits | codex | subscription | remaining_percent | optional group, optional period.window_minutes, optional reset_at | 5 / 10 min |
| codex-usage | usage | codex | account | tokens | period.date (YYYY-MM-DD, service time zone unknown) | 15 / 30 min |
| opencode-usage | usage | opencode | local_all_projects | tokens | provider, category, period.from and period.to | 1 / 2 min |

A partial refresh can return a successful window alongside a failed daily request.

```json
{
  "limits": [
    {"source":"codex","scope":"subscription","unit":"remaining_percent",
     "checked_at":"2026-12-31T10:00:00Z","partial":false,
     "metrics":[{"group":"codex","period":{"window_minutes":300},
                 "value":0,"reset_at":"2026-12-31T10:30:00Z","stale":false}]}
  ],
  "usage": [
    {"source":"codex","scope":"account","unit":"tokens",
     "partial":false,"error":"rate_limited","metrics":[]}
  ]
}
```

- Each result has `metrics` and `partial`. When partial, display available values as incomplete.
  Missing rows, dates or fields do not imply zero. Replace repeated dates instead of adding them.
- When Codex omits the window duration, the metric has `"period": {}` and the result has
  `"partial": true`. Show the available percentage and reset time without a duration label.
  Never substitute zero minutes. Missing duration alone does not make the window stale.
- Metric `value` is an optional integer. Zero is confirmed. An absent value with
  `unconfirmed_zero: true` means OpenCode reported zero but may have counted missing data as zero.
  Otherwise an absent value is unknown. OpenCode categories are `input`, `output`, `reasoning`,
  `cache_read` and `cache_write`. Its result also carries the range in `period` even with no rows.
  Generated provider and group names are local to the snapshot.
- Times are RFC 3339. `checked_at` records a successful read. Optional `event_at` records the
  underlying event. Recompute freshness in memory as time passes. A row is stale if `stale`
  is true, the result has an error, the check time is missing or reaches the age above,
  or `reset_at` has passed. Only fresh windows with a known value and future reset qualify
  for the nearest reset. Never infer a refill.
- Optional `error` is one of `auth`, `unavailable`, `timeout`, `rate_limited`, `read` or
  `invalid_data`. Show a localized message per request. Never log raw replies or child output.

## Account changes and retained results

Codex returns no stable account key to the panel. Separate invocations cannot establish
that the owner is unchanged. Request both Codex readings together when displaying both.
On any Codex refresh, discard earlier Codex results unless account continuity can be
independently verified. This includes unrequested Codex rows, failed refreshes and invalid
output. Keep successful readings from the current snapshot even if a sibling request failed.
A detected account switch during the read invalidates all selected Codex readings with
`auth`. On sign-out or a known switch clear both immediately and ignore late replies from
the previous account. Never derive identity from labels or expose account identifiers.

OpenCode is local and independent. Keep its last success separately by range selection,
mark it stale on error and preserve its original check time. OpenCode-only refreshes do
not refresh Codex. Scheduling, retry delays and in-memory retention belong to the panel.
