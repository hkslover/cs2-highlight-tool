package ffmpegprofile

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeUserPreset(t *testing.T) {
	if got := NormalizeUserPreset("N1"); got != UserPresetN1 {
		t.Fatalf("NormalizeUserPreset(N1) = %q", got)
	}
	if got := NormalizeUserPreset("bad"); got != UserPresetAuto {
		t.Fatalf("NormalizeUserPreset(bad) = %q", got)
	}
}

func TestResolveVideoPreset_PreservesAutoAndReportsEffectiveEncoder(t *testing.T) {
	resolved := ResolveVideoPreset(UserPresetAuto, UserPresetN1, []string{"hevc_nvenc", "libx264"})
	if resolved.RequestedPreset != UserPresetAuto {
		t.Fatalf("requested preset = %q, want auto", resolved.RequestedPreset)
	}
	if resolved.EffectivePreset != UserPresetN1 || resolved.Encoder != "hevc_nvenc" {
		t.Fatalf("effective profile = %+v, want n1/hevc_nvenc", resolved)
	}
	if resolved.Status != VideoPresetStatusReady {
		t.Fatalf("status = %q, want ready", resolved.Status)
	}
}

func TestResolveVideoPreset_ReportsHardwareH264Fallback(t *testing.T) {
	resolved := ResolveVideoPreset(UserPresetAuto, "", []string{"h264_nvenc", "libx264"})
	if resolved.EffectivePreset != internalPresetN1H264 || resolved.Encoder != "h264_nvenc" {
		t.Fatalf("effective profile = %+v, want n1_h264/h264_nvenc", resolved)
	}
	if resolved.Status != VideoPresetStatusReady {
		t.Fatalf("status = %q, want ready", resolved.Status)
	}
}

func TestResolveVideoPreset_MarksMissingDetectionPending(t *testing.T) {
	resolved := ResolveVideoPreset(UserPresetAuto, "", nil)
	if resolved.EffectivePreset != UserPresetC1 || resolved.Encoder != "libx264" {
		t.Fatalf("fallback profile = %+v, want c1/libx264", resolved)
	}
	if resolved.Status != VideoPresetStatusPending {
		t.Fatalf("status = %q, want pending", resolved.Status)
	}
}

func TestResolveVideoPresetManualUsesRequestedProfile(t *testing.T) {
	resolved := ResolveVideoPreset(UserPresetN1, UserPresetA1, []string{"hevc_amf"})
	if resolved.RequestedPreset != UserPresetN1 || resolved.EffectivePreset != UserPresetN1 || resolved.Encoder != "hevc_nvenc" {
		t.Fatalf("manual resolution = %+v, want n1/hevc_nvenc", resolved)
	}
	if resolved.Status != VideoPresetStatusManual {
		t.Fatalf("status = %q, want manual", resolved.Status)
	}
}

func TestResolveProfile_AutoPriority(t *testing.T) {
	caps := CapabilitiesFromEncoders([]string{"h264_nvenc", "libx264"})
	resolved := ResolveProfile(UserPresetAuto, caps)
	if resolved.SelectedProfile.ID != internalPresetN1H264 {
		t.Fatalf("auto selected = %q, want %q", resolved.SelectedProfile.ID, internalPresetN1H264)
	}

	caps2 := CapabilitiesFromEncoders([]string{"hevc_qsv", "libx264"})
	resolved2 := ResolveProfile(UserPresetAuto, caps2)
	if resolved2.SelectedProfile.ID != UserPresetI1 {
		t.Fatalf("auto selected = %q, want %q", resolved2.SelectedProfile.ID, UserPresetI1)
	}
}

func TestResolveProfile_ManualFallback(t *testing.T) {
	caps := CapabilitiesFromEncoders([]string{"h264_amf", "libx264"})
	resolved := ResolveProfile(UserPresetA1, caps)
	if resolved.SelectedProfile.ID != internalPresetA1H264 {
		t.Fatalf("manual a1 selected = %q, want %q", resolved.SelectedProfile.ID, internalPresetA1H264)
	}

	caps2 := CapabilitiesFromEncoders([]string{"libx264"})
	resolved2 := ResolveProfile(UserPresetN1, caps2)
	if resolved2.SelectedProfile.ID != UserPresetC1 {
		t.Fatalf("manual n1 selected = %q, want %q", resolved2.SelectedProfile.ID, UserPresetC1)
	}
}

