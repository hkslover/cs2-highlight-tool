package edit

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"cs2-highlight-tool-v2/internal/ffmpegprofile"
)

func mustPreset(t *testing.T, id string, fit string) (ExportPresetSpec, string) {
	t.Helper()
	spec, resolvedFit, err := ResolveExportPreset(id, fit)
	if err != nil {
		t.Fatalf("ResolveExportPreset(%q,%q): %v", id, fit, err)
	}
	return spec, resolvedFit
}

func TestSupportedExportPresetsCatalog(t *testing.T) {
	presets := SupportedExportPresets()
	if len(presets) != 11 {
		t.Fatalf("supported presets = %d, want 11", len(presets))
	}
	seen := make(map[string]struct{}, len(presets))
	for _, spec := range presets {
		if _, dup := seen[spec.ID]; dup {
			t.Fatalf("duplicate preset id %q", spec.ID)
		}
		seen[spec.ID] = struct{}{}
		if spec.IsDefault() {
			t.Fatalf("catalog must not contain default: %+v", spec)
		}
		if spec.Width <= 0 || spec.Height <= 0 || spec.Width%2 != 0 || spec.Height%2 != 0 {
			t.Fatalf("preset %s dimensions must be positive even: %dx%d", spec.ID, spec.Width, spec.Height)
		}
		if spec.FPS <= 0 {
			t.Fatalf("preset %s FPS must be > 0", spec.ID)
		}
		if spec.TargetBitrateKbps <= 0 || spec.MaxBitrateKbps < spec.TargetBitrateKbps {
			t.Fatalf("preset %s bitrates invalid: target=%d max=%d", spec.ID, spec.TargetBitrateKbps, spec.MaxBitrateKbps)
		}
		if spec.BufSizeKbps != 2*spec.MaxBitrateKbps {
			t.Fatalf("preset %s bufsize=%d want 2*max=%d", spec.ID, spec.BufSizeKbps, 2*spec.MaxBitrateKbps)
		}
		if spec.GOP <= 0 || (spec.AudioBitrateKbps != 192 && spec.AudioBitrateKbps != 320) {
			t.Fatalf("preset %s gop/audio invalid: %+v", spec.ID, spec)
		}
		if spec.CodecPreference != ffmpegprofile.CodecPreferenceH264 || !spec.ColorBT709 {
			t.Fatalf("preset %s must prefer h264 with BT709: %+v", spec.ID, spec)
		}
		if spec.FileTag == "" {
			t.Fatalf("preset %s FileTag empty", spec.ID)
		}
		for _, r := range spec.FileTag {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '_') {
				t.Fatalf("preset %s FileTag %q has unsafe char %q", spec.ID, spec.FileTag, r)
			}
		}
		if spec.Height == 1920 && spec.Width == 1080 && spec.SafeZoneShiftY != 48 {
			t.Fatalf("9:16 preset %s SafeZoneShiftY=%d want 48", spec.ID, spec.SafeZoneShiftY)
		}
	}

	spot := map[string]ExportPresetSpec{}
	for _, spec := range presets {
		spot[spec.ID] = spec
	}
	checks := []struct {
		id                                string
		width, height, target, max, audio int
		gop, safe                         int
		tag                               string
	}{
		{ExportPresetBilibili4K60, 3840, 2160, 24000, 40000, 320, 120, 0, "bilibili_4k60"},
		{ExportPresetBilibili1080p60, 1920, 1080, 10000, 15000, 320, 120, 0, "bilibili_1080p60"},
		{ExportPresetBilibiliVertical1080p60, 1080, 1920, 8000, 12000, 320, 120, 48, "bilibili_9x16"},
		{ExportPresetDouyinVertical1080p60, 1080, 1920, 12000, 16000, 192, 120, 48, "douyin_9x16"},
		{ExportPresetDouyinLandscape1080p60, 1920, 1080, 12000, 16000, 192, 120, 0, "douyin_16x9"},
		{ExportPresetXiaohongshu34Vertical60, 1080, 1440, 12000, 16000, 192, 120, 0, "xhs_3x4"},
		{ExportPresetXiaohongshu916Vertical60, 1080, 1920, 12000, 16000, 192, 120, 48, "xhs_9x16"},
		{ExportPresetXiaohongshuLandscape60, 1920, 1080, 12000, 16000, 192, 120, 0, "xhs_16x9"},
		{ExportPresetYouTube2K60, 2560, 1440, 24000, 35000, 320, 60, 0, "yt_2k60"},
		{ExportPresetYouTube4K60, 3840, 2160, 45000, 65000, 320, 60, 0, "yt_4k60"},
		{ExportPresetYouTubeShorts1080p60, 1080, 1920, 12000, 16000, 192, 60, 48, "yt_shorts"},
	}
	for _, want := range checks {
		spec, ok := spot[want.id]
		if !ok {
			t.Fatalf("missing preset %s", want.id)
		}
		if spec.Width != want.width || spec.Height != want.height || spec.TargetBitrateKbps != want.target || spec.MaxBitrateKbps != want.max || spec.AudioBitrateKbps != want.audio || spec.GOP != want.gop || spec.SafeZoneShiftY != want.safe || spec.FileTag != want.tag {
			t.Fatalf("preset %s = %+v, want %dx%d target=%d max=%d audio=%d gop=%d safe=%d tag=%s", want.id, spec, want.width, want.height, want.target, want.max, want.audio, want.gop, want.safe, want.tag)
		}
	}

	// SupportedExportPresets must return a copy.
	presets[0].Width = 1
	if SupportedExportPresets()[0].Width == 1 {
		t.Fatalf("SupportedExportPresets leaked catalog slice")
	}
}

