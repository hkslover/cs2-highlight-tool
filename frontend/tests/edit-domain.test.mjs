import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";
import test from "node:test";
import {
  buildEditConcatRequest,
  createEditDomain,
} from "../node_modules/.cache/cs2-highlight-tool-backend-tests/domains/edit/editDomain.js";

function deferred() {
  let resolve;
  let reject;
  const promise = new Promise((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

function historyItem(videoPath) {
  return {
    demo_path: "demo.dem",
    take_index: 0,
    view: "killer",
    spec_mode: 0,
    kill_ids: [videoPath],
    video_path: videoPath,
    completed_at_ms: 1,
  };
}

function fakeRuntime() {
  const progressHandlers = [];
  let subscribeCount = 0;
  let unsubscribeCount = 0;
  const calls = [];
  let concat = async () => "C:/outputs/edited.mp4";
  return {
    runtime: {
      onComposeProgress(handler) {
        subscribeCount += 1;
        progressHandlers.push(handler);
        return () => {
          unsubscribeCount += 1;
        };
      },
      concatEditClips(request) {
        calls.push(request);
        return concat(request);
      },
    },
    calls,
    emit(progress) {
      progressHandlers.at(-1)?.(progress);
    },
    emitAt(index, progress) {
      progressHandlers[index]?.(progress);
    },
    setConcat(next) {
      concat = next;
    },
    get subscribeCount() {
      return subscribeCount;
    },
    get unsubscribeCount() {
      return unsubscribeCount;
    },
  };
}

test("request generation preserves clip order and creates fade transitions between clips", () => {
  const items = [
    { videoPath: "a.mp4", duration: 4 },
    { videoPath: "b.mp4", duration: 5 },
    { videoPath: "c.mp4", duration: 6 },
  ];

  assert.deepEqual(
    buildEditConcatRequest(items, "fade", 0.5),
    {
      clips: [
        { video_path: "a.mp4", duration: 4 },
        { video_path: "b.mp4", duration: 5 },
        { video_path: "c.mp4", duration: 6 },
      ],
      transitions: [
        { type: "fade", duration: 0.5, after_index: 0 },
        { type: "fade", duration: 0.5, after_index: 1 },
      ],
    },
  );
  assert.deepEqual(buildEditConcatRequest(items, "none", 0.5).transitions, []);
});

test("compose progress and export completion survive a route change", async () => {
  const fake = fakeRuntime();
  const domain = createEditDomain(fake.runtime);
  domain.addSequenceItem(historyItem("one.mp4"), 4);
  domain.init();

  const completion = deferred();
  fake.setConcat(() => completion.promise);
  const exporting = domain.exportSequence();
  fake.emit({ active: true, percent: 47, current_step: "Muxing", elapsed_ms: 1200 });

  // The edit page can unmount here. No page callback is needed for the
  // operation or event listener to continue updating the application state.
  assert.equal(domain.exporting.value, true);
  assert.equal(domain.composeProgress.value.percent, 47);
  completion.resolve("C:/outputs/route-safe.mp4");
  assert.equal(await exporting, "C:/outputs/route-safe.mp4");
  assert.equal(domain.exportPath.value, "C:/outputs/route-safe.mp4");
  assert.equal(domain.exporting.value, false);
  assert.equal(domain.composeProgress.value.percent, 100);
  assert.equal(fake.subscribeCount, 1);
});

test("edit page unmount leaves the in-flight export owned by the app domain", async () => {
  const pageSource = await readFile(
    new URL("../src/features/edit/composables/useEditPage.ts", import.meta.url),
    "utf8",
  );
  assert.doesNotMatch(pageSource, /disposeEditDomain/);
  assert.match(pageSource, /onBeforeUnmount\(\(\) => \{\s*mounted\.value = false;/s);

  const fake = fakeRuntime();
  const domain = createEditDomain(fake.runtime);
  domain.addSequenceItem(historyItem("one.mp4"), 4);
  domain.init();
  const completion = deferred();
  fake.setConcat(() => completion.promise);

  const exporting = domain.exportSequence();
  // A route unmount only drops page-local UI callbacks. It must not dispose
  // the shared domain, because the next route mount reuses this export.
  domain.init();
  assert.equal(fake.subscribeCount, 1);
  assert.equal(domain.exporting.value, true);

  completion.resolve("C:/outputs/page-seam.mp4");
  assert.equal(await exporting, "C:/outputs/page-seam.mp4");
  assert.equal(domain.exportPath.value, "C:/outputs/page-seam.mp4");
  assert.equal(fake.calls.length, 1);
});

test("dispose and re-init isolate a late completion from the new app lifecycle", async () => {
  const fake = fakeRuntime();
  const domain = createEditDomain(fake.runtime);
  domain.addSequenceItem(historyItem("old.mp4"), 4);
  domain.init();
  fake.emit({ active: true, percent: 19, current_step: "old" });
  const completion = deferred();
  fake.setConcat(() => completion.promise);
  const exporting = domain.exportSequence();

  domain.dispose();
  domain.init();
  fake.emitAt(0, { active: true, percent: 99, current_step: "stale" });
  assert.equal(domain.composeProgress.value.percent, 0);
  completion.resolve("C:/outputs/old-lifecycle.mp4");
  assert.equal(await exporting, "C:/outputs/old-lifecycle.mp4");
  assert.equal(domain.exportPath.value, "");
  assert.equal(domain.exporting.value, false);
  assert.equal(fake.subscribeCount, 2);
  assert.equal(fake.unsubscribeCount, 1);
});

test("request generation attaches platform presets and vertical fits", () => {
  const items = [{ videoPath: "a.mp4", duration: 4 }];

  // Default keeps the historical body with no preset fields at all.
  const plain = buildEditConcatRequest(items, "none", 0.5);
  assert.equal("export_preset" in plain, false);
  assert.equal("vertical_fit" in plain, false);

  // Landscape presets carry the ID but no vertical fit, even when one is given.
  const landscape = buildEditConcatRequest(
    items, "none", 0.5, false, "bilibili_4k60", "center_crop",
  );
  assert.equal(landscape.export_preset, "bilibili_4k60");
  assert.equal("vertical_fit" in landscape, false);

  // Vertical presets carry the fit; omitting it defaults to blur_bg.
  const vertical = buildEditConcatRequest(
    items, "none", 0.5, false, "douyin_vertical_1080p60", "black_bar",
  );
  assert.equal(vertical.export_preset, "douyin_vertical_1080p60");
  assert.equal(vertical.vertical_fit, "black_bar");
  const verticalDefault = buildEditConcatRequest(
    items, "none", 0.5, false, "douyin_vertical_1080p60",
  );
  assert.equal(verticalDefault.vertical_fit, "blur_bg");
});

test("export platform and preset setters stay in sync", () => {
  const domain = createEditDomain(fakeRuntime().runtime);
  assert.equal(domain.exportPlatform.value, "default");
  assert.equal(domain.exportPresetId.value, "default");
  assert.equal(domain.verticalFitMode.value, "blur_bg");

  domain.setExportPlatform("douyin");
  assert.equal(domain.exportPresetId.value, "douyin_vertical_1080p60");
  domain.setExportPlatform("bilibili");
  assert.equal(domain.exportPresetId.value, "bilibili_4k60");
  domain.setExportPlatform("xiaohongshu");
  assert.equal(domain.exportPresetId.value, "xiaohongshu_3_4_1080p60");

  domain.setExportPresetId("youtube_shorts_1080p60");
  assert.equal(domain.exportPlatform.value, "youtube");
  domain.setVerticalFitMode("center_crop");
  domain.addSequenceItem(historyItem("one.mp4"), 4);
  const request = domain.buildConcatRequest();
  assert.equal(request.export_preset, "youtube_shorts_1080p60");
  assert.equal(request.vertical_fit, "center_crop");

  domain.setExportPresetId("bilibili_1080p60");
  const landscapeRequest = domain.buildConcatRequest();
  assert.equal(landscapeRequest.export_preset, "bilibili_1080p60");
  assert.equal("vertical_fit" in landscapeRequest, false);

  domain.setExportPresetId("default");
  assert.equal(domain.exportPlatform.value, "default");
  assert.equal(domain.exportPresetId.value, "default");
  domain.setExportPlatform("default");
  assert.equal(domain.exportPresetId.value, "default");
});

test("export preset setters are locked while exporting", async () => {
  const fake = fakeRuntime();
  const domain = createEditDomain(fake.runtime);
  domain.addSequenceItem(historyItem("one.mp4"), 4);
  domain.setExportPlatform("youtube");
  domain.setVerticalFitMode("center_crop");

  const completion = deferred();
  fake.setConcat(() => completion.promise);
  const exporting = domain.exportSequence();
  assert.equal(domain.exporting.value, true);

  domain.setExportPlatform("bilibili");
  domain.setExportPresetId("bilibili_4k60");
  domain.setVerticalFitMode("black_bar");
  assert.equal(domain.exportPlatform.value, "youtube");
  assert.equal(domain.exportPresetId.value, "youtube_2k60");
  assert.equal(domain.verticalFitMode.value, "center_crop");
  // The frozen request still carries the pre-export selection.
  assert.equal(fake.calls[0].export_preset, "youtube_2k60");
  assert.equal("vertical_fit" in fake.calls[0], false);

  completion.resolve("C:/outputs/locked-preset.mp4");
  assert.equal(await exporting, "C:/outputs/locked-preset.mp4");
});

test("resetForWorkspace resets the export preset selection", () => {
  const domain = createEditDomain(fakeRuntime().runtime);
  domain.setExportPlatform("douyin");
  domain.setVerticalFitMode("center_crop");
  domain.resetForWorkspace();
  assert.equal(domain.exportPlatform.value, "default");
  assert.equal(domain.exportPresetId.value, "default");
  assert.equal(domain.verticalFitMode.value, "blur_bg");
});

test("a failed event subscription can be retried", () => {
  let attempts = 0;
  const domain = createEditDomain({
    onComposeProgress() {
      attempts += 1;
      if (attempts === 1) throw new Error("runtime not ready");
      return () => undefined;
    },
    concatEditClips: async () => "output.mp4",
  });

  assert.throws(() => domain.init(), /runtime not ready/);
  assert.doesNotThrow(() => domain.init());
  assert.equal(attempts, 2);
});