func TestResolveProfile_ManualWithoutCapabilitiesKeepsUserPreset(t *testing.T) {
	resolved := ResolveProfile(UserPresetN1, CapabilitiesFromEncoders(nil))
	if resolved.SelectedProfile.ID != UserPresetN1 {
		t.Fatalf("manual n1 with empty capabilities selected = %q, want %q", resolved.SelectedProfile.ID, UserPresetN1)
	}
}

func TestBuildRetryChain_AutoAndManual(t *testing.T) {
	caps := CapabilitiesFromEncoders([]string{"hevc_nvenc", "h264_nvenc", "libx264"})
	manual := BuildRetryChain(UserPresetN1, caps)
	if len(manual) != 3 {
		t.Fatalf("manual retry len=%d want 3", len(manual))
	}
	if manual[0].ID != UserPresetN1 || manual[1].ID != internalPresetN1H264 || manual[2].ID != UserPresetC1 {
		t.Fatalf("manual retry chain = %+v", manual)
	}

	auto := BuildRetryChain(UserPresetAuto, caps)
	if len(auto) == 0 || auto[len(auto)-1].ID != UserPresetC1 {
		t.Fatalf("auto retry chain must end with c1: %+v", auto)
	}
}

func TestBuildRetryChain_ManualIncludesUserPresetEvenIfDetectionSaysUnavailable(t *testing.T) {
	caps := CapabilitiesFromEncoders([]string{"h264_nvenc", "libx264"})
	manual := BuildRetryChain(UserPresetN1, caps)
	if len(manual) != 3 {
		t.Fatalf("manual retry len=%d want 3", len(manual))
	}
	if manual[0].ID != UserPresetN1 || manual[1].ID != internalPresetN1H264 || manual[2].ID != UserPresetC1 {
		t.Fatalf("manual retry chain = %+v", manual)
	}
}

func profileIDs(profiles []Profile) []string {
	ids := make([]string, 0, len(profiles))
	for _, p := range profiles {
		ids = append(ids, p.ID)
	}
	return ids
}

func TestNormalizeCodecPreference(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", CodecPreferenceAny},
		{"any", CodecPreferenceAny},
		{" ANY ", CodecPreferenceAny},
		{"h264", CodecPreferenceH264},
		{" H264 ", CodecPreferenceH264},
		{"hevc", CodecPreferenceHEVC},
		{"HEVC", CodecPreferenceHEVC},
		{"bad", CodecPreferenceAny},
	}
	for _, tc := range cases {
		if got := NormalizeCodecPreference(tc.in); got != tc.want {
			t.Fatalf("NormalizeCodecPreference(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestIsH264AndHEVCProfileID(t *testing.T) {
	for _, id := range []string{UserPresetC1, internalPresetN1H264, internalPresetA1H264, internalPresetI1H264, "h264_nvenc", "LIBX264"} {
		if !IsH264ProfileID(id) || IsHEVCProfileID(id) {
			t.Fatalf("IsH264ProfileID(%q) classification wrong", id)
		}
	}
	for _, id := range []string{UserPresetN1, UserPresetA1, UserPresetI1, "hevc_qsv"} {
		if !IsHEVCProfileID(id) || IsH264ProfileID(id) {
			t.Fatalf("IsHEVCProfileID(%q) classification wrong", id)
		}
	}
	if IsH264ProfileID("bad") || IsHEVCProfileID("bad") || IsH264ProfileID("") {
		t.Fatalf("unknown profile must be neither H264 nor HEVC")
	}
}

func TestResolveOrderWithCodec(t *testing.T) {
	cases := []struct {
		name string
		user string
		pref string
		want []string
	}{
		{"any auto", UserPresetAuto, CodecPreferenceAny, DefaultAutoResolveOrder()},
		{"unknown pref auto", UserPresetAuto, "bad", DefaultAutoResolveOrder()},
		{"any manual", UserPresetN1, "", ManualResolveOrder(UserPresetN1)},
		{"h264 auto", UserPresetAuto, CodecPreferenceH264, []string{internalPresetN1H264, internalPresetA1H264, internalPresetI1H264, UserPresetC1}},
		{"h264 n1", UserPresetN1, CodecPreferenceH264, []string{internalPresetN1H264, UserPresetC1}},
		{"h264 a1", UserPresetA1, CodecPreferenceH264, []string{internalPresetA1H264, UserPresetC1}},
		{"h264 i1", UserPresetI1, CodecPreferenceH264, []string{internalPresetI1H264, UserPresetC1}},
		{"h264 c1", UserPresetC1, CodecPreferenceH264, []string{UserPresetC1}},
		{"hevc auto", UserPresetAuto, CodecPreferenceHEVC, []string{UserPresetN1, UserPresetA1, UserPresetI1, UserPresetC1}},
		{"hevc n1", UserPresetN1, CodecPreferenceHEVC, []string{UserPresetN1, UserPresetC1}},
		{"hevc c1", UserPresetC1, CodecPreferenceHEVC, []string{UserPresetC1}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveOrderWithCodec(tc.user, tc.pref); !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("ResolveOrderWithCodec(%q,%q) = %v, want %v", tc.user, tc.pref, got, tc.want)
			}
		})
	}
}

