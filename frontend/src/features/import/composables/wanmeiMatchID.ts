// Mirrors `internal/wanmei/client.go:ExtractNumericMatchID` step for step:
// basename after the last slash wins over any directory segment (a dated
// path like `/20261209/<id>.zip` yields the file's ID, not the date), then
// `.zip`/`.dem` suffixes, then cut at the first `_`, then take what follows
// the last `@`. Only used for the import page's own inline progress/dedupe
// keys; the topbar tray keys rows by the backend's component ID directly.
export function normalizeWanmeiMatchID(raw: string): string {
  const original = String(raw || "").trim();
  if (!original) return "";

  let value = original;
  const slashIndex = value.lastIndexOf("/");
  if (slashIndex >= 0 && slashIndex < value.length - 1) {
    value = value.slice(slashIndex + 1);
  }
  if (value.endsWith(".zip")) value = value.slice(0, -".zip".length);
  if (value.endsWith(".dem")) value = value.slice(0, -".dem".length);
  const underscoreIndex = value.indexOf("_");
  if (underscoreIndex >= 0) value = value.slice(0, underscoreIndex);
  const atIndex = value.lastIndexOf("@");
  if (atIndex >= 0 && atIndex < value.length - 1) {
    value = value.slice(atIndex + 1);
  }
  value = value.trim();
  if (/^\d+$/.test(value)) return value;

  // The backend rejects anything else; keep the page's previous tolerant
  // keys for such inputs so list dedupe/progress matching keep working.
  const prefixed = /^pvp@(\d{8,})$/i.exec(original);
  if (prefixed) return prefixed[1];
  const direct = /^(\d{8,})$/.exec(original);
  if (direct) return direct[1];
  const fromURL = /\/(\d{8,})_0\.dem(?:$|\?)/i.exec(original);
  if (fromURL) return fromURL[1];
  const all = original.match(/\d{8,}/g);
  if (all && all.length > 0) return all[0];
  return original.toLowerCase();
}