func TestResolveExportPreset(t *testing.T) {
	for _, id := range []string{"", "default", " DEFAULT ", "Default"} {
		spec, fit, err := ResolveExportPreset(id, VerticalFitCenterCrop)
		if err != nil || !spec.IsDefault() || fit != "" {
			t.Fatalf("ResolveExportPreset(%q) = %+v fit=%q err=%v, want default", id, spec, fit, err)
		}
	}

	spec, fit := mustPreset(t, " DouYin_Vertical_1080P60 ", "")
	if spec.ID != ExportPresetDouyinVertical1080p60 || fit != VerticalFitBlurBG {
		t.Fatalf("vertical default fit = %+v %q", spec, fit)
	}
	for _, wantFit := range []string{VerticalFitBlurBG, VerticalFitBlackBar, VerticalFitCenterCrop} {
		_, gotFit := mustPreset(t, ExportPresetDouyinVertical1080p60, wantFit)
		if gotFit != wantFit {
			t.Fatalf("vertical fit = %q want %q", gotFit, wantFit)
		}
	}
	if _, _, err := ResolveExportPreset(ExportPresetDouyinVertical1080p60, "bogus"); err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Fatalf("invalid vertical fit err=%v", err)
	}

	// Landscape presets ignore any vertical fit, even an unknown one.
	spec, fit = mustPreset(t, ExportPresetBilibili4K60, VerticalFitCenterCrop)
	if fit != "" || spec.IsVertical() {
		t.Fatalf("landscape fit = %+v %q", spec, fit)
	}
	if _, fit, err := ResolveExportPreset(ExportPresetBilibili4K60, "bogus"); err != nil || fit != "" {
		t.Fatalf("landscape bogus fit = %q err=%v, want ignored", fit, err)
	}

	if _, _, err := ResolveExportPreset("unknown_preset", ""); err == nil || !strings.Contains(err.Error(), "unknown_preset") {
		t.Fatalf("unknown preset err=%v", err)
	}
}

func TestExportPresetSpecMethods(t *testing.T) {
	var zero ExportPresetSpec
	if !zero.IsDefault() || zero.IsVertical() || zero.EncodeOptions() != (ffmpegprofile.EditEncodeOptions{}) {
		t.Fatalf("zero spec must be default with zero encode options: %+v", zero)
	}
	land, _ := mustPreset(t, ExportPresetBilibili4K60, "")
	if land.IsDefault() || land.IsVertical() {
		t.Fatalf("landscape classification wrong: %+v", land)
	}
	wantOpts := ffmpegprofile.EditEncodeOptions{TargetBitrateKbps: 24000, MaxBitrateKbps: 40000, BufSizeKbps: 80000, GOP: 120, ColorBT709: true, HEVCTagHVC1: true}
	if got := land.EncodeOptions(); got != wantOpts {
		t.Fatalf("EncodeOptions = %+v want %+v", got, wantOpts)
	}
	vert, _ := mustPreset(t, ExportPresetYouTubeShorts1080p60, "")
	if !vert.IsVertical() || vert.IsDefault() {
		t.Fatalf("shorts classification wrong: %+v", vert)
	}
}