func TestBuildRetryChainWithCodec_H264(t *testing.T) {
	allCaps := CapabilitiesFromEncoders([]string{"hevc_nvenc", "hevc_amf", "hevc_qsv", "h264_nvenc", "h264_amf", "h264_qsv", "libx264"})
	if got, want := profileIDs(BuildRetryChainWithCodec(UserPresetAuto, allCaps, CodecPreferenceH264)), []string{internalPresetN1H264, internalPresetA1H264, internalPresetI1H264, UserPresetC1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("auto full caps = %v, want %v", got, want)
	}

	nvencOnly := CapabilitiesFromEncoders([]string{"h264_nvenc", "libx264"})
	if got, want := profileIDs(BuildRetryChainWithCodec(UserPresetAuto, nvencOnly, CodecPreferenceH264)), []string{internalPresetN1H264, UserPresetC1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("auto nvenc only = %v, want %v", got, want)
	}

	cpuOnly := CapabilitiesFromEncoders([]string{"libx264"})
	if got, want := profileIDs(BuildRetryChainWithCodec(UserPresetAuto, cpuOnly, CodecPreferenceH264)), []string{UserPresetC1}; !reflect.DeepEqual(got, want) {
		t.Fatalf("auto cpu only = %v, want %v", got, want)
	}

	// Manual presets are not filtered by capabilities, mirroring BuildRetryChain.
	manualCases := []struct {
		user string
		want []string
	}{
		{UserPresetN1, []string{internalPresetN1H264, UserPresetC1}},
		{UserPresetA1, []string{internalPresetA1H264, UserPresetC1}},
		{UserPresetI1, []string{internalPresetI1H264, UserPresetC1}},
		{UserPresetC1, []string{UserPresetC1}},
	}
	for _, tc := range manualCases {
		if got := profileIDs(BuildRetryChainWithCodec(tc.user, cpuOnly, CodecPreferenceH264)); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("manual %s = %v, want %v", tc.user, got, tc.want)
		}
	}

	// Any (and unknown preferences) delegate to the historical chain, which
	// itself delegates to the codec-aware builder.
	if got, want := profileIDs(BuildRetryChainWithCodec(UserPresetAuto, allCaps, CodecPreferenceAny)), profileIDs(BuildRetryChain(UserPresetAuto, allCaps)); !reflect.DeepEqual(got, want) {
		t.Fatalf("any pref = %v, want historical %v", got, want)
	}
	if got, want := profileIDs(BuildRetryChainWithCodec(UserPresetN1, allCaps, "bad")), profileIDs(BuildRetryChain(UserPresetN1, allCaps)); !reflect.DeepEqual(got, want) {
		t.Fatalf("unknown pref = %v, want historical %v", got, want)
	}
}

