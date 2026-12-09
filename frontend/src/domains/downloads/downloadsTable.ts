import type { ProgressMessage } from "../../shared/types/index.js";
import {
  createDownloadTask,
  downloadTaskRowId,
  finishDownloadTask,
  mergeDownloadProgress,
  parseDownloadComponentId,
  pruneDownloadTasks,
  type DownloadTask,
} from "./downloadsCore.js";

// Deliberately small: the tray only needs the recent past, and running tasks
// are always kept by eviction.
const MAX_TASKS = 32;

export interface DownloadTable {
  tasks: Record<string, DownloadTask>;
}

export function createDownloadTable(): DownloadTable {
  return { tasks: {} };
}

export function downloadTableEntries(table: DownloadTable): DownloadTask[] {
  return Object.values(table.tasks);
}

function evictOverflow(table: DownloadTable): void {
  const all = downloadTableEntries(table);
  if (all.length <= MAX_TASKS) return;
  const removable = all
    .filter((task) => task.status !== "running")
    .sort((left, right) => (left.finishedAt ?? 0) - (right.finishedAt ?? 0));
  for (let index = 0; index < all.length - MAX_TASKS && index < removable.length; index++) {
    delete table.tasks[removable[index].rowId];
  }
}

// One progress event, one row, keyed by the backend's component ID — plus,
// when the event carries a request ID (Steam address resolution), that
// request ID. The two row kinds never interact:
// - shared-download events (no request ID) are emitted only by the
//   coordinator task, which exclusively owns the shared row's
//   started/terminal events;
// - resolution events (request ID set) belong to a single caller and only
//   ever touch that caller's resolution row, so a late resolution failure
//   cannot close a successful download row, and a late joiner's
//   "preparing" cannot reset the shared row's percent back to preparing.
//
// Shared rows: the backend emits a `started` event (`active=true`,
// indeterminate) at the top of every real attempt inside its coordinator
// closure — cache hits included — always paired with exactly one
// `finished` event. So:
// - a finished shared row receiving `active=true` is a new attempt of the
//   same match and revives as a fresh running row (fresh clocks);
// - a finished shared row receiving `active=false` is its late stop pulse
//   and is ignored, as is a repeat `finished` with no new start;
// - an unknown ID with only a stop pulse is a stray late pulse and is
//   ignored instead of stranding a phantom row. (Defensively, a lone
//   `finished` for an unknown shared ID still creates a finished row.)
//
// Resolution rows: a successful resolution hands off to the shared download
// row, so its row is dropped; a failed resolution finishes its own row.
export function applyDownloadProgressIn(
  table: DownloadTable,
  progress: ProgressMessage,
  now: number = Date.now(),
): void {
  const componentId = String(progress.component_id || "").trim();
  const identity = parseDownloadComponentId(componentId);
  if (!identity) return;
  const requestId = String(progress.request_id || "").trim();
  const rowId = downloadTaskRowId(componentId, requestId);
  const existing = table.tasks[rowId];

  if (progress.finished) {
    const errorText = String(progress.error || "").trim();
    if (requestId) {
      if (!errorText) {
        delete table.tasks[rowId];
        return;
      }
      if (existing && existing.status !== "running") return;
      const base = existing ?? createDownloadTask(identity, now, undefined, requestId);
      table.tasks[rowId] = finishDownloadTask(base, false, errorText, now);
      evictOverflow(table);
      return;
    }
    if (existing && existing.status !== "running") return;
    const base = existing ?? createDownloadTask(identity, now);
    table.tasks[rowId] = finishDownloadTask(base, !errorText, errorText, now);
    evictOverflow(table);
    return;
  }

  if (!existing) {
    if (!progress.active) return;
    table.tasks[rowId] = mergeDownloadProgress(
      createDownloadTask(identity, now, undefined, requestId),
      progress,
    );
    evictOverflow(table);
    return;
  }

  if (existing.status !== "running") {
    if (!progress.active) return;
    const revived = createDownloadTask(identity, now, existing.title, existing.requestId);
    table.tasks[rowId] = mergeDownloadProgress(revived, progress);
    return;
  }

  table.tasks[rowId] = mergeDownloadProgress(existing, progress);
}

export function pruneFinishedDownloadsIn(table: DownloadTable, now: number, retainMs: number): void {
  const kept = pruneDownloadTasks(downloadTableEntries(table), now, retainMs);
  if (kept.length === downloadTableEntries(table).length) return;
  const alive = new Set(kept.map((task) => task.rowId));
  for (const rowId of Object.keys(table.tasks)) {
    if (!alive.has(rowId)) delete table.tasks[rowId];
  }
}

// Clearing the table is all a workspace switch needs: there are no counters
// or handles left behind for a late receipt to reuse, and the backend stops
// emitting progress for the closed workspace's imports.
export function resetDownloadTable(table: DownloadTable): void {
  for (const rowId of Object.keys(table.tasks)) delete table.tasks[rowId];
}
