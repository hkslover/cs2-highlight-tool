// Platform export preset catalog for the edit page. This module is pure
// TypeScript (no Vue, no Wails) so Node-native tests can load it directly.
// The backend table in internal/edit/export_preset.go is the authority for
// dimensions/bitrates; this catalog mirrors it for UI options and summaries.

export type EditExportPlatform =
  | "default"
  | "bilibili"
  | "douyin"
  | "xiaohongshu"
  | "youtube";

export type EditExportPresetId =
  | "default"
  | "bilibili_4k60"
  | "bilibili_1080p60"
  | "bilibili_vertical_1080p60"
  | "douyin_vertical_1080p60"
  | "douyin_landscape_1080p60"
  | "xiaohongshu_3_4_1080p60"
  | "xiaohongshu_9_16_1080p60"
  | "xiaohongshu_16_9_1080p60"
  | "youtube_2k60"
  | "youtube_4k60"
  | "youtube_shorts_1080p60";

export type EditVerticalFitMode = "blur_bg" | "black_bar" | "center_crop";

export interface EditExportPresetMeta {
  id: Exclude<EditExportPresetId, "default">;
  platform: Exclude<EditExportPlatform, "default">;
  orientation: "landscape" | "vertical";
  width: number;
  height: number;
  fps: number;
  codecLabel: string;
  maxBitrateMbps: number;
  audioBitrateKbps: number;
  maxRecommendedDurationSeconds?: number;
  labelKey: string;
  historyTagKey: string;
}

export interface EditExportPlatformMeta {
  id: EditExportPlatform;
  defaultPresetId: EditExportPresetId;
}

export const EDIT_EXPORT_PLATFORMS: readonly EditExportPlatformMeta[] = [
  { id: "default", defaultPresetId: "default" },
  { id: "bilibili", defaultPresetId: "bilibili_4k60" },
  { id: "douyin", defaultPresetId: "douyin_vertical_1080p60" },
  { id: "xiaohongshu", defaultPresetId: "xiaohongshu_3_4_1080p60" },
  { id: "youtube", defaultPresetId: "youtube_2k60" },
];