func argsHasPair(args []string, key string, value string) bool {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == key && args[i+1] == value {
			return true
		}
	}
	return false
}

func argsHasToken(args []string, token string) bool {
	for _, a := range args {
		if a == token {
			return true
		}
	}
	return false
}

func countToken(args []string, token string) int {
	n := 0
	for _, a := range args {
		if a == token {
			n++
		}
	}
	return n
}

var allEditProfileIDs = []string{
	UserPresetC1, UserPresetN1, UserPresetA1, UserPresetI1,
	internalPresetN1H264, internalPresetA1H264, internalPresetI1H264,
}

func TestBuildEditEncodeArgsWithOptions_ZeroValueDelegates(t *testing.T) {
	for _, id := range allEditProfileIDs {
		want, err := BuildEditEncodeArgs(id, EditQualityHigh)
		if err != nil {
			t.Fatalf("BuildEditEncodeArgs(%s): %v", id, err)
		}
		got, err := BuildEditEncodeArgsWithOptions(id, EditQualityHigh, EditEncodeOptions{})
		if err != nil {
			t.Fatalf("BuildEditEncodeArgsWithOptions(%s): %v", id, err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("zero options for %s = %v, want %v", id, got, want)
		}
	}
	if _, err := BuildEditEncodeArgsWithOptions("bad", EditQualityHigh, EditEncodeOptions{}); err == nil {
		t.Fatalf("unknown profile with zero options must error")
	}
	if _, err := BuildEditEncodeArgsWithOptions("bad", EditQualityHigh, EditEncodeOptions{MaxBitrateKbps: 16000}); err == nil {
		t.Fatalf("unknown profile with capped options must error")
	}
}

func TestBuildEditEncodeArgsWithOptions_CappedBitrate(t *testing.T) {
	opts := EditEncodeOptions{TargetBitrateKbps: 12000, MaxBitrateKbps: 16000, BufSizeKbps: 32000, GOP: 120, ColorBT709: true, HEVCTagHVC1: true}
	cases := []struct {
		id        string
		encoder   string
		pairs     [][2]string
		forbidden []string // tokens that must not appear anywhere
	}{
		{UserPresetC1, "libx264", [][2]string{{"-crf", "17"}, {"-maxrate", "16000k"}, {"-bufsize", "32000k"}, {"-g", "120"}, {"-profile:v", "high"}, {"-pix_fmt", "yuv420p"}}, []string{"-b:v", "-tag:v", "-rc"}},
		{internalPresetN1H264, "h264_nvenc", [][2]string{{"-rc", "vbr"}, {"-b:v", "12000k"}, {"-maxrate", "16000k"}, {"-bufsize", "32000k"}, {"-g", "120"}, {"-profile:v", "high"}, {"-pix_fmt", "yuv420p"}}, []string{"constqp", "-qp", "-tag:v"}},
		{internalPresetA1H264, "h264_amf", [][2]string{{"-rc", "vbr_peak"}, {"-b:v", "12000k"}, {"-maxrate", "16000k"}, {"-bufsize", "32000k"}, {"-g", "120"}, {"-profile:v", "high"}, {"-pix_fmt", "yuv420p"}}, []string{"cqp", "-qp", "-tag:v"}},
		{internalPresetI1H264, "h264_qsv", [][2]string{{"-b:v", "12000k"}, {"-maxrate", "16000k"}, {"-bufsize", "32000k"}, {"-g", "120"}, {"-profile:v", "high"}, {"-pix_fmt", "nv12"}}, []string{"-q:v", "-tag:v"}},
		{UserPresetN1, "hevc_nvenc", [][2]string{{"-rc", "vbr"}, {"-b:v", "12000k"}, {"-maxrate", "16000k"}, {"-bufsize", "32000k"}, {"-g", "120"}, {"-pix_fmt", "yuv420p"}, {"-tag:v", "hvc1"}}, []string{"constqp", "-qp", "-profile:v"}},
		{UserPresetA1, "hevc_amf", [][2]string{{"-rc", "vbr_peak"}, {"-b:v", "12000k"}, {"-maxrate", "16000k"}, {"-bufsize", "32000k"}, {"-g", "120"}, {"-pix_fmt", "yuv420p"}, {"-tag:v", "hvc1"}}, []string{"cqp", "-qp", "-profile:v"}},
		{UserPresetI1, "hevc_qsv", [][2]string{{"-b:v", "12000k"}, {"-maxrate", "16000k"}, {"-bufsize", "32000k"}, {"-g", "120"}, {"-pix_fmt", "nv12"}, {"-tag:v", "hvc1"}}, []string{"-q:v", "-profile:v"}},
	}
	colorPairs := [][2]string{{"-colorspace", "bt709"}, {"-color_primaries", "bt709"}, {"-color_trc", "bt709"}, {"-color_range", "tv"}}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			args, err := BuildEditEncodeArgsWithOptions(tc.id, EditQualityHigh, opts)
			if err != nil {
				t.Fatalf("BuildEditEncodeArgsWithOptions(%s): %v", tc.id, err)
			}
			if !argsHasPair(args, "-c:v", tc.encoder) {
				t.Fatalf("%s args missing encoder %s: %v", tc.id, tc.encoder, args)
			}
			for _, pair := range append(append([][2]string{}, tc.pairs...), colorPairs...) {
				if !argsHasPair(args, pair[0], pair[1]) {
					t.Fatalf("%s args missing pair %v: %v", tc.id, pair, args)
				}
			}
			for _, tok := range tc.forbidden {
				if argsHasToken(args, tok) {
					t.Fatalf("%s args must not contain %q: %v", tc.id, tok, args)
				}
			}
		})
	}
}

