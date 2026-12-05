import type { MatchImportRequest, MatchItem, MatchListResult, ProgressMessage } from "../../../shared/types/index.js";

export interface MatchImportState {
  rows: MatchItem[];
  page: number;
  total: number;
  hasNext: boolean;
  loading: boolean;
  listError: string;
  importError: string;
  importedCount: number;
  importingID: number | null;
  percent: number | null;
}

export function createMatchImportState(): MatchImportState {
  return {
    rows: [], page: 1, total: 0, hasNext: false, loading: false,
    listError: "", importError: "", importedCount: 0, importingID: null, percent: null,
  };
}

interface MatchImportRuntime {
  list(page: number): Promise<MatchListResult>;
  importMatch(request: MatchImportRequest): Promise<string[]>;
  onImported(paths: string[]): void;
}

function errorText(error: unknown): string {
  return error instanceof Error ? error.message : String(error);
}

// Page-scoped controller. Disposing suppresses all late writes/callbacks, not
// the backend's workspace-owned download; revisiting can import its cache.
export function createMatchImportCore(state: MatchImportState, runtime: MatchImportRuntime) {
  let disposed = false;
  let listVersion = 0;

  async function loadPage(page = 1) {
    if (disposed) return;
    const version = ++listVersion;
    state.loading = true;
    state.listError = "";
    try {
      const result = await runtime.list(Math.max(1, page));
      if (disposed || version !== listVersion) return;
      state.rows = result.data;
      state.page = result.page;
      state.total = result.total;
      state.hasNext = result.hasNext;
    } catch (error: unknown) {
      if (disposed || version !== listVersion) return;
      state.listError = errorText(error);
    } finally {
      if (!disposed && version === listVersion) state.loading = false;
    }
  }

  async function importMatch(row: MatchItem) {
    if (disposed || state.importingID !== null || !row.demo_link || row.match_id <= 0) return;
    state.importingID = row.match_id;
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
        state.percent = null;
      }
    }
  }

  function onProgress(progress: ProgressMessage) {
    if (disposed || state.importingID === null || progress.component_id !== `match_import_${state.importingID}`) return;
    state.percent = progress.active && !progress.indeterminate && Number.isFinite(progress.percent)
      ? Math.max(0, Math.min(100, Math.round(progress.percent))) : null;
  }

  function dispose() {
    disposed = true;
    listVersion++;
  }

  return { loadPage, importMatch, onProgress, dispose };
}
