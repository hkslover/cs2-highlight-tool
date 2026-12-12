package edit

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// BuildTransitionFilterGraph creates the existing hard-cut/fade graph from
// normalized media facts. It does not probe files or change transition
// behavior; the implementation is deliberately a pure planner.
func BuildTransitionFilterGraph(clips []ResolvedClip, transitionByIndex map[int]Transition, fps int) (TransitionGraphPlan, error) {
	return BuildTransitionFilterGraphWithPreset(clips, transitionByIndex, fps, ExportPresetSpec{}, "")
}

// BuildTransitionFilterGraphWithPreset is BuildTransitionFilterGraph plus an
// optional platform canvas. The default preset keeps the historical graph
// byte-for-byte. A platform preset first normalizes every clip to the square-
// pixel base canvas derived from clips[0] and joins them into [v_base] (so
// xfade runs at source resolution), then wraps [v_base] onto the target
// canvas as [v].
func BuildTransitionFilterGraphWithPreset(clips []ResolvedClip, transitionByIndex map[int]Transition, fps int, preset ExportPresetSpec, verticalFit string) (TransitionGraphPlan, error) {
	if len(clips) == 0 {
		return TransitionGraphPlan{}, fmt.Errorf("at least 1 clip is required")
	}
	if fps <= 0 {
		return TransitionGraphPlan{}, fmt.Errorf("edit fps must be > 0")
	}
	for gapIndex := range transitionByIndex {
		if gapIndex < 0 || gapIndex >= len(clips)-1 {
			return TransitionGraphPlan{}, fmt.Errorf("transition gap index out of range: %d", gapIndex)
		}
	}

	frameDuration := 1.0 / float64(fps)
	durations := make([]float64, len(clips))
	for i, clip := range clips {
		if clip.Width <= 0 || clip.Height <= 0 {
			return TransitionGraphPlan{}, fmt.Errorf("clip %d has invalid resolution: %dx%d", i, clip.Width, clip.Height)
		}
		start := 0.0
		end := clip.Duration
		if clip.HasTrim {
			start = clip.TrimStart
			end = clip.TrimEnd
			if math.IsNaN(start) || math.IsInf(start, 0) || math.IsNaN(end) || math.IsInf(end, 0) || start < 0 || end <= start || end > clip.Duration {
				return TransitionGraphPlan{}, fmt.Errorf("clip %d trim range is invalid: %.6f..%.6f (duration %.6f)", i, start, end, clip.Duration)
			}
		}
		durations[i] = AlignToFrameGrid(end-start, fps)
		if durations[i] < 2*frameDuration {
			return TransitionGraphPlan{}, fmt.Errorf("clip %d is too short after frame alignment: %.6f seconds", i, durations[i])
		}
	}

	isPreset := !preset.IsDefault()
	var width, height int
	targetSampleAspectRatio := ""
	baseW, baseH := 0, 0
	if isPreset {
		if preset.Width <= 0 || preset.Height <= 0 || preset.Width%2 != 0 || preset.Height%2 != 0 {
			return TransitionGraphPlan{}, fmt.Errorf("export preset dimensions must be positive even numbers: %dx%d", preset.Width, preset.Height)
		}
		baseW, baseH = squarePixelDimensions(clips[0])
		width, height = baseW, baseH
	} else {
		width = clips[0].Width
		height = clips[0].Height
		targetSampleAspectRatio = ClipSampleAspectRatio(clips[0])
	}
	filters := make([]string, 0, len(clips)*2+len(clips)-1)
	for i, duration := range durations {
		start := 0.0
		if clips[i].HasTrim {
			start = clips[i].TrimStart
		}
		videoTrim := fmt.Sprintf("trim=duration=%.6f", duration)
		if clips[i].HasTrim {
			videoTrim = fmt.Sprintf("trim=start=%.6f:duration=%.6f", start, duration)
		}
		if isPreset {
			sarPrefix := ""
			if ClipSampleAspectRatio(clips[i]) != "1/1" {
				// Expand with the Go-computed square-pixel size, not FFmpeg's
				// runtime sar: a DAR-only stream has no in-stream SAR (sar
				// evaluates to 1 inside FFmpeg), so trunc(iw*sar/2)*2 would
				// leave the frame at raw size for later letterboxing.
				clipW, clipH := squarePixelDimensions(clips[i])
				if clipW != clips[i].Width || clipH != clips[i].Height {
					sarPrefix = fmt.Sprintf("scale=%d:%d:flags=lanczos,setsar=1/1,", clipW, clipH)
				}
			}
			filters = append(filters, fmt.Sprintf(
				"[%d:v]%sscale=%d:%d:force_original_aspect_ratio=decrease:flags=lanczos,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=1/1,fps=%d,settb=AVTB,setpts=PTS-STARTPTS,format=yuv420p,%s,setpts=PTS-STARTPTS[v%d]",
				i,
				sarPrefix,
				width,
				height,
				width,
				height,
				fps,
				videoTrim,
				i,
			))
		} else {
			filters = append(filters, fmt.Sprintf(
				"[%d:v]scale=%d:%d:force_original_aspect_ratio=decrease,pad=%d:%d:(ow-iw)/2:(oh-ih)/2,setsar=%s,fps=%d,settb=AVTB,setpts=PTS-STARTPTS,format=yuv420p,%s,setpts=PTS-STARTPTS[v%d]",
				i,
				width,
				height,
				width,
				height,
				targetSampleAspectRatio,
				fps,
				videoTrim,
				i,
			))
		}
		if !clips[i].AudioKnown || clips[i].HasAudio {
			audioTrim := fmt.Sprintf("atrim=0:%.6f", duration)
			if clips[i].HasTrim {
				audioTrim = fmt.Sprintf("atrim=start=%.6f:duration=%.6f", start, duration)
			}
			filters = append(filters, fmt.Sprintf(
				"[%d:a]aresample=async=1:first_pts=0,aformat=sample_rates=48000:channel_layouts=stereo,apad,%s,asetpts=PTS-STARTPTS[a%d]",
				i,
				audioTrim,
				i,
			))
		} else {
			filters = append(filters, fmt.Sprintf(
				"anullsrc=channel_layout=stereo:sample_rate=48000,atrim=duration=%.6f,asetpts=PTS-STARTPTS[a%d]",
				duration,
				i,
			))
		}
	}

	currentVideo := "[v0]"
	currentAudio := "[a0]"
	currentDuration := durations[0]
	for gapIndex := 0; gapIndex < len(clips)-1; gapIndex++ {
		nextVideo := fmt.Sprintf("[v%d]", gapIndex+1)
		nextAudio := fmt.Sprintf("[a%d]", gapIndex+1)
		lastGap := gapIndex == len(clips)-2
		outputVideo := fmt.Sprintf("[vx%d]", gapIndex)
		outputAudio := fmt.Sprintf("[ax%d]", gapIndex)
		if lastGap {
			if isPreset {
				outputVideo = "[v_base]"
			} else {
				outputVideo = "[v]"
			}
			outputAudio = "[a]"
		}

		if transition, ok := transitionByIndex[gapIndex]; ok {
			if strings.ToLower(strings.TrimSpace(transition.Type)) != "fade" {
				return TransitionGraphPlan{}, fmt.Errorf("unsupported transition type at gap %d: %s", gapIndex, transition.Type)
			}
			duration := AlignToFrameGrid(transition.Duration, fps)
			if duration < frameDuration {
				return TransitionGraphPlan{}, fmt.Errorf("transition duration at gap %d is too short after frame alignment: %.6f seconds", gapIndex, duration)
			}
			if duration >= currentDuration || duration >= durations[gapIndex+1] {
				return TransitionGraphPlan{}, fmt.Errorf(
					"transition duration %.6f exceeds clip durations at gap %d (left=%.6f right=%.6f)",
					duration,
					gapIndex,
					currentDuration,
					durations[gapIndex+1],
				)
			}
			offset := currentDuration - duration
			filters = append(filters,
				fmt.Sprintf("%s%sxfade=transition=fade:duration=%.6f:offset=%.6f%s", currentVideo, nextVideo, duration, offset, outputVideo),
				fmt.Sprintf("%s%sacrossfade=d=%.6f:c1=tri:c2=tri%s", currentAudio, nextAudio, duration, outputAudio),
			)
			currentDuration += durations[gapIndex+1] - duration
		} else {
			filters = append(filters, fmt.Sprintf(
				"%s%s%s%sconcat=n=2:v=1:a=1%s%s",
				currentVideo,
				currentAudio,
				nextVideo,
				nextAudio,
				outputVideo,
				outputAudio,
			))
			currentDuration += durations[gapIndex+1]
		}
		currentVideo = outputVideo
		currentAudio = outputAudio
	}
	if len(clips) == 1 {
		if isPreset {
			filters = append(filters, "[v0]null[v_base]", "[a0]anull[a]")
		} else {
			filters = append(filters, "[v0]null[v]", "[a0]anull[a]")
		}
	}
	if isPreset {
		wrap, err := buildCanvasWrapFilters(baseW, baseH, preset, verticalFit)
		if err != nil {
			return TransitionGraphPlan{}, err
		}
		filters = append(filters, wrap...)
	}

	return TransitionGraphPlan{
		Filter:        strings.Join(filters, ";"),
		TotalDuration: currentDuration,
	}, nil
}

