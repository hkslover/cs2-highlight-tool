package edit

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"cs2-highlight-tool-v2/internal/ffmpegprofile"
)

func TestRunnerCancellationStopsBeforeRetryOrCommand(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	calls := 0
	runner := Runner{CommandContext: func(context.Context, string, ...string) *exec.Cmd {
		calls++
		return exec.Command("definitely-not-started")
	}}
	_, err := runner.ComposeSimple(ctx, "ffmpeg", []ResolvedClip{{VideoPath: "clip.mp4", Duration: 1}}, "list.txt", "output.mp4", EncodeSettings{FPS: 60})
	if err == nil || !strings.Contains(err.Error(), "取消") {
		t.Fatalf("error=%v want cancellation", err)
	}
	if calls != 0 {
		t.Fatalf("command factory calls=%d want 0", calls)
	}
}

func TestProgressHelpersPreserveOutputPathAndParseTime(t *testing.T) {
	args := WithProgressArgs([]string{"-i", "clip.mp4", "output.mp4"})
	if args[len(args)-1] != "output.mp4" || !strings.Contains(strings.Join(args, " "), "-progress pipe:1 -nostats") {
		t.Fatalf("progress args=%v", args)
	}
	if got, ok := ParseProgressSeconds("out_time_us", "1500000"); !ok || got != 1.5 {
		t.Fatalf("microsecond progress=%v ok=%v", got, ok)
	}
	if got, ok := ParseProgressSeconds("out_time", "00:00:02.500000"); !ok || got != 2.5 {
		t.Fatalf("clock progress=%v ok=%v", got, ok)
	}
}

func TestRunnerRetriesAfterEncodeFailure(t *testing.T) {
	tempDir := t.TempDir()
	listPath := filepath.Join(tempDir, "concat.txt")
	outputPath := filepath.Join(tempDir, "output.mp4")
	callCount := 0
	attemptArgs := make([][]string, 0, 2)
	progress := make([]ProgressEvent, 0, 8)
	runner := Runner{
		CommandContext: func(ctx context.Context, _ string, args ...string) *exec.Cmd {
			callCount++
			attemptArgs = append(attemptArgs, append([]string(nil), args...))
			mode := "success"
			if callCount == 1 {
				mode = "fail"
			}
			return newEditRunnerHelperCommand(ctx, mode, args)
		},
		Progress: func(event ProgressEvent) {
			progress = append(progress, event)
		},
	}
	encode := EncodeSettings{
		FPS:         60,
		Quality:     ffmpegprofile.EditQualityHigh,
		VideoPreset: ffmpegprofile.UserPresetAuto,
		Caps:        ffmpegprofile.CapabilitiesFromEncoders([]string{"h264_nvenc", "libx264"}),
	}

	if _, err := runner.ComposeSimple(context.Background(), "ffmpeg", []ResolvedClip{{VideoPath: filepath.Join(tempDir, "clip.mp4"), Duration: 1}}, listPath, outputPath, encode); err != nil {
		t.Fatalf("ComposeSimple: %v", err)
	}
	if callCount != 2 {
		t.Fatalf("encoder attempts=%d, want first failure then second success", callCount)
	}
	if !strings.Contains(strings.Join(attemptArgs[0], " "), "h264_nvenc") || !strings.Contains(strings.Join(attemptArgs[1], " "), "libx264") {
		t.Fatalf("retry profiles=%v, want h264_nvenc then libx264", attemptArgs)
	}
	var ratios []float64
	for _, event := range progress {
		if event.Kind == ProgressStageProgress {
			ratios = append(ratios, event.Ratio)
		}
	}
	if len(ratios) < 3 || ratios[0] != 0.8 || ratios[1] != 0.1 || ratios[len(ratios)-1] != 1 {
		t.Fatalf("retry progress ratios=%v, want first-attempt 0.8 then fallback 0.1..1", ratios)
	}
}

