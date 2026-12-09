import { computed, reactive } from "vue";
import type { ProgressMessage } from "@/shared/types";
import { sortDownloadTasks, summarizeDownloadTasks } from "./downloadsCore";
import {
  applyDownloadProgressIn,
  createDownloadTable,
  downloadTableEntries,
  pruneFinishedDownloadsIn,
  resetDownloadTable,
} from "./downloadsTable";

// A finished task stays visible for a moment so a user who started a download
// and navigated away still sees the outcome; running tasks are never dropped.
const RETAIN_FINISHED_MS = 8000;

const table = reactive(createDownloadTable());

// Feeds one `download_progress` event into the table. Events for startup
// components are ignored here; the startup wizard keeps its own progress map.
export function applyDownloadProgress(progress: ProgressMessage): void {
  applyDownloadProgressIn(table, progress);
}

export function pruneFinishedDownloads(now: number = Date.now()): void {
  pruneFinishedDownloadsIn(table, now, RETAIN_FINISHED_MS);
}

// A workspace switch cancels nothing on the backend, but its tasks no longer
// belong to the visible workspace, so the tray must start empty.
export function resetDownloadsForWorkspace(): void {
  resetDownloadTable(table);
}

export function useDownloads() {
  const tasks = computed(() => sortDownloadTasks(downloadTableEntries(table)));
  const summary = computed(() => summarizeDownloadTasks(tasks.value));
  // Badge count: only tasks in the downloading stage, not every running
  // row (preparing/extracting/finalizing keep their own per-row text).
  const transferringCount = computed(() => summary.value.transferring);
  return {
    tasks,
    summary,
    transferringCount,
    pruneFinishedDownloads,
    resetDownloadsForWorkspace,
  };
}
