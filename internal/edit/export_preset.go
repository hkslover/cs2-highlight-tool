package edit

import (
	"fmt"
	"strings"

	"cs2-highlight-tool-v2/internal/ffmpegprofile"
)

// Export preset IDs are the stable cross-layer contract sent by the frontend
// as EditConcatRequest.export_preset. The backend table below is the single
// source of truth for dimensions, frame rate, codec preference and VBV caps.
const (
	ExportPresetDefault = "default"

	ExportPresetBilibili4K60             = "bilibili_4k60"
	ExportPresetBilibili1080p60          = "bilibili_1080p60"
	ExportPresetBilibiliVertical1080p60  = "bilibili_vertical_1080p60"
	ExportPresetDouyinVertical1080p60    = "douyin_vertical_1080p60"
	ExportPresetDouyinLandscape1080p60   = "douyin_landscape_1080p60"
	ExportPresetXiaohongshu34Vertical60  = "xiaohongshu_3_4_1080p60"
	ExportPresetXiaohongshu916Vertical60 = "xiaohongshu_9_16_1080p60"
	ExportPresetXiaohongshuLandscape60   = "xiaohongshu_16_9_1080p60"
	ExportPresetYouTube2K60              = "youtube_2k60"
	ExportPresetYouTube4K60              = "youtube_4k60"
	ExportPresetYouTubeShorts1080p60     = "youtube_shorts_1080p60"
)

// Vertical fit modes describe how a landscape base frame is placed on a
// vertical canvas. Empty means VerticalFitBlurBG for vertical presets.
const (
	VerticalFitBlurBG     = "blur_bg"
	VerticalFitBlackBar   = "black_bar"
	VerticalFitCenterCrop = "center_crop"
)

// ExportPresetSpec is one platform export specification. Bitrates are in
// kbit/s; BufSizeKbps is the VBV buffer (2x the peak bitrate for platform
// presets). SafeZoneShiftY lifts a contained foreground on tall canvases so
// platform UI overlays do not cover it.
type ExportPresetSpec struct {
	ID                string
	Platform          string
	FileTag           string
	Width             int
	Height            int
	FPS               int
	CodecPreference   string
	TargetBitrateKbps int
	MaxBitrateKbps    int
	BufSizeKbps       int
	GOP               int
	AudioBitrateKbps  int
	ColorBT709        bool
	HEVCTagHVC1       bool
	SafeZoneShiftY    int
}

// IsDefault reports whether this spec is the historical follow-settings path
// (zero value, "" or "default").
func (s ExportPresetSpec) IsDefault() bool {
	id := strings.ToLower(strings.TrimSpace(s.ID))
	return id == "" || id == ExportPresetDefault
}

// IsVertical reports whether the target canvas is portrait.
func (s ExportPresetSpec) IsVertical() bool {
	return s.Width > 0 && s.Height > s.Width
}

// EncodeOptions maps the spec onto the ffmpegprofile VBV/colour options. The
// default spec maps to the zero options, preserving BuildEditEncodeArgs.
func (s ExportPresetSpec) EncodeOptions() ffmpegprofile.EditEncodeOptions {
	if s.IsDefault() {
		return ffmpegprofile.EditEncodeOptions{}
	}
	return ffmpegprofile.EditEncodeOptions{
		TargetBitrateKbps: s.TargetBitrateKbps,
		MaxBitrateKbps:    s.MaxBitrateKbps,
		BufSizeKbps:       s.BufSizeKbps,
		GOP:               s.GOP,
		ColorBT709:        s.ColorBT709,
		HEVCTagHVC1:       s.HEVCTagHVC1,
	}
}

