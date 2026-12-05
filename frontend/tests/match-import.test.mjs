import assert from "node:assert/strict";
import test from "node:test";
import {
  clearMatchListCache,
  createMatchImportCore,
  createMatchImportState,
  createMatchListCache,
  formatMatchClock,
  formatMatchTime,
  groupMatchesByDate,
  parseMatchScore,
  resolveMatchWinnerSide,
} from "../node_modules/.cache/cs2-highlight-tool-backend-tests/features/import/composables/matchImportCore.js";

function deferred() {
  let resolve, reject;
  const promise = new Promise((res, rej) => { resolve = res; reject = rej; });
  return { promise, resolve, reject };
}
const row = { match_id: 2400778, url: "https://www.hltv.org/matches/2400778/a-v-b", demo_link: "https://www.hltv.org/download/demo/114434", team1: "A", team2: "B", score: "2 - 0", winner: "A", event: "Major", match_date: "2026-12-04", match_time: "2026-12-04T14:20:00Z" };
function page(n) { return { data: [{ ...row, match_id: row.match_id + n }], page: n, size: 10, total: 16, totalPages: 2, hasNext: n === 1 }; }
function setup(overrides = {}, cache = createMatchListCache()) {
  const imported = [];
  const state = createMatchImportState();
  const core = createMatchImportCore(
    state,
    { list: async (n) => page(n), importMatch: async () => ["a.dem", "b.dem"], onImported: (paths) => imported.push(paths), ...overrides },
    cache,
  );
  return { state, core, imported, cache };
}

test("loads paginated matches and preserves newest response under reordering", async () => {
  const first = deferred(), second = deferred(), seen = [];
  const { state, core } = setup({ list: (n) => { seen.push(n); return seen.length === 1 ? first.promise : second.promise; } });
  const a = core.loadPage(0), b = core.loadPage(2);
  second.resolve(page(2)); await b;
  first.resolve(page(1)); await a;
  assert.deepEqual(seen, [1, 2]);
  assert.equal(state.page, 2);
  assert.equal(state.totalPages, 2);
  assert.equal(state.hasNext, false);
  assert.equal(state.loading, false);
});

test("caches loaded pages across revisits and only re-fetches on refresh or workspace reset", async () => {
  const seen = [];
  const sharedCache = createMatchListCache();
  const firstMount = setup({ list: async (n) => { seen.push(n); return page(n); } }, sharedCache);
  await firstMount.core.ensureLoaded();
  await firstMount.core.loadPage(2);
  // Revisiting page 1 hits the cache without a new request.
  await firstMount.core.loadPage(1);
  assert.deepEqual(seen, [1, 2]);
  assert.equal(firstMount.state.page, 1);

  // Switch back to page 2 and unmount.
  await firstMount.core.loadPage(2);
  firstMount.core.dispose();

  // Remounting hydrates the last viewed cached page with zero backend calls.
  const secondMount = setup({ list: async (n) => { seen.push(n); return page(n); } }, sharedCache);
  await secondMount.core.ensureLoaded();
  assert.deepEqual(seen, [1, 2]);
  assert.equal(secondMount.state.page, 2);
  assert.equal(secondMount.state.rows[0].match_id, row.match_id + 2);

  // Explicit refresh clears cache and fetches fresh page 1.
  await secondMount.core.refresh();
  assert.deepEqual(seen, [1, 2, 1]);
  assert.equal(secondMount.state.page, 1);

  // Previously cached page 2 was cleared by refresh, so loading it fetches again.
  await secondMount.core.loadPage(2);
  assert.deepEqual(seen, [1, 2, 1, 2]);

  // Workspace reset clears cache so next mount fetches page 1.
  clearMatchListCache(sharedCache);
  const thirdMount = setup({ list: async (n) => { seen.push(n); return page(n); } }, sharedCache);
  await thirdMount.core.ensureLoaded();
  assert.deepEqual(seen, [1, 2, 1, 2, 1]);
  assert.equal(thirdMount.state.page, 1);
});

test("failed initial load is not cached so revisiting retries", async () => {
  let calls = 0;
  const sharedCache = createMatchListCache();
  const firstMount = setup({
    list: async (n) => {
      calls++;
      if (calls === 1) throw new Error("network error");
      return page(n);
    },
  }, sharedCache);
  await firstMount.core.ensureLoaded();
  assert.equal(firstMount.state.listError, "network error");
  firstMount.core.dispose();

  const secondMount = setup({
    list: async (n) => {
      calls++;
      return page(n);
    },
  }, sharedCache);
  await secondMount.core.ensureLoaded();
  assert.equal(calls, 2);
  assert.equal(secondMount.state.listError, "");
  assert.equal(secondMount.state.rows.length, 1);
});