func TestEffectiveEncodeSettingsWithPreset(t *testing.T) {
	def := EncodeSettings{FPS: 30, Quality: "high", VideoPreset: "n1"}
	if got := EffectiveEncodeFPS(def); got != 30 {
		t.Fatalf("default EffectiveEncodeFPS=%d want 30", got)
	}
	if got := EffectiveAudioBitrate(def); got != "192k" {
		t.Fatalf("default EffectiveAudioBitrate=%q want 192k", got)
	}

	spec, _ := mustPreset(t, ExportPresetBilibili4K60, "")
	withPreset := def
	withPreset.ExportPreset = spec
	if got := EffectiveEncodeFPS(withPreset); got != 60 {
		t.Fatalf("preset EffectiveEncodeFPS=%d want 60", got)
	}
	if got := EffectiveAudioBitrate(withPreset); got != "320k" {
		t.Fatalf("preset EffectiveAudioBitrate=%q want 320k", got)
	}

	// A hand-built spec with unset FPS/audio falls back to settings values.
	bare := def
	bare.ExportPreset = ExportPresetSpec{ID: "custom", Width: 1080, Height: 1920}
	if got := EffectiveEncodeFPS(bare); got != 30 {
		t.Fatalf("bare spec EffectiveEncodeFPS=%d want 30", got)
	}
	if got := EffectiveAudioBitrate(bare); got != "192k" {
		t.Fatalf("bare spec EffectiveAudioBitrate=%q want 192k", got)
	}
}

func TestBuildRetryProfilesWithPreset(t *testing.T) {
	caps := ffmpegprofile.CapabilitiesFromEncoders([]string{"hevc_nvenc", "h264_nvenc", "libx264"})
	def := EncodeSettings{VideoPreset: ffmpegprofile.UserPresetAuto, Caps: caps}
	profiles := BuildRetryProfiles(def)
	if profiles[0].ID != ffmpegprofile.UserPresetN1 {
		t.Fatalf("default auto chain first=%s want hevc n1: %+v", profiles[0].ID, profiles)
	}

	spec, fit := mustPreset(t, ExportPresetDouyinVertical1080p60, "")
	withPreset := def
	withPreset.ExportPreset = spec
	withPreset.VerticalFit = fit
	profiles = BuildRetryProfiles(withPreset)
	ids := make([]string, 0, len(profiles))
	for _, p := range profiles {
		ids = append(ids, p.ID)
	}
	if want := []string{"n1_h264", "c1"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("preset auto chain = %v want %v", ids, want)
	}

	manual := withPreset
	manual.VideoPreset = ffmpegprofile.UserPresetA1
	profiles = BuildRetryProfiles(manual)
	if len(profiles) != 2 || profiles[0].ID != "a1_h264" || profiles[1].ID != ffmpegprofile.UserPresetC1 {
		t.Fatalf("preset manual a1 chain = %+v", profiles)
	}
}