var exportPresetCatalog = []ExportPresetSpec{
	{ID: ExportPresetBilibili4K60, Platform: "bilibili", FileTag: "bilibili_4k60", Width: 3840, Height: 2160, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 24000, MaxBitrateKbps: 40000, BufSizeKbps: 80000, GOP: 120, AudioBitrateKbps: 320, ColorBT709: true, HEVCTagHVC1: true},
	{ID: ExportPresetBilibili1080p60, Platform: "bilibili", FileTag: "bilibili_1080p60", Width: 1920, Height: 1080, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 10000, MaxBitrateKbps: 15000, BufSizeKbps: 30000, GOP: 120, AudioBitrateKbps: 320, ColorBT709: true, HEVCTagHVC1: true},
	{ID: ExportPresetBilibiliVertical1080p60, Platform: "bilibili", FileTag: "bilibili_9x16", Width: 1080, Height: 1920, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 8000, MaxBitrateKbps: 12000, BufSizeKbps: 24000, GOP: 120, AudioBitrateKbps: 320, ColorBT709: true, HEVCTagHVC1: true, SafeZoneShiftY: 48},
	{ID: ExportPresetDouyinVertical1080p60, Platform: "douyin", FileTag: "douyin_9x16", Width: 1080, Height: 1920, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 12000, MaxBitrateKbps: 16000, BufSizeKbps: 32000, GOP: 120, AudioBitrateKbps: 192, ColorBT709: true, HEVCTagHVC1: true, SafeZoneShiftY: 48},
	{ID: ExportPresetDouyinLandscape1080p60, Platform: "douyin", FileTag: "douyin_16x9", Width: 1920, Height: 1080, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 12000, MaxBitrateKbps: 16000, BufSizeKbps: 32000, GOP: 120, AudioBitrateKbps: 192, ColorBT709: true, HEVCTagHVC1: true},
	{ID: ExportPresetXiaohongshu34Vertical60, Platform: "xiaohongshu", FileTag: "xhs_3x4", Width: 1080, Height: 1440, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 12000, MaxBitrateKbps: 16000, BufSizeKbps: 32000, GOP: 120, AudioBitrateKbps: 192, ColorBT709: true, HEVCTagHVC1: true},
	{ID: ExportPresetXiaohongshu916Vertical60, Platform: "xiaohongshu", FileTag: "xhs_9x16", Width: 1080, Height: 1920, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 12000, MaxBitrateKbps: 16000, BufSizeKbps: 32000, GOP: 120, AudioBitrateKbps: 192, ColorBT709: true, HEVCTagHVC1: true, SafeZoneShiftY: 48},
	{ID: ExportPresetXiaohongshuLandscape60, Platform: "xiaohongshu", FileTag: "xhs_16x9", Width: 1920, Height: 1080, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 12000, MaxBitrateKbps: 16000, BufSizeKbps: 32000, GOP: 120, AudioBitrateKbps: 192, ColorBT709: true, HEVCTagHVC1: true},
	{ID: ExportPresetYouTube2K60, Platform: "youtube", FileTag: "yt_2k60", Width: 2560, Height: 1440, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 24000, MaxBitrateKbps: 35000, BufSizeKbps: 70000, GOP: 60, AudioBitrateKbps: 320, ColorBT709: true, HEVCTagHVC1: true},
	{ID: ExportPresetYouTube4K60, Platform: "youtube", FileTag: "yt_4k60", Width: 3840, Height: 2160, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 45000, MaxBitrateKbps: 65000, BufSizeKbps: 130000, GOP: 60, AudioBitrateKbps: 320, ColorBT709: true, HEVCTagHVC1: true},
	{ID: ExportPresetYouTubeShorts1080p60, Platform: "youtube", FileTag: "yt_shorts", Width: 1080, Height: 1920, FPS: 60, CodecPreference: ffmpegprofile.CodecPreferenceH264, TargetBitrateKbps: 12000, MaxBitrateKbps: 16000, BufSizeKbps: 32000, GOP: 60, AudioBitrateKbps: 192, ColorBT709: true, HEVCTagHVC1: true, SafeZoneShiftY: 48},
}

// SupportedExportPresets returns a copy of the non-default platform catalog.
func SupportedExportPresets() []ExportPresetSpec {
	out := make([]ExportPresetSpec, len(exportPresetCatalog))
	copy(out, exportPresetCatalog)
	return out
}

func defaultExportPreset() ExportPresetSpec {
	return ExportPresetSpec{ID: ExportPresetDefault, Platform: "default"}
}

// ResolveExportPreset validates a request's export_preset/vertical_fit pair.
// Empty or "default" preset IDs (ignoring case and surrounding space) select
// the historical path with no vertical fit. Landscape presets ignore the
// vertical fit; vertical presets default an empty fit to blur_bg and reject
// unknown fits. Unknown preset IDs are an explicit error, never a silent
// downgrade to default.
func ResolveExportPreset(presetID string, verticalFit string) (ExportPresetSpec, string, error) {
	normalizedID := strings.ToLower(strings.TrimSpace(presetID))
	if normalizedID == "" || normalizedID == ExportPresetDefault {
		return defaultExportPreset(), "", nil
	}
	for _, spec := range exportPresetCatalog {
		if spec.ID != normalizedID {
			continue
		}
		if !spec.IsVertical() {
			return spec, "", nil
		}
		fit, err := normalizeVerticalFit(verticalFit)
		if err != nil {
			return ExportPresetSpec{}, "", err
		}
		return spec, fit, nil
	}
	return ExportPresetSpec{}, "", fmt.Errorf("不支持的导出预设: %s", strings.TrimSpace(presetID))
}

// normalizeVerticalFit folds empty to blur_bg and rejects unknown fits.
func normalizeVerticalFit(value string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(value))
	switch normalized {
	case "":
		return VerticalFitBlurBG, nil
	case VerticalFitBlurBG, VerticalFitBlackBar, VerticalFitCenterCrop:
		return normalized, nil
	default:
		return "", fmt.Errorf("不支持的竖屏构图: %s", strings.TrimSpace(value))
	}
}
