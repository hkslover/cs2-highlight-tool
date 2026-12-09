import assert from "node:assert/strict";
import test from "node:test";
import {
  DOWNLOAD_PROGRESS_PREFIXES,
  createDownloadTask,
  downloadTaskRowId,
  finishDownloadTask,
  isDemoDownloadComponentId,
  mergeDownloadProgress,
  parseDownloadComponentId,
  pruneDownloadTasks,
  resolveDownloadStage,
  sortDownloadTasks,
  summarizeDownloadTasks,
} from "../node_modules/.cache/cs2-highlight-tool-backend-tests/domains/downloads/downloadsCore.js";

function identity(componentId) {
  const parsed = parseDownloadComponentId(componentId);
  assert.ok(parsed, `expected ${componentId} to parse`);
  return parsed;
}

test("recognizes every import prefix and ignores startup component progress", () => {
  assert.equal(DOWNLOAD_PROGRESS_PREFIXES.length, 4);
  assert.deepEqual(identity("wanmei_import_12345678"), {
    componentId: "wanmei_import_12345678",
    platform: "wanmei",
    matchId: "12345678",
  });
  assert.equal(identity("fivee_import_9988").platform, "5e");
  assert.equal(identity("steam_import_4242").platform, "steam");
  assert.equal(identity("match_import_777").platform, "matches");

  for (const startupId of ["hlae", "plugin", "ffmpeg", "cs2", "self_update", "wanmei_import_", ""]) {
    assert.equal(parseDownloadComponentId(startupId), null, `${startupId} must not be a demo download`);
  }
});

test("the routing predicate separates import events from startup progress", () => {
  for (const importId of ["wanmei_import_1", "fivee_import_g1-x", "steam_import_4242", "match_import_777"]) {
    assert.equal(isDemoDownloadComponentId(importId), true, `${importId} belongs to the tray`);
  }
  for (const startupId of ["hlae", "plugin", "ffmpeg", "cs2", "self_update", "", "steam_import_"]) {
    assert.equal(isDemoDownloadComponentId(startupId), false, `${startupId} belongs to the wizard`);
  }
});

test("a fresh task starts indeterminate with no progress event yet", () => {
  const task = createDownloadTask(identity("match_import_777"), 1000, "  ");
  assert.equal(task.title, "777");
  assert.equal(task.status, "running");
  assert.equal(task.stage, "preparing");
  assert.equal(task.percent, null);
  assert.equal(task.indeterminate, true);
  assert.equal(task.startedAt, 1000);

  assert.equal(createDownloadTask(identity("match_import_777"), 1000, "NAVI vs FaZe").title, "NAVI vs FaZe");
});

test("shared rows key by component ID, request-scoped rows by component plus request", () => {
  const shared = createDownloadTask(identity("steam_import_4242"), 1000);
  assert.equal(shared.rowId, "steam_import_4242");
  assert.equal(shared.requestId, "");

  const scoped = createDownloadTask(identity("steam_import_4242"), 1000, undefined, "req-1");
  assert.equal(scoped.rowId, "steam_import_4242#req-1");
  assert.equal(scoped.requestId, "req-1");
  assert.equal(downloadTaskRowId("steam_import_4242", "req-1"), scoped.rowId);
  assert.notEqual(scoped.rowId, shared.rowId);
});

test("merges determinate progress and clamps it", () => {
  const task = createDownloadTask(identity("wanmei_import_1"), 1000);
  const merged = mergeDownloadProgress(
    task,
    { component_id: "wanmei_import_1", active: true, percent: 41.6, indeterminate: false },
  );
  assert.equal(merged.percent, 42);
  assert.equal(merged.indeterminate, false);
  assert.equal(merged.stage, "downloading");

  const clamped = mergeDownloadProgress(
    merged,
    { component_id: "wanmei_import_1", active: true, percent: 140, indeterminate: false },
  );
  assert.equal(clamped.percent, 100);
});

test("an indeterminate pulse clears the percent instead of faking zero", () => {
  const task = createDownloadTask(identity("steam_import_1"), 1000);
  const merged = mergeDownloadProgress(
    task,
    { component_id: "steam_import_1", active: true, percent: 12, indeterminate: true },
  );
  assert.equal(merged.percent, null);
  assert.equal(merged.indeterminate, true);
  // A transfer without Content-Length is still a transfer: the unknown size
  // drives the bar style, not the stage label.
  assert.equal(merged.stage, "downloading");
});

test("the download stop pulse is not a terminal state", () => {
  const task = createDownloadTask(identity("match_import_5"), 1000);
  const downloading = mergeDownloadProgress(
    task,
    { component_id: "match_import_5", active: true, percent: 100, indeterminate: false, stage: "downloading" },
  );
  const stopped = mergeDownloadProgress(
    downloading,
    { component_id: "match_import_5", active: false, percent: 0, indeterminate: false },
  );
  assert.equal(stopped.status, "running");
  assert.equal(stopped.stage, "finalizing");
  assert.equal(stopped.percent, 100);
});