func TestBuildEditEncodeArgsWithOptions_CappedDefaults(t *testing.T) {
	args, err := BuildEditEncodeArgsWithOptions(internalPresetN1H264, EditQualityHigh, EditEncodeOptions{MaxBitrateKbps: 16000})
	if err != nil {
		t.Fatalf("defaults: %v", err)
	}
	for _, pair := range [][2]string{{"-b:v", "12000k"}, {"-maxrate", "16000k"}, {"-bufsize", "32000k"}, {"-g", "120"}} {
		if !argsHasPair(args, pair[0], pair[1]) {
			t.Fatalf("default capped args missing %v: %v", pair, args)
		}
	}
	// Explicit GOP overrides the default in capped mode.
	args, err = BuildEditEncodeArgsWithOptions(internalPresetN1H264, EditQualityHigh, EditEncodeOptions{MaxBitrateKbps: 16000, GOP: 60})
	if err != nil {
		t.Fatalf("explicit gop: %v", err)
	}
	if !argsHasPair(args, "-g", "60") || countToken(args, "-g") != 1 {
		t.Fatalf("explicit gop args = %v", args)
	}
}

func TestBuildEditEncodeArgsWithOptions_UncappedTailAndGOP(t *testing.T) {
	// Colour/tag only: base args plus tail; hvc1 only for HEVC profiles.
	base, err := BuildEditEncodeArgs(UserPresetN1, EditQualityHigh)
	if err != nil {
		t.Fatalf("base: %v", err)
	}
	got, err := BuildEditEncodeArgsWithOptions(UserPresetN1, EditQualityHigh, EditEncodeOptions{ColorBT709: true, HEVCTagHVC1: true})
	if err != nil {
		t.Fatalf("tail: %v", err)
	}
	if !reflect.DeepEqual(got[:len(base)], base) {
		t.Fatalf("uncapped args must keep base prefix: got %v base %v", got, base)
	}
	if !argsHasPair(got, "-colorspace", "bt709") || !argsHasPair(got, "-tag:v", "hvc1") {
		t.Fatalf("uncapped tail missing colour/tag: %v", got)
	}

	got, err = BuildEditEncodeArgsWithOptions(internalPresetN1H264, EditQualityHigh, EditEncodeOptions{ColorBT709: true, HEVCTagHVC1: true})
	if err != nil {
		t.Fatalf("h264 tail: %v", err)
	}
	if argsHasToken(got, "-tag:v") {
		t.Fatalf("hvc1 tag must not be added to H264 profiles: %v", got)
	}

	// GOP only: replaced in place when present, appended for AMF (no -g in base).
	got, err = BuildEditEncodeArgsWithOptions(UserPresetN1, EditQualityHigh, EditEncodeOptions{GOP: 60})
	if err != nil {
		t.Fatalf("gop replace: %v", err)
	}
	if !argsHasPair(got, "-g", "60") || countToken(got, "-g") != 1 {
		t.Fatalf("gop replace args = %v", got)
	}
	got, err = BuildEditEncodeArgsWithOptions(UserPresetA1, EditQualityHigh, EditEncodeOptions{GOP: 60})
	if err != nil {
		t.Fatalf("gop append: %v", err)
	}
	if !argsHasPair(got, "-g", "60") || countToken(got, "-g") != 1 {
		t.Fatalf("gop append args = %v", got)
	}
}