export const EDIT_EXPORT_PRESETS: readonly EditExportPresetMeta[] = [
  {
    id: "bilibili_4k60",
    platform: "bilibili",
    orientation: "landscape",
    width: 3840,
    height: 2160,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 40,
    audioBitrateKbps: 320,
    labelKey: "main.edit.export_preset_bilibili_4k60",
    historyTagKey: "main.edit.export_preset_short_bilibili_4k60",
  },
  {
    id: "bilibili_1080p60",
    platform: "bilibili",
    orientation: "landscape",
    width: 1920,
    height: 1080,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 15,
    audioBitrateKbps: 320,
    labelKey: "main.edit.export_preset_bilibili_1080p60",
    historyTagKey: "main.edit.export_preset_short_bilibili_1080p60",
  },
  {
    id: "bilibili_vertical_1080p60",
    platform: "bilibili",
    orientation: "vertical",
    width: 1080,
    height: 1920,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 12,
    audioBitrateKbps: 320,
    labelKey: "main.edit.export_preset_bilibili_vertical_1080p60",
    historyTagKey: "main.edit.export_preset_short_bilibili_vertical_1080p60",
  },
  {
    id: "douyin_vertical_1080p60",
    platform: "douyin",
    orientation: "vertical",
    width: 1080,
    height: 1920,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 16,
    audioBitrateKbps: 192,
    labelKey: "main.edit.export_preset_douyin_vertical_1080p60",
    historyTagKey: "main.edit.export_preset_short_douyin_vertical_1080p60",
  },
  {
    id: "douyin_landscape_1080p60",
    platform: "douyin",
    orientation: "landscape",
    width: 1920,
    height: 1080,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 16,
    audioBitrateKbps: 192,
    labelKey: "main.edit.export_preset_douyin_landscape_1080p60",
    historyTagKey: "main.edit.export_preset_short_douyin_landscape_1080p60",
  },
  {
    id: "xiaohongshu_3_4_1080p60",
    platform: "xiaohongshu",
    orientation: "vertical",
    width: 1080,
    height: 1440,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 16,
    audioBitrateKbps: 192,
    labelKey: "main.edit.export_preset_xiaohongshu_3_4_1080p60",
    historyTagKey: "main.edit.export_preset_short_xiaohongshu_3_4_1080p60",
  },
  {
    id: "xiaohongshu_9_16_1080p60",
    platform: "xiaohongshu",
    orientation: "vertical",
    width: 1080,
    height: 1920,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 16,
    audioBitrateKbps: 192,
    labelKey: "main.edit.export_preset_xiaohongshu_9_16_1080p60",
    historyTagKey: "main.edit.export_preset_short_xiaohongshu_9_16_1080p60",
  },
  {
    id: "xiaohongshu_16_9_1080p60",
    platform: "xiaohongshu",
    orientation: "landscape",
    width: 1920,
    height: 1080,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 16,
    audioBitrateKbps: 192,
    labelKey: "main.edit.export_preset_xiaohongshu_16_9_1080p60",
    historyTagKey: "main.edit.export_preset_short_xiaohongshu_16_9_1080p60",
  },
  {
    id: "youtube_2k60",
    platform: "youtube",
    orientation: "landscape",
    width: 2560,
    height: 1440,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 35,
    audioBitrateKbps: 320,
    labelKey: "main.edit.export_preset_youtube_2k60",
    historyTagKey: "main.edit.export_preset_short_youtube_2k60",
  },
  {
    id: "youtube_4k60",
    platform: "youtube",
    orientation: "landscape",
    width: 3840,
    height: 2160,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 65,
    audioBitrateKbps: 320,
    labelKey: "main.edit.export_preset_youtube_4k60",
    historyTagKey: "main.edit.export_preset_short_youtube_4k60",
  },
  {
    id: "youtube_shorts_1080p60",
    platform: "youtube",
    orientation: "vertical",
    width: 1080,
    height: 1920,
    fps: 60,
    codecLabel: "H.264",
    maxBitrateMbps: 16,
    audioBitrateKbps: 192,
    maxRecommendedDurationSeconds: 180,
    labelKey: "main.edit.export_preset_youtube_shorts_1080p60",
    historyTagKey: "main.edit.export_preset_short_youtube_shorts_1080p60",
  },
];

export const EDIT_VERTICAL_FIT_MODES: readonly EditVerticalFitMode[] = [
  "blur_bg",
  "black_bar",
  "center_crop",
];

function normalizeId(value: string): string {
  return value.trim().toLowerCase();
}

export function getVariantsForPlatform(
  platform: EditExportPlatform,
): EditExportPresetMeta[] {
  const normalized = normalizeId(platform);
  if (normalized === "default") return [];
  return EDIT_EXPORT_PRESETS.filter((meta) => meta.platform === normalized);
}

export function getDefaultPresetIdForPlatform(
  platform: EditExportPlatform,
): EditExportPresetId {
  const normalized = normalizeId(platform);
  const entry = EDIT_EXPORT_PLATFORMS.find((item) => item.id === normalized);
  return entry ? entry.defaultPresetId : "default";
}

export function findExportPresetMeta(
  presetId: string,
): EditExportPresetMeta | undefined {
  const normalized = normalizeId(presetId);
  return EDIT_EXPORT_PRESETS.find((meta) => meta.id === normalized);
}

export function isVerticalExportPreset(presetId: string): boolean {
  return findExportPresetMeta(presetId)?.orientation === "vertical";
}

export function isExceedingRecommendedDuration(
  presetId: string,
  durationSeconds: number,
): boolean {
  const limit = findExportPresetMeta(presetId)?.maxRecommendedDurationSeconds;
  if (limit === undefined) return false;
  return durationSeconds > limit;
}

/**
 * Parses the backend history source_label ("edit_timeline:<presetId>") back
 * into a preset ID for history-drawer tagging. Plain "edit_timeline" (and
 * any unknown label) yields null.
 */
export function parseExportPresetIdFromSourceLabel(
  sourceLabel?: string | null,
): EditExportPresetId | null {
  if (!sourceLabel) return null;
  const prefix = "edit_timeline:";
  const trimmed = sourceLabel.trim();
  if (!trimmed.startsWith(prefix)) return null;
  const meta = findExportPresetMeta(trimmed.slice(prefix.length));
  return meta ? meta.id : null;
}