func TestPresetGeometryHelpers(t *testing.T) {
	if roundEven(607.49) != 608 || roundEven(270) != 270 || roundEven(0) != 2 || roundEven(1) != 2 {
		t.Fatalf("roundEven unexpected")
	}
	if w, h := squarePixelDimensions(ResolvedClip{Width: 1920, Height: 1080}); w != 1920 || h != 1080 {
		t.Fatalf("square 1080p = %dx%d", w, h)
	}
	if w, h := squarePixelDimensions(ResolvedClip{Width: 1706, Height: 960}); w != 1706 || h != 960 {
		t.Fatalf("square 1706x960 = %dx%d", w, h)
	}
	if w, h := squarePixelDimensions(ResolvedClip{Width: 1440, Height: 1080, SampleAspectRatio: "4:3"}); w != 1920 || h != 1080 {
		t.Fatalf("square SAR 4:3 = %dx%d want 1920x1080", w, h)
	}
	if w, h := squarePixelDimensions(ResolvedClip{Width: 1440, Height: 1080, DisplayAspectRatio: "16:9"}); w != 1920 || h != 1080 {
		t.Fatalf("square DAR-derived = %dx%d want 1920x1080", w, h)
	}

	fgW, fgH, offX, offY := computeContainBox(1920, 1080, 1080, 1920, 48)
	if fgW != 1080 || fgH != 608 || offX != 0 || offY != 608 {
		t.Fatalf("contain 9:16 safe = %d,%d,%d,%d want 1080,608,0,608", fgW, fgH, offX, offY)
	}
	_, _, _, offY = computeContainBox(1920, 1080, 1080, 1920, 0)
	if offY != 656 {
		t.Fatalf("contain 9:16 centered offY=%d want 656", offY)
	}
	fgW, fgH, offX, offY = computeContainBox(1920, 1080, 1080, 1440, 0)
	if fgW != 1080 || fgH != 608 || offX != 0 || offY != 416 {
		t.Fatalf("contain 3:4 = %d,%d,%d,%d want 1080,608,0,416", fgW, fgH, offX, offY)
	}
	// Less than 200px of slack: safe-zone shift must not apply.
	_, _, _, offY = computeContainBox(1920, 1080, 1920, 1200, 48)
	if offY != 60 {
		t.Fatalf("contain low-slack offY=%d want 60", offY)
	}
	// 4:3 source into 9:16: fgH=810 halves to odd offsets (555, shifted
	// 507) which must align down to even for yuv420p chroma.
	fgW, fgH, offX, offY = computeContainBox(1280, 960, 1080, 1920, 48)
	if fgW != 1080 || fgH != 810 || offX != 0 || offY != 506 {
		t.Fatalf("contain 4:3 safe = %d,%d,%d,%d want 1080,810,0,506", fgW, fgH, offX, offY)
	}
	_, _, _, offY = computeContainBox(1280, 960, 1080, 1920, 0)
	if offY != 554 {
		t.Fatalf("contain 4:3 centered offY=%d want 554 (even-aligned from 555)", offY)
	}

	if cropW, cropH := computeCenterCropBox(1920, 1080, 1080, 1920); cropW != 608 || cropH != 1080 {
		t.Fatalf("crop 9:16 = %dx%d want 608x1080", cropW, cropH)
	}
	if cropW, cropH := computeCenterCropBox(1920, 1080, 1080, 1440); cropW != 810 || cropH != 1080 {
		t.Fatalf("crop 3:4 = %dx%d want 810x1080", cropW, cropH)
	}
}

func assertFilterContains(t *testing.T, filter string, substrings ...string) {
	t.Helper()
	for _, sub := range substrings {
		if !strings.Contains(filter, sub) {
			t.Fatalf("filter missing %q:\n%s", sub, filter)
		}
	}
}

func assertFilterNotContains(t *testing.T, filter string, substrings ...string) {
	t.Helper()
	for _, sub := range substrings {
		if strings.Contains(filter, sub) {
			t.Fatalf("filter must not contain %q:\n%s", sub, filter)
		}
	}
}

func TestBuildTransitionFilterGraph_DefaultParity(t *testing.T) {
	clips := []ResolvedClip{
		{Duration: 3.203, Width: 1440, Height: 1080, SampleAspectRatio: "4:3"},
		{Duration: 2.801, Width: 1280, Height: 720},
		{Duration: 4, Width: 1920, Height: 1080},
	}
	trans := map[int]Transition{0: {Type: "fade", Duration: 0.301}}
	want, err := BuildTransitionFilterGraph(clips, trans, 60)
	if err != nil {
		t.Fatalf("default graph: %v", err)
	}
	got, err := BuildTransitionFilterGraphWithPreset(clips, trans, 60, ExportPresetSpec{}, "")
	if err != nil {
		t.Fatalf("default preset graph: %v", err)
	}
	if got.Filter != want.Filter || math.Abs(got.TotalDuration-want.TotalDuration) > 1e-9 {
		t.Fatalf("default parity mismatch:\n got %s (%f)\nwant %s (%f)", got.Filter, got.TotalDuration, want.Filter, want.TotalDuration)
	}
	if strings.Contains(want.Filter, "setparams=") {
		t.Fatalf("default graph must not stamp BT.709 setparams:\n%s", want.Filter)
	}
	// Explicit "default" ID spec is also the historical path.
	got, err = BuildTransitionFilterGraphWithPreset(clips, trans, 60, ExportPresetSpec{ID: ExportPresetDefault}, VerticalFitCenterCrop)
	if err != nil || got.Filter != want.Filter {
		t.Fatalf("explicit default parity: err=%v filter=%s", err, got.Filter)
	}
}