func TestBuildEditEncodeArgs(t *testing.T) {
	args, err := BuildEditEncodeArgs(UserPresetN1, EditQualityHigh)
	if err != nil {
		t.Fatalf("BuildEditEncodeArgs: %v", err)
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "hevc_nvenc") {
		t.Fatalf("unexpected args: %v", args)
	}
}

func TestBuildRecordingEncodeArgs_MapsQualityForSoftwareAndHardwareProfiles(t *testing.T) {
	tests := []struct {
		name      string
		profileID string
		quality   string
		want      string
	}{
		{name: "c1 standard", profileID: UserPresetC1, quality: EditQualityStandard, want: "-crf 10"},
		{name: "c1 high keeps existing default", profileID: UserPresetC1, quality: EditQualityHigh, want: "-crf 4"},
		{name: "c1 ultra", profileID: UserPresetC1, quality: EditQualityUltra, want: "-crf 2"},
		{name: "n1 standard", profileID: UserPresetN1, quality: EditQualityStandard, want: "-qp 20"},
		{name: "n1 high keeps existing default", profileID: UserPresetN1, quality: EditQualityHigh, want: "-qp 14"},
		{name: "n1 ultra", profileID: UserPresetN1, quality: EditQualityUltra, want: "-qp 10"},
		{name: "a1 standard", profileID: UserPresetA1, quality: EditQualityStandard, want: "-qp 20"},
		{name: "a1 high keeps existing default", profileID: UserPresetA1, quality: EditQualityHigh, want: "-qp 12"},
		{name: "a1 ultra", profileID: UserPresetA1, quality: EditQualityUltra, want: "-qp 8"},
		{name: "i1 standard", profileID: UserPresetI1, quality: EditQualityStandard, want: "-q:v 20"},
		{name: "i1 high keeps existing default", profileID: UserPresetI1, quality: EditQualityHigh, want: "-q:v 12"},
		{name: "i1 ultra", profileID: UserPresetI1, quality: EditQualityUltra, want: "-q:v 8"},
		{name: "n1 h264 standard", profileID: internalPresetN1H264, quality: EditQualityStandard, want: "-qp 22"},
		{name: "n1 h264 high keeps existing default", profileID: internalPresetN1H264, quality: EditQualityHigh, want: "-qp 16"},
		{name: "n1 h264 ultra", profileID: internalPresetN1H264, quality: EditQualityUltra, want: "-qp 12"},
		{name: "a1 h264 standard", profileID: internalPresetA1H264, quality: EditQualityStandard, want: "-qp 22"},
		{name: "a1 h264 high keeps existing default", profileID: internalPresetA1H264, quality: EditQualityHigh, want: "-qp 14"},
		{name: "a1 h264 ultra", profileID: internalPresetA1H264, quality: EditQualityUltra, want: "-qp 10"},
		{name: "i1 h264 standard", profileID: internalPresetI1H264, quality: EditQualityStandard, want: "-q:v 22"},
		{name: "i1 h264 high keeps existing default", profileID: internalPresetI1H264, quality: EditQualityHigh, want: "-q:v 14"},
		{name: "i1 h264 ultra", profileID: internalPresetI1H264, quality: EditQualityUltra, want: "-q:v 10"},
		{name: "invalid quality falls back to high", profileID: UserPresetN1, quality: "bad", want: "-qp 14"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := BuildRecordingEncodeArgs(tt.profileID, tt.quality)
			if err != nil {
				t.Fatalf("BuildRecordingEncodeArgs: %v", err)
			}
			if !strings.Contains(got, tt.want) {
				t.Fatalf("recording args should contain %q, got %q", tt.want, got)
			}
		})
	}
}