func runComposeWithPreset(t *testing.T, presetID string, fit string) string {
	t.Helper()
	tempDir := t.TempDir()
	outputPath := filepath.Join(tempDir, "output.mp4")
	spec, resolvedFit := mustPreset(t, presetID, fit)
	var attemptArgs [][]string
	runner := Runner{
		CommandContext: func(ctx context.Context, _ string, args ...string) *exec.Cmd {
			attemptArgs = append(attemptArgs, append([]string(nil), args...))
			return newEditRunnerHelperCommand(ctx, "success", args)
		},
	}
	encode := EncodeSettings{
		FPS:          24,
		Quality:      ffmpegprofile.EditQualityHigh,
		VideoPreset:  ffmpegprofile.UserPresetAuto,
		Caps:         ffmpegprofile.CapabilitiesFromEncoders([]string{"hevc_nvenc", "h264_nvenc", "libx264"}),
		ExportPreset: spec,
		VerticalFit:  resolvedFit,
	}
	clips := []ResolvedClip{
		{VideoPath: filepath.Join(tempDir, "a.mp4"), Duration: 3, Width: 1920, Height: 1080},
		{VideoPath: filepath.Join(tempDir, "b.mp4"), Duration: 2, Width: 1920, Height: 1080},
	}
	if _, err := runner.ComposeWithTransitions(context.Background(), "ffmpeg", clips, nil, outputPath, encode); err != nil {
		t.Fatalf("ComposeWithTransitions(%s): %v", presetID, err)
	}
	if len(attemptArgs) != 1 {
		t.Fatalf("preset %s attempts=%d want 1 (first H264 profile succeeds): %v", presetID, len(attemptArgs), attemptArgs)
	}
	return strings.Join(attemptArgs[0], " ")
}

func TestRunnerComposeWithTransitionsPresetArgs(t *testing.T) {
	cases := []struct {
		name     string
		presetID string
		fit      string
		want     []string
	}{
		{
			name:     "douyin vertical blur",
			presetID: ExportPresetDouyinVertical1080p60,
			fit:      VerticalFitBlurBG,
			want: []string{
				"h264_nvenc", "-rc vbr", "-b:v 12000k", "-maxrate 16000k", "-bufsize 32000k", "-g 120",
				"-profile:v high", "-colorspace bt709 -color_primaries bt709 -color_trc bt709 -color_range tv",
				"-b:a 192k", "fps=60", "overlay=0:608:format=auto",
			},
		},
		{
			name:     "bilibili 4k60",
			presetID: ExportPresetBilibili4K60,
			fit:      VerticalFitCenterCrop,
			want: []string{
				"h264_nvenc", "-b:v 24000k", "-maxrate 40000k", "-bufsize 80000k", "-g 120",
				"-b:a 320k", "fps=60", "scale=3840:2160:flags=lanczos,pad=3840:2160:0:0:black",
			},
		},
		{
			name:     "youtube shorts",
			presetID: ExportPresetYouTubeShorts1080p60,
			fit:      VerticalFitBlackBar,
			want: []string{
				"h264_nvenc", "-b:v 12000k", "-maxrate 16000k", "-bufsize 32000k", "-g 60",
				"-b:a 192k", "pad=1080:1920:0:608:black",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			joined := runComposeWithPreset(t, tc.presetID, tc.fit)
			for _, want := range tc.want {
				if !strings.Contains(joined, want) {
					t.Fatalf("args missing %q:\n%s", want, joined)
				}
			}
			// Preset FPS (60) replaces the settings FPS (24) in the graph.
			if strings.Contains(joined, "fps=24") {
				t.Fatalf("args must use preset fps, not settings fps:\n%s", joined)
			}
			// H264 preference: no HEVC encoder may be attempted first.
			if strings.Contains(joined, "hevc_nvenc") || strings.Contains(joined, "constqp") {
				t.Fatalf("args must use capped H264 VBR, not HEVC constqp:\n%s", joined)
			}
		})
	}
}