func TestBuildTransitionFilterGraphWithPreset_Horizontal(t *testing.T) {
	spec4k, _ := mustPreset(t, ExportPresetBilibili4K60, "")
	plan, err := BuildTransitionFilterGraphWithPreset([]ResolvedClip{
		{Duration: 3, Width: 1920, Height: 1080},
		{Duration: 2, Width: 1280, Height: 720},
	}, nil, 60, spec4k, "")
	if err != nil {
		t.Fatalf("4k graph: %v", err)
	}
	assertFilterContains(t, plan.Filter,
		"[v_base]scale=3840:2160:flags=lanczos,pad=3840:2160:0:0:black,setsar=1/1,format=yuv420p,setparams=color_primaries=bt709:color_trc=bt709:colorspace=bt709:range=tv[v]",
		"concat=n=2:v=1:a=1[v_base][a]",
	)
	assertFilterNotContains(t, plan.Filter, "split=2", "overlay=")
	if math.Abs(plan.TotalDuration-5) > 1e-9 {
		t.Fatalf("total=%f want 5", plan.TotalDuration)
	}

	// Same-size landscape target only stamps BT.709 frame metadata.
	specLand, _ := mustPreset(t, ExportPresetDouyinLandscape1080p60, "")
	plan, err = BuildTransitionFilterGraphWithPreset([]ResolvedClip{
		{Duration: 3, Width: 1920, Height: 1080},
	}, nil, 60, specLand, "")
	if err != nil {
		t.Fatalf("same-size graph: %v", err)
	}
	assertFilterContains(t, plan.Filter, "[v0]null[v_base]", "[v_base]setparams=color_primaries=bt709:color_trc=bt709:colorspace=bt709:range=tv[v]")
	assertFilterNotContains(t, plan.Filter, "[v_base]null[v]")

	// A same-size spec without BT.709 keeps the plain null fast path.
	plain := specLand
	plain.ColorBT709 = false
	plan, err = BuildTransitionFilterGraphWithPreset([]ResolvedClip{
		{Duration: 3, Width: 1920, Height: 1080},
	}, nil, 60, plain, "")
	if err != nil {
		t.Fatalf("same-size plain graph: %v", err)
	}
	assertFilterContains(t, plan.Filter, "[v_base]null[v]")
	assertFilterNotContains(t, plan.Filter, "setparams=")

	// 1280x960-style source (1706x960 square pixels) upscales to 1920x1080.
	spec1080, _ := mustPreset(t, ExportPresetBilibili1080p60, "")
	plan, err = BuildTransitionFilterGraphWithPreset([]ResolvedClip{
		{Duration: 3, Width: 1706, Height: 960},
	}, nil, 60, spec1080, "")
	if err != nil {
		t.Fatalf("1706 graph: %v", err)
	}
	// Explicit Go-computed foreground: roundEven(1706*1.125)=1920 fills the
	// width exactly instead of FFmpeg landing at 1919 plus a 1px black edge.
	assertFilterContains(t, plan.Filter, "scale=1706:960:force_original_aspect_ratio=decrease:flags=lanczos,pad=1706:960:(ow-iw)/2:(oh-ih)/2", "[v_base]scale=1920:1080:flags=lanczos,pad=1920:1080:0:0:black,setsar=1/1,format=yuv420p,setparams=color_primaries=bt709:color_trc=bt709:colorspace=bt709:range=tv[v]")
}