test("backend stage names map onto tray stages", () => {
  assert.equal(resolveDownloadStage({ active: true, indeterminate: true, stage: "resolving" }), "preparing");
  assert.equal(resolveDownloadStage({ active: true, indeterminate: true, stage: "preparing" }), "preparing");
  assert.equal(resolveDownloadStage({ active: true, indeterminate: false, stage: "extracting" }), "extracting");
  assert.equal(resolveDownloadStage({ active: false, indeterminate: false, stage: "" }), "finalizing");
  assert.equal(resolveDownloadStage({ active: true, indeterminate: false, stage: "" }), "downloading");
  assert.equal(
    resolveDownloadStage({ active: true, indeterminate: true, stage: "" }),
    "downloading",
    "an active transfer without an explicit stage must not read as preparing",
  );
});

test("a finished task ignores late progress events", () => {
  const task = createDownloadTask(identity("fivee_import_9"), 1000);
  const finished = finishDownloadTask(task, true, "", 2000);
  assert.equal(finished.status, "success");
  assert.equal(finished.percent, 100);
  assert.equal(finished.finishedAt, 2000);

  const late = mergeDownloadProgress(
    finished,
    { component_id: "fivee_import_9", active: true, percent: 30, indeterminate: false },
  );
  assert.equal(late.status, "success");
  assert.equal(late.percent, 100);
});

test("a failure keeps the last known percent and the error text", () => {
  const task = createDownloadTask(identity("fivee_import_9"), 1000);
  const progressed = mergeDownloadProgress(
    task,
    { component_id: "fivee_import_9", active: true, percent: 37, indeterminate: false },
  );
  const failed = finishDownloadTask(progressed, false, "HLTV 403", 2000);
  assert.equal(failed.status, "failed");
  assert.equal(failed.percent, 37);
  assert.equal(failed.error, "HLTV 403");
  const again = finishDownloadTask(failed, true, "", 3000);
  assert.equal(again.status, "failed", "a second terminal write must not overwrite the first");
});

test("orders running tasks first, then the most recently finished", () => {
  const runningLate = { ...createDownloadTask(identity("match_import_2"), 5000) };
  const runningEarly = { ...createDownloadTask(identity("match_import_1"), 1000) };
  const doneOld = finishDownloadTask(createDownloadTask(identity("match_import_3"), 500), true, "", 3000);
  const doneNew = finishDownloadTask(createDownloadTask(identity("match_import_4"), 600), false, "boom", 9000);

  const sorted = sortDownloadTasks([doneOld, runningLate, doneNew, runningEarly]);
  assert.deepEqual(
    sorted.map((task) => task.componentId),
    ["match_import_1", "match_import_2", "match_import_4", "match_import_3"],
  );
});

test("finished rows expire but running ones never do", () => {
  const running = createDownloadTask(identity("match_import_1"), 1000);
  const done = finishDownloadTask(createDownloadTask(identity("match_import_2"), 1000), true, "", 2000);
  const kept = pruneDownloadTasks([running, done], 5000, 8000);
  assert.deepEqual(kept.map((task) => task.componentId), ["match_import_1", "match_import_2"]);

  const dropped = pruneDownloadTasks([running, done], 12000, 8000);
  assert.deepEqual(dropped.map((task) => task.componentId), ["match_import_1"]);
});

// The badge/summary count must reflect bytes in flight only: one file
// transferring alongside rows in other stages still reads as one download.
test("only the downloading stage counts as transferring", () => {
  const pulse = (id, progress) =>
    mergeDownloadProgress(createDownloadTask(identity(id), 1000), progress);
  const preparing = createDownloadTask(identity("steam_import_1"), 1000);
  const transferring = pulse("steam_import_2", { component_id: "steam_import_2", active: true, percent: null, indeterminate: true });
  const extracting = pulse("steam_import_3", { component_id: "steam_import_3", active: true, percent: 100, indeterminate: true, stage: "extracting" });
  const finalizing = pulse("steam_import_4", { component_id: "steam_import_4", active: false, percent: 0, indeterminate: false });
  const summary = summarizeDownloadTasks([preparing, transferring, extracting, finalizing]);
  assert.equal(summary.running, 4);
  assert.equal(summary.transferring, 1);
  assert.equal(extracting.stage, "extracting", "per-row stage text is unchanged");
  assert.equal(finalizing.stage, "finalizing");
});

test("summarizes running progress and mixed outcomes", () => {
  const a = mergeDownloadProgress(
    createDownloadTask(identity("match_import_1"), 1000),
    { component_id: "match_import_1", active: true, percent: 40, indeterminate: false },
  );
  const b = mergeDownloadProgress(
    createDownloadTask(identity("match_import_2"), 1200),
    { component_id: "match_import_2", active: true, percent: 20, indeterminate: false },
  );
  const unknown = createDownloadTask(identity("steam_import_3"), 1400);
  const summary = summarizeDownloadTasks([a, b, unknown]);
  assert.equal(summary.running, 3);
  assert.equal(summary.transferring, 2, "only downloading-stage rows count as transferring");
  assert.equal(summary.percent, null, "one unknown task makes the total unusable");
  assert.equal(summary.indeterminate, true);

  const known = summarizeDownloadTasks([a, b]);
  assert.equal(known.percent, 30);

  const done = finishDownloadTask(createDownloadTask(identity("match_import_4"), 1500), true, "", 2000);
  const failed = finishDownloadTask(createDownloadTask(identity("match_import_5"), 1500), false, "x", 2000);
  const mixed = summarizeDownloadTasks([done, failed]);
  assert.equal(mixed.running, 0);
  assert.equal(mixed.transferring, 0);
  assert.equal(mixed.succeeded, 1);
  assert.equal(mixed.failed, 1);
  assert.equal(mixed.percent, null);
});
