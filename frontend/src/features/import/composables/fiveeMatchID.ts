// The tray row and the backend's `fivee_import_<id>` progress event must agree
// on the match ID, otherwise a finished import leaves a running row behind.
// This mirrors `internal/fivee/client.go:extractMatchID`: prefer the basename of
// a URL, strip archive suffixes, then take the first `g<digits>-<slug>` token.
const MATCH_ID_PATTERN = /g\d+(?:-[a-z0-9]+)+/i;

function trimSuffixCaseInsensitive(value: string, suffix: string): string {
  if (value.length < suffix.length) return value;
  if (value.slice(value.length - suffix.length).toLowerCase() !== suffix) return value;
  return value.slice(0, value.length - suffix.length);
}

// Go's url.Parse decodes percent-escapes into Path before path.Base runs, so
// `%67123-abc.zip` parses as `g123-abc.zip` there. URL.pathname and plain
// strings keep the escapes, hence the single decode here.
function decodePathOnce(value: string): string {
  try {
    return decodeURIComponent(value);
  } catch {
    return value;
  }
}

function basenameOf(value: string): string {
  try {
    const parsed = new URL(value);
    const segments = decodePathOnce(parsed.pathname).split("/").filter(Boolean);
    return segments.length > 0 ? segments[segments.length - 1] : "";
  } catch {
    // Not an absolute URL; fall back to plain slash handling like path.Base.
    if (!value.includes("/")) return decodePathOnce(value);
    return decodePathOnce(value.slice(value.lastIndexOf("/") + 1));
  }
}

// Returns the normalized match ID, or the trimmed lowercased candidate when no
// ID pattern is present (the backend rejects those, but the list rows and the
// manual input keep their previous tolerant behaviour).
export function normalizeFiveEMatchID(raw: string): string {
  const original = String(raw || "").trim();
  if (!original) return "";

  let candidate = basenameOf(original).trim();
  const queryIndex = candidate.indexOf("?");
  if (queryIndex >= 0) candidate = candidate.slice(0, queryIndex);
  candidate = trimSuffixCaseInsensitive(candidate, ".zip");
  candidate = trimSuffixCaseInsensitive(candidate, ".dem");

  const demoIndex = candidate.toLowerCase().indexOf("_de_");
  if (demoIndex > 0) candidate = candidate.slice(0, demoIndex);
  const underscoreIndex = candidate.indexOf("_");
  if (underscoreIndex > 0 && candidate.toLowerCase().startsWith("g")) {
    candidate = candidate.slice(0, underscoreIndex);
  }

  const fromCandidate = MATCH_ID_PATTERN.exec(candidate);
  if (fromCandidate) return fromCandidate[0].trim().toLowerCase();
  const fromOriginal = MATCH_ID_PATTERN.exec(original);
  if (fromOriginal) return fromOriginal[0].trim().toLowerCase();
  return candidate.toLowerCase();
}