func TestBuildTransitionFilterGraphWithPreset_VerticalFits(t *testing.T) {
	src := []ResolvedClip{{Duration: 3, Width: 1920, Height: 1080}}

	spec, _ := mustPreset(t, ExportPresetDouyinVertical1080p60, VerticalFitBlurBG)
	plan, err := BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, VerticalFitBlurBG)
	if err != nil {
		t.Fatalf("blur graph: %v", err)
	}
	assertFilterContains(t, plan.Filter,
		"[v_base]split=2[v_bg_in][v_fg_in]",
		"[v_bg_in]scale=270:480:force_original_aspect_ratio=increase,crop=270:480,boxblur=10:2,scale=1080:1920:flags=bilinear,setsar=1/1[v_bg]",
		"[v_fg_in]scale=1080:608:flags=lanczos,setsar=1/1[v_fg]",
		"[v_bg][v_fg]overlay=0:608:format=auto,setsar=1/1,format=yuv420p,setparams=color_primaries=bt709:color_trc=bt709:colorspace=bt709:range=tv[v]",
	)

	// Empty fit passed directly defaults to blur_bg.
	plan, err = BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, "")
	if err != nil {
		t.Fatalf("blur default graph: %v", err)
	}
	assertFilterContains(t, plan.Filter, "split=2", "overlay=0:608:")

	plan, err = BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, VerticalFitBlackBar)
	if err != nil {
		t.Fatalf("black graph: %v", err)
	}
	assertFilterContains(t, plan.Filter, "[v_base]scale=1080:608:flags=lanczos,pad=1080:1920:0:608:black,setsar=1/1,format=yuv420p,setparams=color_primaries=bt709:color_trc=bt709:colorspace=bt709:range=tv[v]")
	assertFilterNotContains(t, plan.Filter, "split=2", "overlay=")

	plan, err = BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, VerticalFitCenterCrop)
	if err != nil {
		t.Fatalf("crop graph: %v", err)
	}
	assertFilterContains(t, plan.Filter, "[v_base]crop=608:1080,scale=1080:1920:flags=lanczos,setsar=1/1,format=yuv420p,setparams=color_primaries=bt709:color_trc=bt709:colorspace=bt709:range=tv[v]")

	if _, err := BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, "bogus"); err == nil {
		t.Fatalf("bogus vertical fit must error")
	}

	// 1706x960 source lands on the same safe-zone box for 9:16.
	spec960, _ := mustPreset(t, ExportPresetDouyinVertical1080p60, VerticalFitBlackBar)
	plan, err = BuildTransitionFilterGraphWithPreset([]ResolvedClip{{Duration: 3, Width: 1706, Height: 960}}, nil, 60, spec960, VerticalFitBlackBar)
	if err != nil {
		t.Fatalf("1706 vertical graph: %v", err)
	}
	assertFilterContains(t, plan.Filter, "pad=1080:1920:0:608:black")
}

func TestBuildTransitionFilterGraphWithPreset_Xiaohongshu34(t *testing.T) {
	src := []ResolvedClip{{Duration: 3, Width: 1920, Height: 1080}}
	spec, _ := mustPreset(t, ExportPresetXiaohongshu34Vertical60, VerticalFitBlurBG)

	plan, err := BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, VerticalFitBlurBG)
	if err != nil {
		t.Fatalf("3:4 blur: %v", err)
	}
	assertFilterContains(t, plan.Filter,
		"[v_bg_in]scale=270:360:force_original_aspect_ratio=increase,crop=270:360,boxblur=10:2,scale=1080:1440:flags=bilinear",
		"overlay=0:416:format=auto",
	)

	plan, err = BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, VerticalFitBlackBar)
	if err != nil {
		t.Fatalf("3:4 black: %v", err)
	}
	assertFilterContains(t, plan.Filter, "pad=1080:1440:0:416:black")

	plan, err = BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, VerticalFitCenterCrop)
	if err != nil {
		t.Fatalf("3:4 crop: %v", err)
	}
	assertFilterContains(t, plan.Filter, "[v_base]crop=810:1080,scale=1080:1440:flags=lanczos")
}

