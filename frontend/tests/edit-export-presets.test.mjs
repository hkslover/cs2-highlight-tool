import assert from "node:assert/strict";
import test from "node:test";
import {
  EDIT_EXPORT_PLATFORMS,
  EDIT_EXPORT_PRESETS,
  EDIT_VERTICAL_FIT_MODES,
  findExportPresetMeta,
  getDefaultPresetIdForPlatform,
  getVariantsForPlatform,
  isExceedingRecommendedDuration,
  isVerticalExportPreset,
  parseExportPresetIdFromSourceLabel,
} from "../node_modules/.cache/cs2-highlight-tool-backend-tests/domains/edit/exportPresets.js";

// Mirrors the backend catalog in internal/edit/export_preset.go; keep the
// two tables in sync when a preset changes.
const EXPECTED_PRESETS = [
  { id: "bilibili_4k60", platform: "bilibili", orientation: "landscape", width: 3840, height: 2160, fps: 60, maxBitrateMbps: 40, audioBitrateKbps: 320 },
  { id: "bilibili_1080p60", platform: "bilibili", orientation: "landscape", width: 1920, height: 1080, fps: 60, maxBitrateMbps: 15, audioBitrateKbps: 320 },
  { id: "bilibili_vertical_1080p60", platform: "bilibili", orientation: "vertical", width: 1080, height: 1920, fps: 60, maxBitrateMbps: 12, audioBitrateKbps: 320 },
  { id: "douyin_vertical_1080p60", platform: "douyin", orientation: "vertical", width: 1080, height: 1920, fps: 60, maxBitrateMbps: 16, audioBitrateKbps: 192 },
  { id: "douyin_landscape_1080p60", platform: "douyin", orientation: "landscape", width: 1920, height: 1080, fps: 60, maxBitrateMbps: 16, audioBitrateKbps: 192 },
  { id: "xiaohongshu_3_4_1080p60", platform: "xiaohongshu", orientation: "vertical", width: 1080, height: 1440, fps: 60, maxBitrateMbps: 16, audioBitrateKbps: 192 },
  { id: "xiaohongshu_9_16_1080p60", platform: "xiaohongshu", orientation: "vertical", width: 1080, height: 1920, fps: 60, maxBitrateMbps: 16, audioBitrateKbps: 192 },
  { id: "xiaohongshu_16_9_1080p60", platform: "xiaohongshu", orientation: "landscape", width: 1920, height: 1080, fps: 60, maxBitrateMbps: 16, audioBitrateKbps: 192 },
  { id: "youtube_2k60", platform: "youtube", orientation: "landscape", width: 2560, height: 1440, fps: 60, maxBitrateMbps: 35, audioBitrateKbps: 320 },
  { id: "youtube_4k60", platform: "youtube", orientation: "landscape", width: 3840, height: 2160, fps: 60, maxBitrateMbps: 65, audioBitrateKbps: 320 },
  { id: "youtube_shorts_1080p60", platform: "youtube", orientation: "vertical", width: 1080, height: 1920, fps: 60, maxBitrateMbps: 16, audioBitrateKbps: 192 },
];

test("preset catalog matches the backend matrix", () => {
  assert.equal(EDIT_EXPORT_PRESETS.length, EXPECTED_PRESETS.length);
  for (const want of EXPECTED_PRESETS) {
    const meta = findExportPresetMeta(want.id);
    assert.ok(meta, `missing preset ${want.id}`);
    for (const key of ["platform", "orientation", "width", "height", "fps", "maxBitrateMbps", "audioBitrateKbps"]) {
      assert.equal(meta[key], want[key], `${want.id}.${key}`);
    }
    assert.ok(meta.labelKey.startsWith("main.edit.export_preset_"), `${want.id} labelKey`);
    assert.ok(meta.historyTagKey.startsWith("main.edit.export_preset_short_"), `${want.id} historyTagKey`);
  }
  assert.equal(findExportPresetMeta("default"), undefined);
  assert.equal(findExportPresetMeta(""), undefined);
  assert.equal(findExportPresetMeta("not_a_preset"), undefined);
});

test("each platform has a default variant inside its own variant list", () => {
  assert.deepEqual(
    EDIT_EXPORT_PLATFORMS.map((item) => item.id),
    ["default", "bilibili", "douyin", "xiaohongshu", "youtube"],
  );
  for (const platform of EDIT_EXPORT_PLATFORMS) {
    const defaultId = getDefaultPresetIdForPlatform(platform.id);
    assert.equal(defaultId, platform.defaultPresetId);
    const variants = getVariantsForPlatform(platform.id);
    if (platform.id === "default") {
      assert.equal(defaultId, "default");
      assert.deepEqual(variants, []);
      continue;
    }
    assert.ok(variants.length >= 2, platform.id);
    assert.ok(
      variants.some((meta) => meta.id === defaultId),
      `${platform.id} default ${defaultId} must be among its variants`,
    );
    assert.ok(variants.every((meta) => meta.platform === platform.id));
  }
});

test("vertical detection covers 9:16 and 3:4 but not landscape or default", () => {
  for (const meta of EXPECTED_PRESETS) {
    assert.equal(
      isVerticalExportPreset(meta.id),
      meta.orientation === "vertical",
      meta.id,
    );
  }
  assert.equal(isVerticalExportPreset("douyin_vertical_1080p60"), true);
  assert.equal(isVerticalExportPreset("xiaohongshu_3_4_1080p60"), true);
  assert.equal(isVerticalExportPreset("bilibili_4k60"), false);
  assert.equal(isVerticalExportPreset("default"), false);
  assert.equal(isVerticalExportPreset(""), false);
});

test("recommended duration only limits YouTube Shorts past 180 seconds", () => {
  assert.equal(isExceedingRecommendedDuration("youtube_shorts_1080p60", 180), false);
  assert.equal(isExceedingRecommendedDuration("youtube_shorts_1080p60", 180.1), true);
  assert.equal(isExceedingRecommendedDuration("youtube_shorts_1080p60", 179.9), false);
  for (const meta of EXPECTED_PRESETS) {
    if (meta.id === "youtube_shorts_1080p60") continue;
    assert.equal(isExceedingRecommendedDuration(meta.id, 99999), false, meta.id);
  }
  assert.equal(isExceedingRecommendedDuration("default", 99999), false);
  assert.equal(EDIT_VERTICAL_FIT_MODES.length, 3);
});

test("source label parsing round-trips preset ids and rejects legacy labels", () => {
  assert.equal(parseExportPresetIdFromSourceLabel("edit_timeline"), null);
  assert.equal(parseExportPresetIdFromSourceLabel(""), null);
  assert.equal(parseExportPresetIdFromSourceLabel(undefined), null);
  assert.equal(parseExportPresetIdFromSourceLabel(null), null);
  assert.equal(parseExportPresetIdFromSourceLabel("record_take"), null);
  assert.equal(parseExportPresetIdFromSourceLabel("edit_timeline:unknown_preset"), null);
  assert.equal(parseExportPresetIdFromSourceLabel("edit_timeline:"), null);
  for (const meta of EXPECTED_PRESETS) {
    assert.equal(
      parseExportPresetIdFromSourceLabel(`edit_timeline:${meta.id}`),
      meta.id,
      meta.id,
    );
  }
});
