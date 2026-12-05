import type { MatchImportRequest, MatchItem, MatchListResult, ProgressMessage } from "../../../shared/types/index.js";

export type MatchImportStage = "idle" | "preparing" | "resolving" | "downloading" | "extracting";

export interface MatchImportState {
  rows: MatchItem[];
  page: number;
  total: number;
  totalPages: number;
  hasNext: boolean;
  loading: boolean;
  listError: string;
  importError: string;
  importedCount: number;
  importingID: number | null;
  importStage: MatchImportStage;
  percent: number | null;
}

export interface MatchListCache {
  pages: Map<number, MatchListResult>;
  currentPage: number;
}

export function createMatchImportState(): MatchImportState {
  return {
    rows: [], page: 1, total: 0, totalPages: 0, hasNext: false, loading: false,
    listError: "", importError: "", importedCount: 0, importingID: null, importStage: "idle", percent: null,
  };
}

export function createMatchListCache(): MatchListCache {
  return {
    pages: new Map<number, MatchListResult>(),
    currentPage: 1,
  };
}

export function clearMatchListCache(cache: MatchListCache): void {
  cache.pages.clear();
  cache.currentPage = 1;
}

interface MatchImportRuntime {
  list(page: number): Promise<MatchListResult>;
  importMatch(request: MatchImportRequest): Promise<string[]>;
  onImported(paths: string[]): void;
}

function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

function resolveImportStage(progress: ProgressMessage): MatchImportStage | null {
  if (!progress.active) return null;
  if (progress.stage === "resolving" || progress.stage === "downloading" || progress.stage === "extracting") {
    return progress.stage;
  }
  if (!progress.indeterminate) return "downloading";
  if (Number.isFinite(progress.percent) && progress.percent >= 100) return "extracting";
  return "resolving";
}

function pad2(n: number): string {
  return String(n).padStart(2, "0");
}