// bt709Setparams stamps BT.709 frame metadata on the [v] output. It is
// required in addition to the encoder -colorspace/-color_* arguments: since
// FFmpeg 7 the unspecified colour properties of filter frames otherwise
// overwrite color_primaries/color_trc as unknown on output.
const bt709Setparams = "setparams=color_primaries=bt709:color_trc=bt709:colorspace=bt709:range=tv"

func bt709SetparamsSuffix(preset ExportPresetSpec) string {
	if !preset.ColorBT709 {
		return ""
	}
	return "," + bt709Setparams
}

// buildCanvasWrapFilters renders the stage-B [v_base] -> [v] wrap for a
// platform preset. All geometry is computed in Go at even pixel boundaries;
// FFmpeg expressions only place the precomputed boxes.
func buildCanvasWrapFilters(baseW, baseH int, preset ExportPresetSpec, verticalFit string) ([]string, error) {
	if baseW <= 0 || baseH <= 0 {
		return nil, fmt.Errorf("base canvas has invalid resolution: %dx%d", baseW, baseH)
	}
	targetW, targetH := preset.Width, preset.Height
	tail := bt709SetparamsSuffix(preset)

	if targetW >= targetH {
		if baseW == targetW && baseH == targetH {
			if preset.ColorBT709 {
				return []string{"[v_base]" + bt709Setparams + "[v]"}, nil
			}
			return []string{"[v_base]null[v]"}, nil
		}
		// Explicit Go-computed foreground instead of
		// force_original_aspect_ratio=decrease: FFmpeg can land one pixel
		// short (e.g. 1919 wide for a 1706x960 base) and pad a 1px edge.
		fgW, fgH, offsetX, offsetY := computeContainBox(baseW, baseH, targetW, targetH, 0)
		return []string{fmt.Sprintf(
			"[v_base]scale=%d:%d:flags=lanczos,pad=%d:%d:%d:%d:black,setsar=1/1,format=yuv420p%s[v]",
			fgW, fgH, targetW, targetH, offsetX, offsetY, tail,
		)}, nil
	}

	fit, err := normalizeVerticalFit(verticalFit)
	if err != nil {
		return nil, err
	}
	fgW, fgH, offsetX, offsetY := computeContainBox(baseW, baseH, targetW, targetH, preset.SafeZoneShiftY)
	switch fit {
	case VerticalFitBlurBG:
		blurW := roundEven(float64(targetW) / 4)
		blurH := roundEven(float64(targetH) / 4)
		return []string{
			"[v_base]split=2[v_bg_in][v_fg_in]",
			fmt.Sprintf("[v_bg_in]scale=%d:%d:force_original_aspect_ratio=increase,crop=%d:%d,boxblur=10:2,scale=%d:%d:flags=bilinear,setsar=1/1[v_bg]", blurW, blurH, blurW, blurH, targetW, targetH),
			fmt.Sprintf("[v_fg_in]scale=%d:%d:flags=lanczos,setsar=1/1[v_fg]", fgW, fgH),
			fmt.Sprintf("[v_bg][v_fg]overlay=%d:%d:format=auto,setsar=1/1,format=yuv420p%s[v]", offsetX, offsetY, tail),
		}, nil
	case VerticalFitBlackBar:
		return []string{fmt.Sprintf(
			"[v_base]scale=%d:%d:flags=lanczos,pad=%d:%d:%d:%d:black,setsar=1/1,format=yuv420p%s[v]",
			fgW, fgH, targetW, targetH, offsetX, offsetY, tail,
		)}, nil
	case VerticalFitCenterCrop:
		cropW, cropH := computeCenterCropBox(baseW, baseH, targetW, targetH)
		return []string{fmt.Sprintf(
			"[v_base]crop=%d:%d,scale=%d:%d:flags=lanczos,setsar=1/1,format=yuv420p%s[v]",
			cropW, cropH, targetW, targetH, tail,
		)}, nil
	default:
		return nil, fmt.Errorf("不支持的竖屏构图: %s", strings.TrimSpace(verticalFit))
	}
}

