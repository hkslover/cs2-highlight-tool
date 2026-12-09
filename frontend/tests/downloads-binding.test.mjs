import assert from "node:assert/strict";
import test from "node:test";
import {
  applyDownloadProgressIn,
  createDownloadTable,
  downloadTableEntries,
  pruneFinishedDownloadsIn,
  resetDownloadTable,
} from "../node_modules/.cache/cs2-highlight-tool-backend-tests/domains/downloads/downloadsTable.js";
import {
  createMatchImportCore,
  createMatchImportState,
  createMatchListCache,
} from "../node_modules/.cache/cs2-highlight-tool-backend-tests/features/import/composables/matchImportCore.js";
import { normalizeFiveEMatchID } from "../node_modules/.cache/cs2-highlight-tool-backend-tests/features/import/composables/fiveeMatchID.js";
import { normalizeWanmeiMatchID } from "../node_modules/.cache/cs2-highlight-tool-backend-tests/features/import/composables/wanmeiMatchID.js";

function deferred() {
  let resolve;
  let reject;
  const promise = new Promise((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function row(matchId) {
  return {
    match_id: matchId,
    demo_link: "https://example.invalid/archive.rar",
    url: "",
    team1: "",
    team2: "",
    match_time: "",
  };
}

function taskOf(table, componentId) {
  const task = table.tasks[componentId];
  assert.ok(task, `expected a task for ${componentId}`);
  return task;
}

// Regression (page re-entry): a disposed page's backend download keeps
// emitting events under its own component ID while a fresh page starts
// another. Each terminal event closes only its own row.
test("a page re-entry import cannot close the previous page's task", () => {
  const table = createDownloadTable();
  const apply = (progress, now) => applyDownloadProgressIn(table, progress, now);

  apply({ component_id: "match_import_11", active: true, percent: 50, indeterminate: false }, 1000);
  // Page disposed here; the backend download continues regardless.
  apply({ component_id: "match_import_22", active: true, percent: 40, indeterminate: false }, 2000);
  apply({ component_id: "match_import_22", active: false, finished: true }, 3000);

  assert.equal(taskOf(table, "match_import_22").status, "success");
  assert.equal(taskOf(table, "match_import_11").status, "running");
  assert.equal(taskOf(table, "match_import_11").percent, 50);

  apply({ component_id: "match_import_11", active: false, finished: true, error: "HLTV 403" }, 4000);
  assert.equal(taskOf(table, "match_import_11").status, "failed");
  assert.equal(taskOf(table, "match_import_11").error, "HLTV 403");
  assert.equal(taskOf(table, "match_import_22").status, "success");
});

// Regression (review #1): Steam share code A finishes; share code B starts.
// A's late stop pulse must not bind B to A's match — events only ever touch
// the row carrying their own component ID, and B has no row until B's own
// backend progress arrives under B's resolved match ID.
test("a finished steam import's late stop pulse cannot claim the next share code", () => {
  const table = createDownloadTable();
  const apply = (progress, now) => applyDownloadProgressIn(table, progress, now);

  apply({ component_id: "steam_import_9001", active: true, percent: 100, indeterminate: false }, 1000);
  apply({ component_id: "steam_import_9001", active: false, finished: true }, 1100);
  assert.equal(taskOf(table, "steam_import_9001").status, "success");

  // B (another share code) starts now; its resolved match is 9002.
  apply({ component_id: "steam_import_9002", active: true, percent: 10, indeterminate: false }, 1200);
  // A's byte-transfer stop pulse arrives late.
  apply({ component_id: "steam_import_9001", active: false, percent: 0, indeterminate: false }, 1300);

  assert.equal(taskOf(table, "steam_import_9001").status, "success", "A stays finished");
  assert.equal(taskOf(table, "steam_import_9002").status, "running", "B is untouched");
  assert.equal(taskOf(table, "steam_import_9002").percent, 10);

  apply({ component_id: "steam_import_9002", active: true, percent: 80, indeterminate: false }, 1400);
  apply({ component_id: "steam_import_9002", active: false, finished: true }, 1500);
  assert.equal(taskOf(table, "steam_import_9002").status, "success");
  assert.equal(taskOf(table, "steam_import_9002").percent, 100);
});

// Regression (review #3): there are no handles or counters to reuse across a
// workspace reset. A late stop pulse from the old workspace creates no row,
// and the same match in the new workspace starts clean.
test("a workspace reset leaves nothing for a late pulse to settle", () => {
  const table = createDownloadTable();
  const apply = (progress, now) => applyDownloadProgressIn(table, progress, now);

  apply({ component_id: "fivee_import_300", active: true, percent: 55, indeterminate: false }, 1000);
  resetDownloadTable(table);
  assert.equal(downloadTableEntries(table).length, 0);

  // Old workspace's late stop pulse (the backend normally suppresses these
  // for a closed workspace; the table ignores them either way).
  apply({ component_id: "fivee_import_300", active: false, percent: 0, indeterminate: false }, 1100);
  assert.equal(downloadTableEntries(table).length, 0, "no phantom running row");

  // Same match imported again in the new workspace.
  apply({ component_id: "fivee_import_300", active: true, percent: 20, indeterminate: false }, 1200);
  const task = taskOf(table, "fivee_import_300");
  assert.equal(task.status, "running");
  assert.equal(task.percent, 20);

  apply({ component_id: "fivee_import_300", active: false, finished: true }, 1300);
  assert.equal(taskOf(table, "fivee_import_300").status, "success");
});

// A cached import succeeds without any progress pulse. Its terminal event
// creates the row already finished and leaves an unrelated running task of
// the same platform untouched.
test("a cache-hit terminal event only settles its own task", () => {
  const table = createDownloadTable();
  const apply = (progress, now) => applyDownloadProgressIn(table, progress, now);

  apply({ component_id: "fivee_import_100", active: true, percent: 55, indeterminate: false }, 1000);
  apply({ component_id: "fivee_import_200", active: false, finished: true }, 1100);

  const cached = taskOf(table, "fivee_import_200");
  assert.equal(cached.status, "success");
  assert.equal(cached.percent, 100);
  assert.equal(taskOf(table, "fivee_import_100").status, "running");
  assert.equal(taskOf(table, "fivee_import_100").percent, 55);
});

// A retry of the same match reuses the component ID: its first active pulse
// revives the finished row as a fresh attempt, while a repeated terminal
// event for the finished row is ignored.
test("a retried match revives its finished row and ignores duplicate terminals", () => {
  const table = createDownloadTable();
  const apply = (progress, now) => applyDownloadProgressIn(table, progress, now);

  apply({ component_id: "steam_import_7001", active: true, percent: 40, indeterminate: false }, 1000);
  apply({ component_id: "steam_import_7001", active: false, finished: true, error: "网络中断" }, 1100);
  assert.equal(taskOf(table, "steam_import_7001").status, "failed");

  // Duplicate terminal (should not happen from the backend, harmless if it does).
  apply({ component_id: "steam_import_7001", active: false, finished: true }, 1200);
  assert.equal(taskOf(table, "steam_import_7001").status, "failed");

  apply({ component_id: "steam_import_7001", active: true, percent: 50, indeterminate: false }, 2000);
  const running = taskOf(table, "steam_import_7001");
  assert.equal(running.status, "running");
  assert.equal(running.percent, 50);
  assert.equal(running.error, "");

  apply({ component_id: "steam_import_7001", active: false, finished: true }, 2100);
  assert.equal(taskOf(table, "steam_import_7001").status, "success");
});

// Regression: consecutive attempts of the same match that produce no byte
// pulses at all (cache hits, pre-download failures such as a Steam URL
// lookup) still replace the previous result, because the backend emits a
// `started` event for every attempt. Without it the second terminal would
// look like a duplicate of the first — and inherit its prune timer.
test("consecutive pulse-free attempts replace the previous result", () => {
  const table = createDownloadTable();
  const apply = (progress, now) => applyDownloadProgressIn(table, progress, now);
  const started = { component_id: "steam_import_4242", active: true, percent: 0, indeterminate: true, stage: "preparing" };

  // Attempt 1 fails before any download (e.g. CS2 running blocks the GC lookup).
  apply(started, 1000);
  assert.equal(taskOf(table, "steam_import_4242").stage, "preparing", "pre-transfer attempts must not read as downloading");
  apply({ component_id: "steam_import_4242", active: false, finished: true, error: "CS2 正在运行，无法查询分享码" }, 1100);
  assert.equal(taskOf(table, "steam_import_4242").status, "failed");

  // Attempt 2 is a cache hit: only started + finished, no byte pulses.
  apply(started, 9500);
  apply({ component_id: "steam_import_4242", active: false, finished: true }, 9600);
  const hit = taskOf(table, "steam_import_4242");
  assert.equal(hit.status, "success", "new success must not retain the old failure");
  assert.equal(hit.error, "");
  assert.equal(hit.finishedAt, 9600);

  // The old attempt's prune deadline (1100 + 8000) must not clear the new row.
  pruneFinishedDownloadsIn(table, 12000, 8000);
  assert.equal(taskOf(table, "steam_import_4242").status, "success");

  // Attempt 3 fails again and replaces the success.
  apply(started, 13000);
  apply({ component_id: "steam_import_4242", active: false, finished: true, error: "链接已过期" }, 13100);
  const failed = taskOf(table, "steam_import_4242");
  assert.equal(failed.status, "failed");
  assert.equal(failed.error, "链接已过期");
});

// Regression: a caller's resolution failure (request-scoped events) must
// never close the shared download row — even when the failure terminal
// arrives after the download already succeeded. The shared row's terminal
// is owned exclusively by the coordinator task, so the late success is not
// swallowed as a duplicate.
test("a late resolution failure cannot fail a successful shared download", () => {
  const table = createDownloadTable();
  const apply = (progress, now) => applyDownloadProgressIn(table, progress, now);

  // Caller A's Steam resolution starts (its own request-scoped row).
  apply({ component_id: "steam_import_9001", request_id: "req-a", active: true, percent: 0, indeterminate: true, stage: "preparing" }, 1000);
  // Caller B resolves and its shared download runs to success.
  apply({ component_id: "steam_import_9001", active: true, percent: 0, indeterminate: true, stage: "preparing" }, 1100);
  apply({ component_id: "steam_import_9001", active: true, percent: 70, indeterminate: false }, 1200);
  apply({ component_id: "steam_import_9001", active: false, finished: true }, 1300);
  // A's resolution failure lands late.
  apply({ component_id: "steam_import_9001", request_id: "req-a", active: false, finished: true, error: "CS2 正在运行，无法查询分享码" }, 1400);

  const shared = taskOf(table, "steam_import_9001");
  assert.equal(shared.status, "success", "shared download keeps its own terminal outcome");
  assert.equal(shared.percent, 100);
  const resolution = taskOf(table, "steam_import_9001#req-a");
  assert.equal(resolution.status, "failed");
  assert.equal(resolution.error, "CS2 正在运行，无法查询分享码");
});

// Regression: a caller that joins an in-flight shared download after
// reaching resolution must not reset the download row to "preparing" — its
// resolution events touch only its own row, which disappears on success.
test("a late joiner's resolution cannot reset the download row to preparing", () => {
  const table = createDownloadTable();
  const apply = (progress, now) => applyDownloadProgressIn(table, progress, now);

  apply({ component_id: "steam_import_9002", active: true, percent: 0, indeterminate: true, stage: "preparing" }, 1000);
  apply({ component_id: "steam_import_9002", active: true, percent: 70, indeterminate: false }, 1100);

  apply({ component_id: "steam_import_9002", request_id: "req-late", active: true, percent: 0, indeterminate: true, stage: "preparing" }, 1200);
  const shared = taskOf(table, "steam_import_9002");
  assert.equal(shared.status, "running");
  assert.equal(shared.percent, 70, "joiner's preparing must not clear download progress");
  assert.equal(shared.stage, "downloading");
  assert.equal(taskOf(table, "steam_import_9002#req-late").stage, "preparing");

  // Joiner resolves successfully: its row hands off and disappears.
  apply({ component_id: "steam_import_9002", request_id: "req-late", active: false, finished: true }, 1300);
  assert.equal(table.tasks["steam_import_9002#req-late"], undefined);
  assert.equal(taskOf(table, "steam_import_9002").percent, 70);

  apply({ component_id: "steam_import_9002", active: false, finished: true }, 1400);
  assert.equal(taskOf(table, "steam_import_9002").status, "success");
});

// The tray keys rows by the backend's component ID, but the import pages'
// inline progress still derives keys locally. Those derivations must match
// the backend's parsers (review #2), including percent-encoded IDs, which
// Go's url.Parse decodes but URL.pathname does not.
test("5E match IDs normalize like the backend", () => {
  assert.equal(
    normalizeFiveEMatchID("https://5e.example/g111-aaa/g222-bbb.zip"),
    "g222-bbb",
  );
  assert.equal(normalizeFiveEMatchID("https://5e.example/download/G123-ABC.zip?token=1"), "g123-abc");
  assert.equal(normalizeFiveEMatchID("g123-abc_de_dust2.dem"), "g123-abc");
  assert.equal(normalizeFiveEMatchID("g123-abc_demo"), "g123-abc");
  assert.equal(normalizeFiveEMatchID("  G123-ABC  "), "g123-abc");
  assert.equal(normalizeFiveEMatchID("%67123-abc.zip"), "g123-abc");
  assert.equal(normalizeFiveEMatchID("https://5e.example/%67123-abc_de_dust2.zip"), "g123-abc");
  assert.equal(normalizeFiveEMatchID("https://5e.example/demo/76561198"), "76561198");
  assert.equal(normalizeFiveEMatchID(""), "");
});

// The backend takes the basename first, so a dated directory segment must
// not win over the file name's match ID.
test("wanmei match IDs normalize like the backend", () => {
  assert.equal(
    normalizeWanmeiMatchID("https://example.com/20261209/9208138716569380236.zip"),
    "9208138716569380236",
  );
  assert.equal(normalizeWanmeiMatchID("PVP@9208138716569380236"), "9208138716569380236");
  assert.equal(
    normalizeWanmeiMatchID("https://pwaweblogin.wmpvp.com/csgo/demo/9208138716569380236_0.dem"),
    "9208138716569380236",
  );
  assert.equal(normalizeWanmeiMatchID("9208138716569380236"), "9208138716569380236");
  assert.equal(normalizeWanmeiMatchID(""), "");
});

// The matches core no longer carries any tray bookkeeping: disposing a page
// still suppresses its late callbacks (the backend download and the global
// tray are unaffected, being event-driven).
test("a disposed matches page ignores its late import result", async () => {
  const pending = deferred();
  let imported = 0;
  const core = createMatchImportCore(
    createMatchImportState(),
    {
      list: async () => ({ data: [], page: 1, total: 0, totalPages: 0, hasNext: false }),
      importMatch: () => pending.promise,
      onImported: () => {
        imported++;
      },
    },
    createMatchListCache(),
  );
  const request = core.importMatch(row(11));
  core.dispose();
  pending.resolve(["a.dem"]);
  await request;
  assert.equal(imported, 0);
});