func TestRunnerComposeWithTransitionsPresetFallbackKeepsCappedArgs(t *testing.T) {
	tempDir := t.TempDir()
	outputPath := filepath.Join(tempDir, "output.mp4")
	spec, fit := mustPreset(t, ExportPresetDouyinVertical1080p60, VerticalFitBlurBG)
	callCount := 0
	var attemptArgs [][]string
	runner := Runner{
		CommandContext: func(ctx context.Context, _ string, args ...string) *exec.Cmd {
			callCount++
			attemptArgs = append(attemptArgs, append([]string(nil), args...))
			mode := "success"
			if callCount == 1 {
				mode = "fail"
			}
			return newEditRunnerHelperCommand(ctx, mode, args)
		},
	}
	encode := EncodeSettings{
		FPS:          60,
		Quality:      ffmpegprofile.EditQualityHigh,
		VideoPreset:  ffmpegprofile.UserPresetAuto,
		Caps:         ffmpegprofile.CapabilitiesFromEncoders([]string{"h264_nvenc", "libx264"}),
		ExportPreset: spec,
		VerticalFit:  fit,
	}
	clips := []ResolvedClip{
		{VideoPath: filepath.Join(tempDir, "a.mp4"), Duration: 3, Width: 1920, Height: 1080},
	}
	if _, err := runner.ComposeWithTransitions(context.Background(), "ffmpeg", clips, nil, outputPath, encode); err != nil {
		t.Fatalf("ComposeWithTransitions fallback: %v", err)
	}
	if callCount != 2 || len(attemptArgs) != 2 {
		t.Fatalf("attempts=%d want h264_nvenc failure then libx264 success: %v", callCount, attemptArgs)
	}
	first := strings.Join(attemptArgs[0], " ")
	if !strings.Contains(first, "h264_nvenc") || !strings.Contains(first, "-rc vbr") || !strings.Contains(first, "-b:v 12000k") {
		t.Fatalf("first attempt must be capped h264_nvenc VBR:\n%s", first)
	}
	second := strings.Join(attemptArgs[1], " ")
	for _, want := range []string{
		"-c:v libx264", "-crf 17", "-maxrate 16000k", "-bufsize 32000k", "-g 120",
		"-profile:v high", "-colorspace bt709",
		"-color_primaries bt709", "-color_trc bt709", "-color_range tv",
		"setparams=color_primaries=bt709:color_trc=bt709:colorspace=bt709:range=tv",
		"-b:a 192k", "overlay=0:608:format=auto",
	} {
		if !strings.Contains(second, want) {
			t.Fatalf("fallback args missing %q:\n%s", want, second)
		}
	}
	if strings.Contains(second, "h264_nvenc") || strings.Contains(second, "-b:v") {
		t.Fatalf("fallback must be capped libx264 CRF without -b:v:\n%s", second)
	}
}

func TestRunnerComposeSimpleRejectsPlatformPreset(t *testing.T) {
	tempDir := t.TempDir()
	listPath := filepath.Join(tempDir, "concat.txt")
	spec, fit := mustPreset(t, ExportPresetDouyinVertical1080p60, VerticalFitBlurBG)
	calls := 0
	runner := Runner{CommandContext: func(context.Context, string, ...string) *exec.Cmd {
		calls++
		return exec.Command("definitely-not-started")
	}}
	encode := EncodeSettings{FPS: 60, ExportPreset: spec, VerticalFit: fit}
	_, err := runner.ComposeSimple(context.Background(), "ffmpeg", []ResolvedClip{{VideoPath: filepath.Join(tempDir, "clip.mp4"), Duration: 1, Width: 1920, Height: 1080}}, listPath, filepath.Join(tempDir, "output.mp4"), encode)
	if err == nil || !strings.Contains(err.Error(), "ComposeWithTransitions") {
		t.Fatalf("error=%v want filter-graph path guidance", err)
	}
	if calls != 0 {
		t.Fatalf("command factory calls=%d want 0", calls)
	}
	if _, statErr := os.Stat(listPath); !os.IsNotExist(statErr) {
		t.Fatalf("list file must not be written, stat err=%v", statErr)
	}
}

func newEditRunnerHelperCommand(ctx context.Context, mode string, args []string) *exec.Cmd {
	all := append([]string{"-test.run=TestHelperProcessEditRunner", "--"}, args...)
	cmd := exec.CommandContext(ctx, os.Args[0], all...)
	cmd.Env = append(os.Environ(), "GO_WANT_HELPER_PROCESS_EDIT_RUNNER=1", "EDIT_RUNNER_MODE="+mode)
	return cmd
}

func TestHelperProcessEditRunner(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS_EDIT_RUNNER") != "1" {
		return
	}
	mode := os.Getenv("EDIT_RUNNER_MODE")
	if mode == "fail" {
		_, _ = fmt.Fprintln(os.Stdout, "out_time_us=800000")
		_, _ = fmt.Fprintln(os.Stdout, "progress=continue")
		_, _ = fmt.Fprintln(os.Stderr, "simulated first encoder failure")
		os.Exit(2)
	}
	_, _ = fmt.Fprintln(os.Stdout, "out_time_us=100000")
	_, _ = fmt.Fprintln(os.Stdout, "progress=continue")
	if len(os.Args) > 1 {
		output := os.Args[len(os.Args)-1]
		if output != "-" {
			_ = os.WriteFile(output, []byte("ok"), 0o644)
		}
	}
	_, _ = fmt.Fprintln(os.Stdout, "out_time_us=1000000")
	_, _ = fmt.Fprintln(os.Stdout, "progress=end")
	os.Exit(0)
}
