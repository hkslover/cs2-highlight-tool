import type { ProgressMessage } from "../../shared/types/index.js";

// Every demo import path (perfect world, 5E, Steam official, pro matches) emits
// the same `download_progress` event and differs only by this component ID
// prefix. Startup component downloads reuse the event name with plain IDs
// (`hlae`, `plugin`, `ffmpeg`, `cs2`, `self_update`), so anything not matching
// one of these prefixes is not a demo download and stays out of the tray.
//
// The tray is a pure view of those events, keyed by the backend's own
// component ID: the frontend pre-registers nothing, derives no match ID and
// holds no per-request handle. The backend closes each row with a terminal
// `finished` event carrying the same component ID, so event-to-task
// association never depends on arrival order or a Promise receipt.
export type DownloadPlatform = "wanmei" | "5e" | "steam" | "matches";

export type DownloadStatus = "running" | "success" | "failed";

export type DownloadStage = "preparing" | "downloading" | "extracting" | "finalizing";

export interface DownloadProgressPrefix {
  platform: DownloadPlatform;
  prefix: string;
}

export const DOWNLOAD_PROGRESS_PREFIXES: ReadonlyArray<DownloadProgressPrefix> = [
  { platform: "wanmei", prefix: "wanmei_import_" },
  { platform: "5e", prefix: "fivee_import_" },
  { platform: "steam", prefix: "steam_import_" },
  { platform: "matches", prefix: "match_import_" },
];

export interface DownloadIdentity {
  componentId: string;
  platform: DownloadPlatform;
  matchId: string;
}

export interface DownloadTask extends DownloadIdentity {
  // Unique key within the table: the component ID for the shared download
  // row, or componentId#requestId for one caller's resolution-phase row.
  rowId: string;
  // Empty for shared-download rows (owned by the coordinator task); set for
  // per-caller resolution rows (Steam address resolution), which must never
  // advance or close the shared row.
  requestId: string;
  title: string;
  percent: number | null;
  indeterminate: boolean;
  stage: DownloadStage;
  status: DownloadStatus;
  startedAt: number;
  finishedAt: number | null;
  error: string;
}

export interface DownloadSummary {
  running: number;
  // Subset of running tasks whose stage is actively transferring bytes.
  // The topbar badge and the tray's "N downloading" summary count only
  // these; preparing/extracting/finalizing rows keep their own stage text
  // but are not "downloading" yet/anymore.
  transferring: number;
  succeeded: number;
  failed: number;
  percent: number | null;
  indeterminate: boolean;
}

const KNOWN_STAGES: ReadonlyArray<DownloadStage> = [
  "preparing",
  "downloading",
  "extracting",
  "finalizing",
];

// Backend stage names that are not tray stages. `resolving` is the pro match
// pipeline asking HLTV for the archive, which reads as "preparing" here.
const STAGE_ALIASES: Record<string, DownloadStage> = {
  resolving: "preparing",
};

// Whether a download_progress component ID belongs to a demo import (and
// therefore to the tray) rather than the startup wizard. AppShell uses this
// to route each event to exactly one consumer.
export function isDemoDownloadComponentId(componentId: string): boolean {
  return parseDownloadComponentId(componentId) !== null;
}

// Resolves the owning platform and match ID from a progress component ID.
// Returns null for startup component progress and malformed IDs.
export function parseDownloadComponentId(componentId: string): DownloadIdentity | null {
  const id = String(componentId || "").trim();
  if (!id) return null;
  for (const entry of DOWNLOAD_PROGRESS_PREFIXES) {
    if (!id.startsWith(entry.prefix)) continue;
    const matchId = id.slice(entry.prefix.length).trim();
    if (!matchId) return null;
    return { componentId: id, platform: entry.platform, matchId };
  }
  return null;
}

export function clampDownloadPercent(value: number): number | null {
  if (!Number.isFinite(value)) return null;
  return Math.max(0, Math.min(100, Math.round(value)));
}