test("imports every map once, freezes row arguments, tracks stages, and rejects concurrent clicks", async () => {
  const pending = deferred(), requests = [];
  const { state, core, imported } = setup({ importMatch: (r) => { requests.push(r); return pending.promise; } });
  const selected = { ...row };
  const running = core.importMatch(selected);
  assert.equal(state.importStage, "preparing");
  selected.demo_link = "mutated";
  await core.importMatch({ ...row, match_id: 2 });
  assert.deepEqual(requests, [{ match_id: row.match_id, demo_link: row.demo_link, match_url: row.url }]);

  // Ignore unrelated match progress.
  core.onProgress({ component_id: "match_import_2", active: true, percent: 80, indeterminate: false, stage: "downloading" });
  assert.equal(state.percent, null);
  assert.equal(state.importStage, "preparing");

  // Explicit stage transitions.
  core.onProgress({ component_id: "match_import_2400778", active: true, percent: 0, indeterminate: true, stage: "resolving" });
  assert.equal(state.importStage, "resolving");
  assert.equal(state.percent, null);

  core.onProgress({ component_id: "match_import_2400778", active: true, percent: 51.6, indeterminate: false, stage: "downloading" });
  assert.equal(state.importStage, "downloading");
  assert.equal(state.percent, 52);

  core.onProgress({ component_id: "match_import_2400778", active: true, percent: 100, indeterminate: true, stage: "extracting" });
  assert.equal(state.importStage, "extracting");
  assert.equal(state.percent, null);

  // Fallback inference when stage is omitted.
  core.onProgress({ component_id: "match_import_2400778", active: true, percent: 33.4, indeterminate: false });
  assert.equal(state.importStage, "downloading");
  assert.equal(state.percent, 33);

  core.onProgress({ component_id: "match_import_2400778", active: true, percent: 100, indeterminate: true });
  assert.equal(state.importStage, "extracting");
  assert.equal(state.percent, null);

  pending.resolve(["a.dem", "b.dem", "a.dem"]); await running;
  assert.deepEqual(imported, [["a.dem", "b.dem"]]);
  assert.equal(state.importedCount, 2);
  assert.equal(state.importingID, null);
  assert.equal(state.importStage, "idle");
});

test("errors stay visible and retries work", async () => {
  let calls = 0;
  const { state, core, imported } = setup({
    list: async () => { throw new Error("list unavailable"); },
    importMatch: async () => { if (calls++ === 0) throw new Error("HTTP 403 / Cloudflare"); return ["retry.dem"]; },
  });
  await core.loadPage();
  assert.equal(state.listError, "list unavailable");
  assert.equal(state.loading, false);
  await core.importMatch(row);
  assert.equal(state.importError, "HTTP 403 / Cloudflare");
  assert.equal(state.importStage, "idle");
  assert.deepEqual(imported, []);
  await core.importMatch(row);
  assert.equal(state.importError, "");
  assert.deepEqual(imported, [["retry.dem"]]);
});

test("leaving the page suppresses late list/import/error/progress effects", async () => {
  for (const reject of [false, true]) {
    const listing = deferred(), importing = deferred();
    const { state, core, imported } = setup({ list: () => listing.promise, importMatch: () => importing.promise });
    const a = core.loadPage(1), b = core.importMatch(row);
    core.dispose();
    const before = structuredClone(state);
    core.onProgress({ component_id: "match_import_2400778", active: true, percent: 99, indeterminate: false, stage: "downloading" });
    if (reject) { listing.reject(new Error("late list")); importing.reject(new Error("late import")); }
    else { listing.resolve(page(1)); importing.resolve(["late.dem"]); }
    await Promise.all([a, b]);
    assert.deepEqual(state, before);
    assert.deepEqual(imported, []);
    await core.loadPage(2); await core.importMatch(row);
    assert.deepEqual(state, before);
  }
});

test("missing demo links cannot trigger a download", async () => {
  let calls = 0;
  const { core } = setup({ importMatch: async () => { calls++; return []; } });
  await core.importMatch({ ...row, demo_link: "" });
  await core.importMatch({ ...row, match_id: 0 });
  assert.equal(calls, 0);
});

test("formats match time, parses scores, and resolves winner sides cleanly", () => {
  const formatted = formatMatchTime({ match_time: "2026-12-04T14:20:00Z", match_date: "2026-12-04" });
  assert.match(formatted, /^\d{4}-\d{2}-\d{2} \d{2}:\d{2}$/);
  assert.equal(formatMatchTime({ match_time: "invalid", match_date: "2026-12-04" }), "2026-12-04");
  assert.match(formatMatchClock({ match_time: "2026-12-04T14:20:00Z", match_date: "2026-12-04" }), /^\d{2}:\d{2}$/);
  assert.equal(formatMatchClock({ match_time: "invalid", match_date: "2026-12-04" }), "--:--");

  assert.deepEqual(parseMatchScore("2 - 0"), { left: "2", right: "0" });
  assert.deepEqual(parseMatchScore("13:9"), { left: "13", right: "9" });
  assert.equal(parseMatchScore("BO3"), null);

  assert.equal(resolveMatchWinnerSide({ team1: "NAVI", team2: "FaZe", winner: "navi", score: "2 - 1" }), "team1");
  assert.equal(resolveMatchWinnerSide({ team1: "NAVI", team2: "FaZe", winner: "FaZe", score: "1 - 2" }), "team2");
  assert.equal(resolveMatchWinnerSide({ team1: "NAVI", team2: "FaZe", winner: "", score: "13 - 7" }), "team1");
  assert.equal(resolveMatchWinnerSide({ team1: "NAVI", team2: "FaZe", winner: "", score: "1 - 1" }), null);
});

test("groups matches by local date with today/yesterday labels", () => {
  const now = new Date(2026, 11, 5, 15, 0, 0);
  const todayISO = new Date(2026, 11, 5, 11, 30, 0).toISOString();
  const yesterdayISO = new Date(2026, 11, 4, 21, 15, 0).toISOString();
  const olderISO = new Date(2026, 11, 2, 18, 0, 0).toISOString();
  const groups = groupMatchesByDate([
    { ...row, match_id: 1, match_time: todayISO },
    { ...row, match_id: 2, match_time: todayISO },
    { ...row, match_id: 3, match_time: yesterdayISO },
    { ...row, match_id: 4, match_time: olderISO },
  ], now);
  assert.equal(groups.length, 3);
  assert.equal(groups[0].kind, "today");
  assert.equal(groups[0].shortDate, "12-05");
  assert.equal(groups[0].rows.length, 2);
  assert.equal(groups[1].kind, "yesterday");
  assert.equal(groups[1].shortDate, "12-04");
  assert.equal(groups[2].kind, "date");
  assert.equal(groups[2].key, "2026-12-02");
});