func TestBuildTransitionFilterGraphWithPreset_SARSourceAndTrimFade(t *testing.T) {
	spec, _ := mustPreset(t, ExportPresetDouyinVertical1080p60, VerticalFitBlackBar)
	plan, err := BuildTransitionFilterGraphWithPreset([]ResolvedClip{
		{Duration: 3, Width: 1440, Height: 1080, SampleAspectRatio: "4:3"},
		{Duration: 2, Width: 1920, Height: 1080},
	}, nil, 60, spec, VerticalFitBlackBar)
	if err != nil {
		t.Fatalf("SAR graph: %v", err)
	}
	// First clip expands 1440@4:3 to its Go-computed 1920x1080 square-pixel
	// size with lanczos; with base 1920x1080 the 9:16 contain box matches a
	// native 1080p source.
	assertFilterContains(t, plan.Filter,
		"[0:v]scale=1920:1080:flags=lanczos,setsar=1/1,scale=1920:1080:force_original_aspect_ratio=decrease:flags=lanczos",
		"pad=1080:1920:0:608:black",
	)
	if strings.Count(plan.Filter, "flags=lanczos,setsar=1/1,") != 1 {
		t.Fatalf("only the SAR clip should get the expansion prefix:\n%s", plan.Filter)
	}
	assertFilterNotContains(t, plan.Filter, "setsar=4/3", "trunc(iw*sar")

	// DAR-only clip (no in-stream SAR): ClipSampleAspectRatio derives 4/3
	// from the 16:9 DAR, and the explicit Go-sized scale must expand it —
	// FFmpeg's runtime sar would be 1 for such a stream.
	plan, err = BuildTransitionFilterGraphWithPreset([]ResolvedClip{
		{Duration: 3, Width: 1440, Height: 1080, DisplayAspectRatio: "16:9"},
		{Duration: 2, Width: 1920, Height: 1080},
	}, nil, 60, spec, VerticalFitBlackBar)
	if err != nil {
		t.Fatalf("DAR-only graph: %v", err)
	}
	assertFilterContains(t, plan.Filter,
		"[0:v]scale=1920:1080:flags=lanczos,setsar=1/1,",
		"pad=1080:1920:0:608:black",
	)

	// Single trimmed clip keeps trim inside stage A.
	trimmed := []ResolvedClip{{Duration: 5, Width: 1920, Height: 1080, HasTrim: true, TrimStart: 1, TrimEnd: 4}}
	plan, err = BuildTransitionFilterGraphWithPreset(trimmed, nil, 60, spec, VerticalFitBlackBar)
	if err != nil {
		t.Fatalf("trimmed graph: %v", err)
	}
	assertFilterContains(t, plan.Filter, "[v0]null[v_base]", "trim=start=1.000000:duration=3.000000", "atrim=start=1.000000:duration=3.000000")
	if math.Abs(plan.TotalDuration-3) > 1e-9 {
		t.Fatalf("trimmed total=%f want 3", plan.TotalDuration)
	}

	// Fade across clips joins into [v_base]/[a] before the canvas wrap.
	plan, err = BuildTransitionFilterGraphWithPreset([]ResolvedClip{
		{Duration: 3, Width: 1920, Height: 1080},
		{Duration: 2, Width: 1920, Height: 1080},
	}, map[int]Transition{0: {Type: "fade", Duration: 0.3}}, 60, spec, VerticalFitBlackBar)
	if err != nil {
		t.Fatalf("fade graph: %v", err)
	}
	assertFilterContains(t, plan.Filter,
		"xfade=transition=fade:duration=0.300000:offset=2.700000[v_base]",
		"acrossfade=d=0.300000:c1=tri:c2=tri[a]",
		"pad=1080:1920:0:608:black",
	)
	if math.Abs(plan.TotalDuration-4.7) > 1e-9 {
		t.Fatalf("fade total=%f want 4.7", plan.TotalDuration)
	}
}

func TestBuildTransitionFilterGraphWithPreset_RejectsInvalidPreset(t *testing.T) {
	src := []ResolvedClip{{Duration: 3, Width: 1920, Height: 1080}}
	for _, spec := range []ExportPresetSpec{
		{ID: "custom", Width: 1081, Height: 1920},
		{ID: "custom", Width: 0, Height: 1920},
		{ID: "custom", Width: 1080, Height: -2},
	} {
		if _, err := BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, ""); err == nil {
			t.Fatalf("invalid preset %+v must error", spec)
		}
	}
	// Horizontal presets ignore the vertical fit even when called directly.
	spec, _ := mustPreset(t, ExportPresetBilibili4K60, "")
	if _, err := BuildTransitionFilterGraphWithPreset(src, nil, 60, spec, "bogus"); err != nil {
		t.Fatalf("horizontal preset must ignore vertical fit: %v", err)
	}
}