// roundEven rounds to the nearest even integer, with a floor of 2 so no
// derived dimension degenerates to zero.
func roundEven(value float64) int {
	rounded := int(math.Round(value/2)) * 2
	if rounded < 2 {
		return 2
	}
	return rounded
}

// squarePixelDimensions converts a clip to its square-pixel display size by
// applying its sample aspect ratio to the width (e.g. 1440x1080 at 4:3, or a
// 16:9 DAR, becomes 1920x1080).
func squarePixelDimensions(clip ResolvedClip) (int, int) {
	displayW := float64(clip.Width)
	if ratio, ok := parseAspectRatio(ClipSampleAspectRatio(clip)); ok {
		displayW = float64(clip.Width) * float64(ratio.num) / float64(ratio.den)
	}
	return roundEven(displayW), roundEven(float64(clip.Height))
}

// computeContainBox fits the source inside the target canvas at even sizes
// and returns the centered foreground box. A positive safe-zone shift lifts
// the foreground when there is at least 200px of vertical slack.
func computeContainBox(srcW, srcH, dstW, dstH, safeZoneShiftY int) (fgW, fgH, offsetX, offsetY int) {
	scale := math.Min(float64(dstW)/float64(srcW), float64(dstH)/float64(srcH))
	fgW = roundEven(float64(srcW) * scale)
	fgH = roundEven(float64(srcH) * scale)
	if fgW > dstW {
		fgW = dstW
	}
	if fgH > dstH {
		fgH = dstH
	}
	offsetX = (dstW - fgW) / 2
	offsetY = (dstH - fgH) / 2
	if safeZoneShiftY > 0 && dstH-fgH >= 200 {
		offsetY -= safeZoneShiftY
		if offsetY < 0 {
			offsetY = 0
		}
	}
	// yuv420p chroma alignment: keep overlay/pad offsets even. Even target
	// and foreground sizes can still halve to an odd offset (1280x960 into
	// 1080x1920 gives offsetY 555, shifted 507) which FFmpeg would round.
	offsetX &^= 1
	offsetY &^= 1
	return fgW, fgH, offsetX, offsetY
}