func TestBuildRecordingEncodeArgs_HighMatchesExistingHLAEParams(t *testing.T) {
	for _, profileID := range []string{
		UserPresetC1,
		UserPresetN1,
		UserPresetA1,
		UserPresetI1,
		internalPresetN1H264,
		internalPresetA1H264,
		internalPresetI1H264,
	} {
		t.Run(profileID, func(t *testing.T) {
			profile, ok := ProfileByID(profileID)
			if !ok {
				t.Fatalf("missing profile %q", profileID)
			}
			got, err := BuildRecordingEncodeArgs(profileID, EditQualityHigh)
			if err != nil {
				t.Fatalf("BuildRecordingEncodeArgs: %v", err)
			}
			if got != profile.HLAEParams {
				t.Fatalf("high recording args mismatch:\n got: %q\nwant: %q", got, profile.HLAEParams)
			}
		})
	}
}

func TestDetectCapabilities_UsesProbeResults(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "ffmpeg.exe")
	if err := os.WriteFile(exe, []byte("stub"), 0755); err != nil {
		t.Fatalf("write exe: %v", err)
	}
	cmdFactory := func(ctx context.Context, command string, args ...string) *exec.Cmd {
		all := append([]string{"-test.run=TestHelperProcessDetect", "--", command}, args...)
		cmd := exec.CommandContext(ctx, os.Args[0], all...)
		cmd.Env = append(os.Environ(),
			"GO_WANT_HELPER_PROCESS_FFMPEGPROFILE=1",
			"FFMPEG_PROFILE_AVAILABLE=hevc_nvenc,h264_nvenc,libx264",
		)
		return cmd
	}
	caps, err := DetectCapabilities(context.Background(), exe, cmdFactory)
	if err != nil {
		t.Fatalf("DetectCapabilities: %v", err)
	}
	if !caps.HasEncoder("hevc_nvenc") {
		t.Fatalf("expected hevc_nvenc available: %+v", caps.Encoders)
	}
	if caps.HasEncoder("hevc_amf") {
		t.Fatalf("expected hevc_amf unavailable: %+v", caps.Encoders)
	}
	if _, ok := caps.Errors["hevc_amf"]; !ok {
		t.Fatalf("expected error for hevc_amf")
	}
}

func TestHelperProcessDetect(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS_FFMPEGPROFILE") != "1" {
		return
	}
	if len(os.Args) < 2 {
		os.Exit(2)
	}
	args := os.Args
	sep := -1
	for i, arg := range args {
		if arg == "--" {
			sep = i
			break
		}
	}
	if sep < 0 || sep+1 >= len(args) {
		_, _ = fmt.Fprintln(os.Stderr, "missing separator")
		os.Exit(2)
	}
	ffArgs := args[sep+2:]
	encoder := ""
	for i := 0; i < len(ffArgs)-1; i++ {
		if ffArgs[i] == "-c:v" {
			encoder = strings.ToLower(strings.TrimSpace(ffArgs[i+1]))
			break
		}
	}
	if encoder == "" {
		_, _ = fmt.Fprintln(os.Stderr, "missing encoder")
		os.Exit(2)
	}
	allowed := make(map[string]struct{})
	for _, token := range strings.Split(os.Getenv("FFMPEG_PROFILE_AVAILABLE"), ",") {
		normalized := strings.ToLower(strings.TrimSpace(token))
		if normalized == "" {
			continue
		}
		allowed[normalized] = struct{}{}
	}
	if _, ok := allowed[encoder]; ok {
		os.Exit(0)
	}
	_, _ = fmt.Fprintf(os.Stderr, "encoder not available: %s\n", encoder)
	os.Exit(2)
}
