import assert from "node:assert/strict";
import test from "node:test";
import { createMatchImportCore, createMatchImportState } from "../node_modules/.cache/cs2-highlight-tool-backend-tests/features/import/composables/matchImportCore.js";

function deferred() {
  let resolve, reject;
  const promise = new Promise((res, rej) => { resolve = res; reject = rej; });
  return { promise, resolve, reject };
}
const row = { match_id: 2400778, url: "https://www.hltv.org/matches/2400778/a-v-b", demo_link: "https://www.hltv.org/download/demo/114434", team1: "A", team2: "B", score: "2 - 0", winner: "A", event: "Major", match_date: "2026-12-04", match_time: "2026-12-04T14:20:00Z" };
function page(n) { return { data: [{ ...row, match_id: row.match_id + n }], page: n, size: 10, total: 16, totalPages: 2, hasNext: n === 1 }; }
function setup(overrides = {}) {
  const imported = [];
  const state = createMatchImportState();
  const core = createMatchImportCore(state, { list: async (n) => page(n), importMatch: async () => ["a.dem", "b.dem"], onImported: (paths) => imported.push(paths), ...overrides });
  return { state, core, imported };
}

test("loads paginated matches and preserves newest response under reordering", async () => {
  const first = deferred(), second = deferred(), seen = [];
  const { state, core } = setup({ list: (n) => { seen.push(n); return seen.length === 1 ? first.promise : second.promise; } });
  const a = core.loadPage(0), b = core.loadPage(2);
  second.resolve(page(2)); await b;
  first.resolve(page(1)); await a;
  assert.deepEqual(seen, [1, 2]);
  assert.equal(state.page, 2);
  assert.equal(state.hasNext, false);
  assert.equal(state.loading, false);
});

test("imports every map once, freezes row arguments and rejects concurrent clicks", async () => {
  const pending = deferred(), requests = [];
  const { state, core, imported } = setup({ importMatch: (r) => { requests.push(r); return pending.promise; } });
  const selected = { ...row };
  const running = core.importMatch(selected);
  selected.demo_link = "mutated";
  await core.importMatch({ ...row, match_id: 2 });
  assert.deepEqual(requests, [{ match_id: row.match_id, demo_link: row.demo_link, match_url: row.url }]);
  core.onProgress({ component_id: "match_import_2", active: true, percent: 80, indeterminate: false });
  assert.equal(state.percent, null);
  core.onProgress({ component_id: "match_import_2400778", active: true, percent: 51.6, indeterminate: false });
  assert.equal(state.percent, 52);
  core.onProgress({ component_id: "match_import_2400778", active: true, percent: 100, indeterminate: true });
  assert.equal(state.percent, null);
  pending.resolve(["a.dem", "b.dem", "a.dem"]); await running;
  assert.deepEqual(imported, [["a.dem", "b.dem"]]);
  assert.equal(state.importedCount, 2);
  assert.equal(state.importingID, null);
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
    core.onProgress({ component_id: "match_import_2400778", active: true, percent: 99, indeterminate: false });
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