// `active=false` (without `finished`) is the pulse `internal/download` emits
// when its byte transfer stops and the caller moves on to unpacking or
// committing. It is not a terminal signal: only the backend's `finished`
// event closes a task.
//
// Stage and percent are independent. The downloader emits an initial
// `active=true, indeterminate=true` pulse before the response headers are in,
// and never reports a percentage at all when `Content-Length` is missing, so an
// active event without an explicit stage means the transfer is already running.
// The percentage availability only decides how the bar is drawn.
export function resolveDownloadStage(progress: Pick<ProgressMessage, "active" | "indeterminate" | "stage">): DownloadStage {
  const raw = String(progress.stage || "").trim();
  if (raw) {
    const alias = STAGE_ALIASES[raw];
    if (alias) return alias;
    if ((KNOWN_STAGES as ReadonlyArray<string>).includes(raw)) return raw as DownloadStage;
  }
  if (!progress.active) return "finalizing";
  return "downloading";
}

// Row key for one progress stream: shared downloads key by component ID
// alone; a caller-scoped phase (Steam resolution) keys by component + its
// request ID so concurrent callers of the same match never share a row.
export function downloadTaskRowId(componentId: string, requestId?: string): string {
  const scope = String(requestId || "").trim();
  return scope ? `${componentId}#${scope}` : componentId;
}

export function createDownloadTask(
  identity: DownloadIdentity,
  now: number,
  title?: string,
  requestId?: string,
): DownloadTask {
  const trimmed = String(title || "").trim();
  const scope = String(requestId || "").trim();
  return {
    ...identity,
    rowId: downloadTaskRowId(identity.componentId, scope),
    requestId: scope,
    title: trimmed || identity.matchId,
    percent: null,
    indeterminate: true,
    stage: "preparing",
    status: "running",
    startedAt: now,
    finishedAt: null,
    error: "",
  };
}

// Merges one non-terminal progress event into a running task. A finished task
// is immutable here; the table decides whether an event revives it (a new
// attempt of the same match) or is a late pulse of the finished attempt.
export function mergeDownloadProgress(task: DownloadTask, progress: ProgressMessage): DownloadTask {
  if (task.status !== "running") return task;
  if (!progress.active) {
    return { ...task, stage: "finalizing" };
  }
  const indeterminate = !!progress.indeterminate;
  return {
    ...task,
    indeterminate,
    percent: indeterminate ? null : (clampDownloadPercent(progress.percent) ?? task.percent),
    stage: resolveDownloadStage(progress),
  };
}

export function finishDownloadTask(
  task: DownloadTask,
  ok: boolean,
  error: string,
  now: number,
): DownloadTask {
  if (task.status !== "running") return task;
  return {
    ...task,
    status: ok ? "success" : "failed",
    stage: "finalizing",
    indeterminate: false,
    percent: ok ? 100 : task.percent,
    finishedAt: now,
    error: ok ? "" : String(error || "").trim(),
  };
}

export function sortDownloadTasks(tasks: ReadonlyArray<DownloadTask>): DownloadTask[] {
  return [...tasks].sort((left, right) => {
    const leftRunning = left.status === "running";
    const rightRunning = right.status === "running";
    if (leftRunning !== rightRunning) return leftRunning ? -1 : 1;
    if (leftRunning) return left.startedAt - right.startedAt;
    return (right.finishedAt ?? 0) - (left.finishedAt ?? 0);
  });
}

// Running tasks are always kept; finished ones only during the tray's short
// "just completed" window, so a long session cannot grow the list unbounded.
export function pruneDownloadTasks(
  tasks: ReadonlyArray<DownloadTask>,
  now: number,
  retainFinishedMs: number,
): DownloadTask[] {
  return tasks.filter((task) => {
    if (task.status === "running") return true;
    if (task.finishedAt === null) return false;
    return now - task.finishedAt < retainFinishedMs;
  });
}

export function summarizeDownloadTasks(tasks: ReadonlyArray<DownloadTask>): DownloadSummary {
  let running = 0;
  let transferring = 0;
  let succeeded = 0;
  let failed = 0;
  let percentSum = 0;
  let determinate = 0;
  let indeterminate = false;
  for (const task of tasks) {
    if (task.status === "success") {
      succeeded++;
      continue;
    }
    if (task.status === "failed") {
      failed++;
      continue;
    }
    running++;
    if (task.stage === "downloading") transferring++;
    if (task.percent === null) {
      indeterminate = true;
      continue;
    }
    determinate++;
    percentSum += task.percent;
  }
  return {
    running,
    transferring,
    succeeded,
    failed,
    // One task with an unknown size makes any total a guess, so report none
    // rather than an average that silently skips it.
    percent: indeterminate || determinate === 0 ? null : Math.round(percentSum / determinate),
    indeterminate: indeterminate || determinate === 0,
  };
}