function localDateKey(date: Date): string {
  return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())}`;
}

export function formatMatchTime(row: Pick<MatchItem, "match_time" | "match_date">): string {
  const date = new Date(row.match_time);
  if (!Number.isFinite(date.getTime())) {
    return row.match_date || "";
  }
  return `${localDateKey(date)} ${pad2(date.getHours())}:${pad2(date.getMinutes())}`;
}

export function formatMatchClock(row: Pick<MatchItem, "match_time" | "match_date">): string {
  const date = new Date(row.match_time);
  if (!Number.isFinite(date.getTime())) {
    return "--:--";
  }
  return `${pad2(date.getHours())}:${pad2(date.getMinutes())}`;
}

export interface MatchDateGroup {
  key: string;
  kind: "today" | "yesterday" | "date";
  shortDate: string;
  rows: MatchItem[];
}

export function groupMatchesByDate(rows: MatchItem[], now: Date = new Date()): MatchDateGroup[] {
  const todayKey = localDateKey(now);
  const yesterday = new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1);
  const yesterdayKey = localDateKey(yesterday);
  const groups = new Map<string, MatchDateGroup>();

  for (const row of rows) {
    const parsed = new Date(row.match_time);
    const valid = Number.isFinite(parsed.getTime());
    const key = valid ? localDateKey(parsed) : (row.match_date || "").trim() || "unknown";
    let group = groups.get(key);
    if (!group) {
      let kind: MatchDateGroup["kind"] = "date";
      if (key === todayKey) kind = "today";
      else if (key === yesterdayKey) kind = "yesterday";
      const shortDate = valid
        ? `${pad2(parsed.getMonth() + 1)}-${pad2(parsed.getDate())}`
        : key === "unknown"
          ? "—"
          : key;
      group = { key, kind, shortDate, rows: [] };
      groups.set(key, group);
    }
    group.rows.push(row);
  }
  return [...groups.values()];
}

export function parseMatchScore(score: string): { left: string; right: string } | null {
  const match = /^\s*(\d+)\s*[-:]\s*(\d+)\s*$/.exec(score || "");
  if (!match) return null;
  return { left: match[1], right: match[2] };
}

export function resolveMatchWinnerSide(
  row: Pick<MatchItem, "team1" | "team2" | "winner" | "score">,
): "team1" | "team2" | null {
  const winner = (row.winner || "").trim().toLowerCase();
  const team1 = (row.team1 || "").trim().toLowerCase();
  const team2 = (row.team2 || "").trim().toLowerCase();
  if (winner) {
    const matchesTeam1 = !!team1 && winner === team1;
    const matchesTeam2 = !!team2 && winner === team2;
    if (matchesTeam1 && !matchesTeam2) return "team1";
    if (matchesTeam2 && !matchesTeam1) return "team2";
  }
  const parsed = parseMatchScore(row.score);
  if (!parsed) return null;
  const left = Number(parsed.left);
  const right = Number(parsed.right);
  if (left > right) return "team1";
  if (right > left) return "team2";
  return null;
}

// Page-scoped controller backed by an optional shared list cache. Disposing
// suppresses all late writes/callbacks, not the backend's workspace-owned
// download; revisiting hydrates cached pages without re-fetching.
export function createMatchImportCore(
  state: MatchImportState,
  runtime: MatchImportRuntime,
  cache: MatchListCache = createMatchListCache(),
) {
  let disposed = false;
  let listVersion = 0;

  function applyPageResult(result: MatchListResult) {
    state.rows = result.data;
    state.page = result.page;
    state.total = result.total;
    state.totalPages = result.totalPages;
    state.hasNext = result.hasNext;
  }

  async function ensureLoaded() {
    if (disposed) return;
    const cached = cache.pages.get(cache.currentPage);
    if (cached) {
      applyPageResult(cached);
      state.listError = "";
      state.loading = false;
      return;
    }
    await loadPage(cache.currentPage);
  }

  async function loadPage(page = 1, options?: { force?: boolean }) {
    if (disposed) return;
    const targetPage = Math.max(1, page);
    if (!options?.force) {
      const cached = cache.pages.get(targetPage);
      if (cached) {
        listVersion++;
        cache.currentPage = targetPage;
        applyPageResult(cached);
        state.listError = "";
        state.loading = false;
        return;
      }
    }
    const version = ++listVersion;
    state.loading = true;
    state.listError = "";
    try {
      const result = await runtime.list(targetPage);
      if (disposed || version !== listVersion) return;
      cache.pages.set(result.page, result);
      cache.currentPage = result.page;
      applyPageResult(result);
    } catch (error: unknown) {
      if (disposed || version !== listVersion) return;
      state.listError = errorText(error);
    } finally {
      if (!disposed && version === listVersion) state.loading = false;
    }
  }

  async function refresh() {
    if (disposed) return;
    clearMatchListCache(cache);
    await loadPage(1, { force: true });
  }

  async function importMatch(row: MatchItem) {
    if (disposed || state.importingID !== null || !row.demo_link || row.match_id <= 0) return;
    state.importingID = row.match_id;
    state.importStage = "preparing";
    state.percent = null;
    state.importError = "";
    state.importedCount = 0;
    // Freeze the selected row rather than depending on subsequent list pages.
    const request: MatchImportRequest = {
      match_id: row.match_id, demo_link: row.demo_link, match_url: row.url,
    };
    try {
      const paths = await runtime.importMatch(request);
      if (disposed) return;
      const uniquePaths = [...new Set(paths)];
      if (uniquePaths.length > 0) {
        runtime.onImported(uniquePaths);
        state.importedCount = uniquePaths.length;
      }
    } catch (error: unknown) {
      if (!disposed) state.importError = errorText(error);
    } finally {
      if (!disposed) {
        state.importingID = null;
        state.importStage = "idle";
        state.percent = null;
      }
    }
  }

  function onProgress(progress: ProgressMessage) {
    if (disposed || state.importingID === null || progress.component_id !== `match_import_${state.importingID}`) return;
    if (!progress.active) {
      state.percent = null;
      return;
    }
    const nextStage = resolveImportStage(progress);
    if (nextStage) {
      state.importStage = nextStage;
    }
    state.percent = !progress.indeterminate && Number.isFinite(progress.percent)
      ? Math.max(0, Math.min(100, Math.round(progress.percent)))
      : null;
  }

  function dispose() {
    disposed = true;
    listVersion++;
  }

  return { ensureLoaded, loadPage, refresh, importMatch, onProgress, dispose };
}
