package app

import (
	"strings"

	"cs2-highlight-tool-v2/internal/clipsjson"
	"cs2-highlight-tool-v2/internal/config"
	"cs2-highlight-tool-v2/internal/demo"
	"cs2-highlight-tool-v2/internal/ffmpegprofile"
	"cs2-highlight-tool-v2/internal/plugingen"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type ClipSettings struct {
	KillerPreSeconds      float64 `json:"killer_pre_seconds"`
	KillerPostSeconds     float64 `json:"killer_post_seconds"`
	VictimPreSeconds      float64 `json:"victim_pre_seconds"`
	VictimPostSeconds     float64 `json:"victim_post_seconds"`
	AutoAddVictimView     bool    `json:"auto_add_victim_view"`
	EnableVoice           bool    `json:"enable_voice"`
	RecordFPS             int     `json:"record_fps"`
	RecordQuality         string  `json:"record_quality"`
	MotionBlurEnabled     bool    `json:"motion_blur_enabled"`
	EditFPS               int     `json:"edit_fps"`
	EditQuality           string  `json:"edit_quality"`
	VideoPreset           string  `json:"video_preset"`
	EffectiveVideoPreset  string  `json:"effective_video_preset,omitempty"`
	EffectiveVideoEncoder string  `json:"effective_video_encoder,omitempty"`
	EffectiveVideoStatus  string  `json:"effective_video_status,omitempty"`
	LaunchResolution      string  `json:"launch_resolution"`
	RecordOutputDir       string  `json:"record_output_dir"`
	EnableSpecShowXray    bool    `json:"enable_spec_show_xray_zero"`
	HideAllUI             bool    `json:"hide_all_ui"`
	HidePlayerAvatars     bool    `json:"hide_player_avatars"`
	HideChatMessages      bool    `json:"hide_chat_messages"`
	UseShoulderCamera     bool    `json:"use_shoulder_camera"`
	BrandEnabled          bool    `json:"brand_enabled"`
	PovHudEnabled         bool    `json:"pov_hud_enabled"`
	HLAEPovEnabled        bool    `json:"hlae_pov_enabled"`
	PovRadarEnabled       bool    `json:"pov_radar_enabled"`
	SkyBlackout           bool    `json:"sky_blackout"`
	DisableClouds         bool    `json:"disable_clouds"`
	LeftHandViewModel     bool    `json:"left_hand_viewmodel"`
	DisableProjectileGlow bool    `json:"disable_projectile_glow"`
	KillFeedLifetime      int     `json:"kill_feed_lifetime"`
	PovKillFeedOnly       bool    `json:"pov_kill_feed_only"`
	BlockKillFeed         bool    `json:"block_kill_feed"`
	NoFlashStrength       float64 `json:"noflash_strength"`

	// EffectiveMotionBlurCaptureFPS is the read-only sampler input FPS the
	// backend derives from RecordFPS. Zero means motion blur is disabled.
	EffectiveMotionBlurCaptureFPS int `json:"effective_motion_blur_capture_fps,omitempty"`
}

type ClipActionSettings struct {
	EnableVoiceIndices  bool `json:"enable_voice_indices"`
	VoiceIndicesValue   int  `json:"voice_indices_value"`
	EnableVoiceIndicesH bool `json:"enable_voice_indices_h"`
	VoiceIndicesHValue  int  `json:"voice_indices_h_value"`
}

// PrimaryView values mark which side of a kill event is the player the user
// selected on the clip page. It never changes which camera a pass uses — the
// killer pass always specs the killer and the victim pass always specs the
// victim — it only decides which side gets the primary (long) recording
// window and which gets the opponent (short) one.
const (
	PrimaryViewKiller = "killer"
	PrimaryViewVictim = "victim"
)

type SelectedClipItem struct {
	Kill           demo.ClipKill      `json:"kill"`
	IncludeKiller  *bool              `json:"include_killer,omitempty"`
	IncludeVictim  bool               `json:"include_victim"`
	KillerSpecMode int                `json:"killer_spec_mode"`
	VictimSpecMode int                `json:"victim_spec_mode"`
	PrimaryView    string             `json:"primary_view,omitempty"`
	ClipOverrides  *ClipItemOverrides `json:"clip_overrides,omitempty"`
}

// isVictimPrimaryView reports whether the selected player is the victim of
// this kill, i.e. the item came from the clip page's death mode.
func isVictimPrimaryView(primaryView string) bool {
	return plugingen.IsVictimPrimaryView(primaryView)
}

type ClipItemOverrides struct {
	KillerPreSeconds   *float64 `json:"killer_pre_seconds,omitempty"`
	KillerPostSeconds  *float64 `json:"killer_post_seconds,omitempty"`
	VictimPreSeconds   *float64 `json:"victim_pre_seconds,omitempty"`
	VictimPostSeconds  *float64 `json:"victim_post_seconds,omitempty"`
	EnableVoice        *bool    `json:"enable_voice,omitempty"`
	EnableSpecShowXray *bool    `json:"enable_spec_show_xray_zero,omitempty"`
}

func (a *App) GetClipSettings() (*ClipSettings, error) {
	release, fileErr := a.beginManagedFileUse()
	if fileErr != nil {
		return nil, fileErr
	}
	defer release()

	cfg, err := a.loadConfig()
	if err != nil {
		return nil, err
	}
	settings := clipSettingsFromConfig(cfg, a.fixedRecordOutputDir())
	decorateEffectiveVideoSettings(&settings, cfg)
	return &settings, nil
}

func (a *App) SaveClipSettings(input ClipSettings) (*ClipSettings, error) {
	release, fileErr := a.beginManagedFileUse()
	if fileErr != nil {
		return nil, fileErr
	}
	defer release()

	settings := normalizeClipSettings(input)
	settings.RecordOutputDir = a.fixedRecordOutputDir()
	updatedCfg, err := a.updateConfig(func(cfg *config.Config) error {
		cfg.KillerPreSeconds = settings.KillerPreSeconds
		cfg.KillerPostSeconds = settings.KillerPostSeconds
		cfg.VictimPreSeconds = settings.VictimPreSeconds
		cfg.VictimPostSeconds = settings.VictimPostSeconds
		cfg.AutoAddVictimView = settings.AutoAddVictimView
		cfg.RecordFPS = settings.RecordFPS
		cfg.RecordQuality = settings.RecordQuality
		cfg.MotionBlurEnabled = settings.MotionBlurEnabled
		cfg.EditFPS = settings.EditFPS
		cfg.EditQuality = settings.EditQuality
		cfg.VideoPreset = settings.VideoPreset
		cfg.LaunchResolution = settings.LaunchResolution
		cfg.RecordOutputDir = settings.RecordOutputDir
		cfg.EnableSpecShowXray = settings.EnableSpecShowXray
		cfg.HideAllUI = settings.HideAllUI
		cfg.HidePlayerAvatars = settings.HidePlayerAvatars
		cfg.HideChatMessages = settings.HideChatMessages
		cfg.UseShoulderCamera = settings.UseShoulderCamera
		cfg.BrandEnabled = settings.BrandEnabled
		cfg.PovHudEnabled = settings.PovHudEnabled
		cfg.HLAEPovEnabled = settings.HLAEPovEnabled
		cfg.PovRadarEnabled = settings.PovRadarEnabled
		cfg.SkyBlackout = settings.SkyBlackout
		cfg.DisableClouds = settings.DisableClouds
		cfg.LeftHandViewModel = settings.LeftHandViewModel
		cfg.DisableProjectileGlow = settings.DisableProjectileGlow
		cfg.KillFeedLifetime = settings.KillFeedLifetime
		cfg.PovKillFeedOnly = settings.PovKillFeedOnly
		cfg.BlockKillFeed = settings.BlockKillFeed
		cfg.NoFlashStrength = settings.NoFlashStrength
		actionSettings := config.ResolveClipActionSettings(cfg)
		actionSettings.EnableVoiceIndices = settings.EnableVoice
		actionSettings.EnableVoiceIndicesH = settings.EnableVoice
		if settings.EnableVoice {
			actionSettings.VoiceIndicesValue = -1
			actionSettings.VoiceIndicesHValue = -1
		} else {
			actionSettings.VoiceIndicesValue = 0
			actionSettings.VoiceIndicesHValue = 0
		}
		config.SetClipActionSettings(cfg, actionSettings)
		return nil
	})
	if err != nil {
		return nil, err
	}
	decorateEffectiveVideoSettings(&settings, updatedCfg)
	return &settings, nil
}

func (a *App) PickRecordOutputDir() (string, error) {
	selected, err := wailsruntime.OpenDirectoryDialog(a.ctx, wailsruntime.OpenDialogOptions{
		Title:                "选择录制输出目录",
		CanCreateDirectories: true,
	})
	if err != nil {
		return "", err
	}
	if selected == "" {
		return "", nil
	}
	return config.CleanPath(selected), nil
}

func (a *App) GetClipActionSettings() (*ClipActionSettings, error) {
	release, fileErr := a.beginManagedFileUse()
	if fileErr != nil {
		return nil, fileErr
	}
	defer release()

	cfg, err := a.loadConfig()
	if err != nil {
		return nil, err
	}
	resolved := config.ResolveClipActionSettings(cfg)
	settings := ClipActionSettings{
		EnableVoiceIndices:  resolved.EnableVoiceIndices,
		VoiceIndicesValue:   resolved.VoiceIndicesValue,
		EnableVoiceIndicesH: resolved.EnableVoiceIndicesH,
		VoiceIndicesHValue:  resolved.VoiceIndicesHValue,
	}
	return &settings, nil
}

func (a *App) SaveClipActionSettings(input ClipActionSettings) (*ClipActionSettings, error) {
	release, fileErr := a.beginManagedFileUse()
	if fileErr != nil {
		return nil, fileErr
	}
	defer release()

	settings := normalizeClipActionSettings(input)
	if _, err := a.updateConfig(func(cfg *config.Config) error {
		config.SetClipActionSettings(cfg, config.ClipActionSettings{
			EnableVoiceIndices:  settings.EnableVoiceIndices,
			VoiceIndicesValue:   settings.VoiceIndicesValue,
			EnableVoiceIndicesH: settings.EnableVoiceIndicesH,
			VoiceIndicesHValue:  settings.VoiceIndicesHValue,
		})
		return nil
	}); err != nil {
		return nil, err
	}
	return &settings, nil
}

func (a *App) fixedRecordOutputDir() string {
	return config.CleanPath(a.dataPath("outputs"))
}

func normalizeClipSettings(input ClipSettings) ClipSettings {
	if input.HLAEPovEnabled {
		input.PovHudEnabled = false
		input.PovRadarEnabled = false
	}
	settings := input
	settings.KillerPreSeconds = config.NormalizeClipWindowSeconds(settings.KillerPreSeconds, config.DefaultKillerPreSeconds)
	settings.KillerPostSeconds = config.NormalizeClipWindowSeconds(settings.KillerPostSeconds, config.DefaultKillerPostSeconds)
	settings.VictimPreSeconds = config.NormalizeClipWindowSeconds(settings.VictimPreSeconds, config.DefaultVictimPreSeconds)
	settings.VictimPostSeconds = config.NormalizeClipWindowSeconds(settings.VictimPostSeconds, config.DefaultVictimPostSeconds)
	if settings.RecordFPS <= 0 {
		settings.RecordFPS = config.DefaultRecordFPS
	}
	if settings.RecordFPS < 1 {
		settings.RecordFPS = 1
	}
	if settings.RecordFPS > 240 {
		settings.RecordFPS = 240
	}
	settings.RecordQuality = ffmpegprofile.NormalizeEditQuality(settings.RecordQuality)
	if settings.EditFPS <= 0 {
		settings.EditFPS = config.DefaultEditFPS
	}
	if settings.EditFPS < config.MinEditFPS {
		settings.EditFPS = config.MinEditFPS
	}
	if settings.EditFPS > config.MaxEditFPS {
		settings.EditFPS = config.MaxEditFPS
	}
	settings.EditQuality = strings.ToLower(strings.TrimSpace(settings.EditQuality))
	if settings.EditQuality != "standard" && settings.EditQuality != "high" && settings.EditQuality != "ultra" {
		settings.EditQuality = config.DefaultEditQuality
	}
	settings.VideoPreset = ffmpegprofile.NormalizeUserPreset(settings.VideoPreset)
	settings.EffectiveVideoPreset = ""
	settings.EffectiveVideoEncoder = ""
	settings.EffectiveVideoStatus = ""
	settings.LaunchResolution = strings.TrimSpace(settings.LaunchResolution)
	if !config.IsSupportedLaunchResolution(settings.LaunchResolution) {
		settings.LaunchResolution = config.DefaultLaunchResolution
	}
	settings.RecordOutputDir = config.CleanPath(settings.RecordOutputDir)
	if settings.KillFeedLifetime <= 0 {
		settings.KillFeedLifetime = config.DefaultKillFeedLifetime
	}
	if settings.KillFeedLifetime < config.MinKillFeedLifetime {
		settings.KillFeedLifetime = config.MinKillFeedLifetime
	}
	if settings.KillFeedLifetime > config.MaxKillFeedLifetime {
		settings.KillFeedLifetime = config.MaxKillFeedLifetime
	}
	settings.NoFlashStrength = config.NormalizeNoFlashStrength(settings.NoFlashStrength)
	settings.EffectiveMotionBlurCaptureFPS = 0
	return settings
}

func decorateEffectiveVideoSettings(settings *ClipSettings, cfg *config.Config) {
	if settings == nil {
		return
	}
	if cfg == nil {
		cfg = &config.Config{}
	}
	resolved := ffmpegprofile.ResolveVideoPreset(
		settings.VideoPreset,
		cfg.FFmpegDetectedPreset,
		cfg.FFmpegDetectedEncoders,
	)
	settings.EffectiveVideoPreset = resolved.EffectivePreset
	settings.EffectiveVideoEncoder = resolved.Encoder
	settings.EffectiveVideoStatus = resolved.Status
	settings.EffectiveMotionBlurCaptureFPS = 0
	if settings.MotionBlurEnabled {
		settings.EffectiveMotionBlurCaptureFPS = clipsjson.MotionBlurCaptureFPS(settings.RecordFPS)
	}
}

func normalizeClipActionSettings(input ClipActionSettings) ClipActionSettings {
	enabled := input.EnableVoiceIndices && input.EnableVoiceIndicesH
	input.EnableVoiceIndices = enabled
	input.EnableVoiceIndicesH = enabled
	return input
}

func boolPtr(value bool) *bool {
	v := value
	return &v
}