// computeCenterCropBox returns the largest centered source box with the
// target aspect ratio, at even sizes (e.g. 1920x1080 to 9:16 crops 608x1080).
func computeCenterCropBox(srcW, srcH, dstW, dstH int) (cropW, cropH int) {
	scale := math.Max(float64(dstW)/float64(srcW), float64(dstH)/float64(srcH))
	cropW = roundEven(float64(dstW) / scale)
	cropH = roundEven(float64(dstH) / scale)
	if cropW > srcW {
		cropW = srcW
	}
	if cropH > srcH {
		cropH = srcH
	}
	return cropW, cropH
}

// ClipSampleAspectRatio preserves the source sample aspect ratio. If only a
// display ratio is available, it derives the corresponding SAR from the
// probed dimensions; malformed metadata falls back to square pixels.
func ClipSampleAspectRatio(clip ResolvedClip) string {
	if ratio, ok := parseAspectRatio(clip.SampleAspectRatio); ok {
		return ratio.String()
	}

	displayRatio, ok := parseAspectRatio(clip.DisplayAspectRatio)
	if !ok || clip.Width <= 0 || clip.Height <= 0 {
		return "1/1"
	}

	return reduceAspectRatio(
		displayRatio.num*int64(clip.Height),
		displayRatio.den*int64(clip.Width),
	)
}

type aspectRatio struct {
	num int64
	den int64
}

func (ratio aspectRatio) String() string {
	return fmt.Sprintf("%d/%d", ratio.num, ratio.den)
}

func parseAspectRatio(raw string) (aspectRatio, bool) {
	ratio := strings.TrimSpace(raw)
	if ratio == "" || strings.EqualFold(ratio, "N/A") {
		return aspectRatio{}, false
	}

	separator := ":"
	if !strings.Contains(ratio, separator) {
		separator = "/"
	}
	parts := strings.Split(ratio, separator)
	if len(parts) != 2 {
		return aspectRatio{}, false
	}
	numerator, err := strconv.ParseInt(strings.TrimSpace(parts[0]), 10, 64)
	if err != nil || numerator <= 0 {
		return aspectRatio{}, false
	}
	denominator, err := strconv.ParseInt(strings.TrimSpace(parts[1]), 10, 64)
	if err != nil || denominator <= 0 {
		return aspectRatio{}, false
	}

	return reduceAspectRatioParts(numerator, denominator), true
}

func reduceAspectRatio(numerator, denominator int64) string {
	if numerator <= 0 || denominator <= 0 {
		return "1/1"
	}
	reduced := reduceAspectRatioParts(numerator, denominator)
	return reduced.String()
}

func reduceAspectRatioParts(numerator, denominator int64) aspectRatio {
	common := aspectRatioGCD(numerator, denominator)
	return aspectRatio{num: numerator / common, den: denominator / common}
}

func aspectRatioGCD(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	if a < 0 {
		return -a
	}
	return a
}
