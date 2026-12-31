export function demo(at, days) {
  const from = new Date(at);
  from.setHours(0, 0, 0, 0);
  from.setDate(from.getDate() - days + 1);
  const date = offset => new Date(at - offset * 86400000).toISOString().slice(0, 10);
  return {
    limits: {
      checked: at - 120000,
      rows: [
        { group: "ChatGPT / Codex", name: "Codex", hours: 168, left: 18, reset: at + 2400000 },
        { group: "ChatGPT / Codex", name: "Codex", hours: 5, left: 0, reset: at + 7200000 },
      ],
    },
    codex: {
      checked: at - 480000,
      rows: [[date(1), 12500], [date(2), 9100], [date(3), 0]],
    },
    opencode: {
      checked: at, from: +from, to: at, last: at - 30000 >= +from ? at - 30000 : at,
      rows: days === 1
        ? [["tokenrouter", 1200, 180, 50, 800, null], ["opencode-go", 300, 90, 12, 10, null]]
        : [["tokenrouter", 8500, 1420, 250, 4300, null], ["opencode-go", 2100, 670, 82, 130, null]],
    },
  };
}
