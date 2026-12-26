package config

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"

	"cs2-highlight-tool-v2/internal/endpoints"
)

type Config struct {
	CS2Dir                 string              `json:"cs2_dir"`
	CS2Exe                 string              `json:"cs2_exe"`
	HLAEExe                string              `json:"hlae_exe"`
	HLAEChannel            string              `json:"hlae_channel,omitempty"`
	PluginDLL              string              `json:"plugin_dll"`
	FFmpegDir              string              `json:"ffmpeg_dir"`
	FiveEPlayerName        string              `json:"fivee_player_name"`
	DownloadSource         string              `json:"download_source"`
	CountryCode            string              `json:"country_code"`
	SourceCheckedAt        string              `json:"source_checked_at"`
	KillerPreSeconds       float64             `json:"killer_pre_seconds"`
	KillerPostSeconds      float64             `json:"killer_post_seconds"`
	VictimPreSeconds       float64             `json:"victim_pre_seconds"`
	VictimPostSeconds      float64             `json:"victim_post_seconds"`
	AutoAddVictimView      bool                `json:"auto_add_victim_view"`
	RecordFPS              int                 `json:"record_fps"`
	RecordQuality          string              `json:"record_quality"`
	MotionBlurEnabled      bool                `json:"motion_blur_enabled"`
	EditFPS                int                 `json:"edit_fps"`
	EditQuality            string              `json:"edit_quality"`
	VideoPreset            string              `json:"video_preset"`
	FFmpegDetectedPreset   string              `json:"ffmpeg_detected_preset,omitempty"`
	FFmpegDetectedEncoders []string            `json:"ffmpeg_detected_encoders,omitempty"`
	FFmpegDetectedAt       string              `json:"ffmpeg_detected_at,omitempty"`
	LaunchResolution       string              `json:"launch_resolution"`
	RecordOutputDir        string              `json:"record_output_dir"`
	EnableSpecShowXray     bool                `json:"enable_spec_show_xray_zero"`
	HideAllUI              bool                `json:"hide_all_ui"`
	HidePlayerAvatars      bool                `json:"hide_player_avatars"`
	HideChatMessages       bool                `json:"hide_chat_messages"`
	UseShoulderCamera      bool                `json:"use_shoulder_camera"`
	BrandEnabled           bool                `json:"brand_enabled"`
	PovHudEnabled          bool                `json:"pov_hud_enabled"`
	HLAEPovEnabled         bool                `json:"hlae_pov_enabled"`
	PovRadarEnabled        bool                `json:"pov_radar_enabled"`
	SkyBlackout            bool                `json:"sky_blackout"`
	DisableClouds          bool                `json:"disable_clouds"`
	LeftHandViewModel      bool                `json:"left_hand_viewmodel"`
	DisableProjectileGlow  bool                `json:"disable_projectile_glow"`
	KillFeedLifetime       int                 `json:"kill_feed_lifetime"`
	PovKillFeedOnly        bool                `json:"pov_kill_feed_only"`
	BlockKillFeed          bool                `json:"block_kill_feed"`
	NoFlashStrength        float64             `json:"noflash_strength"`
	LastChangelogVersion   string              `json:"last_changelog_version,omitempty"`
	ClipActionSettings     *ClipActionSettings `json:"clip_action_settings,omitempty"`
}

type ClipActionSettings struct {
	EnableVoiceIndices  bool `json:"enable_voice_indices"`
	VoiceIndicesValue   int  `json:"voice_indices_value"`
	EnableVoiceIndicesH bool `json:"enable_voice_indices_h"`
	VoiceIndicesHValue  int  `json:"voice_indices_h_value"`
}

const (
	DefaultKillerPreSeconds  = 4.0
	DefaultKillerPostSeconds = 4.0
	DefaultVictimPreSeconds  = 2.0
	DefaultVictimPostSeconds = 2.0
	MinClipWindowSeconds     = 1.0
	MaxClipWindowSeconds     = 20.0
	DefaultRecordFPS         = 60
	DefaultRecordQuality     = "high"
	DefaultEditFPS           = 60
	MinEditFPS               = 24
	MaxEditFPS               = 240
	DefaultEditQuality       = "high"
	DefaultVideoPreset       = "auto"
	DefaultLaunchResolution  = "4:3"
	LaunchResolution16x9     = "16:9"
	LaunchResolution4x3      = "4:3"
	LaunchResolution4x3Low   = "4:3_1280x960"
	DefaultKillFeedLifetime  = 4
	MinKillFeedLifetime      = 1
	MaxKillFeedLifetime      = 10
	// NoFlashStrength is the HLAE `mirv_noflash` strength in [0, 1]. Zero is
	// the default and means no command is written at all, so a demo keeps the
	// engine's normal flash effect.
	DefaultNoFlashStrength  = 0.0
	MinNoFlashStrength      = 0.0
	MaxNoFlashStrength      = 1.0
	NoFlashStrengthDecimals = 2
)

func Default(dataDir string) *Config {
	return &Config{
		HLAEExe:               filepath.Join(dataDir, "hlae", "HLAE.exe"),
		PluginDLL:             filepath.Join(dataDir, "plugin", "server.dll"),
		FFmpegDir:             filepath.Join(dataDir, "ffmpeg", "bin"),
		DownloadSource:        defaultDownloadSource(),
		KillerPreSeconds:      DefaultKillerPreSeconds,
		KillerPostSeconds:     DefaultKillerPostSeconds,
		VictimPreSeconds:      DefaultVictimPreSeconds,
		VictimPostSeconds:     DefaultVictimPostSeconds,
		AutoAddVictimView:     true,
		RecordFPS:             DefaultRecordFPS,
		RecordQuality:         DefaultRecordQuality,
		MotionBlurEnabled:     false,
		EditFPS:               DefaultEditFPS,
		EditQuality:           DefaultEditQuality,
		VideoPreset:           DefaultVideoPreset,
		LaunchResolution:      DefaultLaunchResolution,
		RecordOutputDir:       filepath.Join(dataDir, "outputs"),
		EnableSpecShowXray:    true,
		HideAllUI:             false,
		HidePlayerAvatars:     false,
		HideChatMessages:      true,
		UseShoulderCamera:     false,
		BrandEnabled:          true,
		PovHudEnabled:         true,
		HLAEPovEnabled:        false,
		PovRadarEnabled:       false,
		SkyBlackout:           true,
		DisableClouds:         false,
		LeftHandViewModel:     false,
		DisableProjectileGlow: false,
		KillFeedLifetime:      DefaultKillFeedLifetime,
		PovKillFeedOnly:       false,
		BlockKillFeed:         false,
		NoFlashStrength:       DefaultNoFlashStrength,
		ClipActionSettings:    Ptr(DefaultClipActionSettings()),
	}
}

// EnsureFirstInstallChangelogSeed 在 config.json 不存在时创建一份 Default(),
// 并将 LastChangelogVersion 预设为当前版本，避免全新安装首次进入主界面时弹出"更新日志"。
// 当 config.json 已经存在（无论是否带 last_changelog_version key），不做任何修改。
// 必须在任何 LoadOrCreate 调用之前调用，否则会失去"首装"判定语义。
// 返回 seeded=true 仅用于调用方日志或测试。
func EnsureFirstInstallChangelogSeed(path, dataDir, currentVersion string) (bool, error) {
	return ensureFirstInstallChangelogSeed(path, dataDir, currentVersion, Save)
}

func ensureFirstInstallChangelogSeed(path, dataDir, currentVersion string, save func(string, *Config) error) (bool, error) {
	currentVersion = strings.TrimSpace(currentVersion)
	if currentVersion == "" {
		return false, nil
	}
	if _, err := os.Stat(path); err == nil {
		return false, nil
	} else if !os.IsNotExist(err) {
		return false, fmt.Errorf("读取配置文件失败: %w", err)
	}
	cfg := Default(dataDir)
	cfg.LastChangelogVersion = currentVersion
	if save == nil {
		save = Save
	}
	if err := save(path, cfg); err != nil {
		return false, err
	}
	return true, nil
}

func LoadOrCreate(path, dataDir string) (*Config, error) {
	return loadOrCreate(path, dataDir, Save)
}

func loadOrCreate(path, dataDir string, save func(string, *Config) error) (*Config, error) {
	if save == nil {
		save = Save
	}
	cfg := Default(dataDir)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			if err := save(path, cfg); err != nil {
				return nil, err
			}
			return cfg, nil
		}
		return nil, fmt.Errorf("读取配置文件失败: %w", err)
	}
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置文件失败: %w", err)
	}
	// Keep a deep copy so ApplyDefaults can be compared without being affected
	// by mutations to the nested ClipActionSettings pointer or encoder slice.
	beforeBytes, err := json.Marshal(cfg)
	if err != nil {
		return nil, fmt.Errorf("序列化配置失败: %w", err)
	}
	var before Config
	if err := json.Unmarshal(beforeBytes, &before); err != nil {
		return nil, fmt.Errorf("复制配置失败: %w", err)
	}
	if !strings.Contains(string(data), `"enable_spec_show_xray_zero"`) {
		cfg.EnableSpecShowXray = true
	}
	if !strings.Contains(string(data), `"sky_blackout"`) {
		cfg.SkyBlackout = true
	}
	if !strings.Contains(string(data), `"kill_feed_lifetime"`) {
		cfg.KillFeedLifetime = DefaultKillFeedLifetime
	}
	ApplyDefaults(cfg, dataDir)
	if configNeedsSave(data, &before, cfg) {
		if err := save(path, cfg); err != nil {
			return nil, err
		}
	}
	return cfg, nil
}

func configNeedsSave(raw []byte, before, after *Config) bool {
	if !reflect.DeepEqual(before, after) {
		return true
	}

	var rawFields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &rawFields); err != nil {
		return true
	}
	encoded, err := json.Marshal(after)
	if err != nil {
		return true
	}
	var normalizedFields map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &normalizedFields); err != nil {
		return true
	}
	for key := range normalizedFields {
		if _, exists := rawFields[key]; !exists {
			return true
		}
	}
	return false
}

func ApplyDefaults(cfg *Config, dataDir string) {
	base := Default(dataDir)
	if cfg.HLAEPovEnabled {
		cfg.PovHudEnabled = false
		cfg.PovRadarEnabled = false
	}
	cfg.CS2Dir = CleanPath(cfg.CS2Dir)
	cfg.CS2Exe = CleanPath(cfg.CS2Exe)
	cfg.FiveEPlayerName = strings.TrimSpace(cfg.FiveEPlayerName)
	cfg.HLAEChannel = strings.TrimSpace(cfg.HLAEChannel)
	if cfg.HLAEExe == "" {
		cfg.HLAEExe = base.HLAEExe
	} else {
		cfg.HLAEExe = CleanPath(cfg.HLAEExe)
	}
	if cfg.PluginDLL == "" {
		cfg.PluginDLL = base.PluginDLL
	} else {
		cfg.PluginDLL = CleanPath(cfg.PluginDLL)
	}
	if cfg.FFmpegDir == "" {
		cfg.FFmpegDir = base.FFmpegDir
	} else {
		cfg.FFmpegDir = CleanPath(cfg.FFmpegDir)
	}
	if !isSupportedDownloadSource(cfg.DownloadSource) {
		cfg.DownloadSource = defaultDownloadSource()
	}
	cfg.KillerPreSeconds = NormalizeClipWindowSeconds(cfg.KillerPreSeconds, DefaultKillerPreSeconds)
	cfg.KillerPostSeconds = NormalizeClipWindowSeconds(cfg.KillerPostSeconds, DefaultKillerPostSeconds)
	cfg.VictimPreSeconds = NormalizeClipWindowSeconds(cfg.VictimPreSeconds, DefaultVictimPreSeconds)
	cfg.VictimPostSeconds = NormalizeClipWindowSeconds(cfg.VictimPostSeconds, DefaultVictimPostSeconds)
	if cfg.RecordFPS <= 0 {
		cfg.RecordFPS = DefaultRecordFPS
	}
	cfg.RecordQuality = strings.ToLower(strings.TrimSpace(cfg.RecordQuality))
	if !isSupportedEditQuality(cfg.RecordQuality) {
		cfg.RecordQuality = DefaultRecordQuality
	}
	if cfg.EditFPS <= 0 {
		cfg.EditFPS = DefaultEditFPS
	}
	if cfg.EditFPS < MinEditFPS {
		cfg.EditFPS = MinEditFPS
	}
	if cfg.EditFPS > MaxEditFPS {
		cfg.EditFPS = MaxEditFPS
	}
	cfg.EditQuality = strings.ToLower(strings.TrimSpace(cfg.EditQuality))
	if !isSupportedEditQuality(cfg.EditQuality) {
		cfg.EditQuality = DefaultEditQuality
	}
	cfg.VideoPreset = strings.ToLower(strings.TrimSpace(cfg.VideoPreset))
	if !isSupportedVideoPreset(cfg.VideoPreset) {
		cfg.VideoPreset = DefaultVideoPreset
	}
	cfg.FFmpegDetectedPreset = strings.ToLower(strings.TrimSpace(cfg.FFmpegDetectedPreset))
	if !isSupportedDetectedPreset(cfg.FFmpegDetectedPreset) {
		cfg.FFmpegDetectedPreset = ""
	}
	cfg.FFmpegDetectedEncoders = normalizeEncoderList(cfg.FFmpegDetectedEncoders)
	cfg.FFmpegDetectedAt = strings.TrimSpace(cfg.FFmpegDetectedAt)
	cfg.LaunchResolution = strings.TrimSpace(cfg.LaunchResolution)
	if !IsSupportedLaunchResolution(cfg.LaunchResolution) {
		cfg.LaunchResolution = DefaultLaunchResolution
	}
	cfg.RecordOutputDir = base.RecordOutputDir
	if cfg.KillFeedLifetime < MinKillFeedLifetime {
		cfg.KillFeedLifetime = MinKillFeedLifetime
	}
	if cfg.KillFeedLifetime > MaxKillFeedLifetime {
		cfg.KillFeedLifetime = MaxKillFeedLifetime
	}
	cfg.NoFlashStrength = NormalizeNoFlashStrength(cfg.NoFlashStrength)
	if cfg.ClipActionSettings == nil {
		cfg.ClipActionSettings = Ptr(DefaultClipActionSettings())
	}
}

func NormalizeClipWindowSeconds(value float64, fallback float64) float64 {
	if value <= 0 {
		value = fallback
	}
	if value < MinClipWindowSeconds {
		value = MinClipWindowSeconds
	}
	if value > MaxClipWindowSeconds {
		value = MaxClipWindowSeconds
	}
	return math.Round(value*2) / 2
}

// NormalizeNoFlashStrength clamps the HLAE flash suppression strength into
// [0, 1] and rounds it to the persisted precision. A NaN or infinite input
// falls back to the default so a hand-edited config cannot poison the command.
func NormalizeNoFlashStrength(value float64) float64 {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return DefaultNoFlashStrength
	}
	if value < MinNoFlashStrength {
		value = MinNoFlashStrength
	}
	if value > MaxNoFlashStrength {
		value = MaxNoFlashStrength
	}
	scale := math.Pow10(NoFlashStrengthDecimals)
	return math.Round(value*scale) / scale
}

func DefaultClipActionSettings() ClipActionSettings {
	return ClipActionSettings{
		EnableVoiceIndices:  true,
		VoiceIndicesValue:   -1,
		EnableVoiceIndicesH: true,
		VoiceIndicesHValue:  -1,
	}
}

func ResolveClipActionSettings(cfg *Config) ClipActionSettings {
	if cfg == nil || cfg.ClipActionSettings == nil {
		return DefaultClipActionSettings()
	}
	settings := *cfg.ClipActionSettings
	enabled := settings.EnableVoiceIndices && settings.EnableVoiceIndicesH
	settings.EnableVoiceIndices = enabled
	settings.EnableVoiceIndicesH = enabled
	return settings
}

func SetClipActionSettings(cfg *Config, settings ClipActionSettings) {
	if cfg == nil {
		return
	}
	enabled := settings.EnableVoiceIndices && settings.EnableVoiceIndicesH
	settings.EnableVoiceIndices = enabled
	settings.EnableVoiceIndicesH = enabled
	cfg.ClipActionSettings = Ptr(settings)
}

func defaultDownloadSource() string {
	supported := endpoints.SupportedReleaseSources()
	if len(supported) > 0 {
		return supported[0]
	}
	return "custom"
}

func isSupportedDownloadSource(source string) bool {
	source = strings.ToLower(strings.TrimSpace(source))
	for _, supported := range endpoints.SupportedReleaseSources() {
		if source == supported {
			return true
		}
	}
	return false
}

func isSupportedEditQuality(quality string) bool {
	switch strings.ToLower(strings.TrimSpace(quality)) {
	case "standard", "high", "ultra":
		return true
	default:
		return false
	}
}

func IsSupportedLaunchResolution(launchResolution string) bool {
	switch strings.TrimSpace(launchResolution) {
	case LaunchResolution16x9, LaunchResolution4x3, LaunchResolution4x3Low:
		return true
	default:
		return false
	}
}

func isSupportedVideoPreset(preset string) bool {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "auto", "c1", "n1", "a1", "i1":
		return true
	default:
		return false
	}
}

func isSupportedDetectedPreset(preset string) bool {
	switch strings.ToLower(strings.TrimSpace(preset)) {
	case "", "c1", "n1", "a1", "i1", "n1_h264", "a1_h264", "i1_h264":
		return true
	default:
		return false
	}
}

func normalizeEncoderList(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(values))
	out := make([]string, 0, len(values))
	for _, raw := range values {
		normalized := strings.ToLower(strings.TrimSpace(raw))
		if normalized == "" {
			continue
		}
		if _, exists := seen[normalized]; exists {
			continue
		}
		seen[normalized] = struct{}{}
		out = append(out, normalized)
	}
	sort.Strings(out)
	if len(out) == 0 {
		return nil
	}
	return out
}

func Save(path string, cfg *Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化配置失败: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".tmp-")
	if err != nil {
		return fmt.Errorf("创建临时配置文件失败: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if err := tmp.Chmod(0644); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("设置临时配置文件权限失败: %w", err)
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("写入临时配置文件失败: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("同步临时配置文件失败: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("关闭临时配置文件失败: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return fmt.Errorf("替换配置文件失败: %w", err)
	}
	return nil
}

func CleanPath(path string) string {
	path = strings.TrimSpace(strings.Trim(path, "\"'"))
	if path == "" {
		return ""
	}
	return filepath.Clean(filepath.FromSlash(path))
}

func JoinExe(dir, name string) string {
	if dir == "" {
		return ""
	}
	return filepath.Join(dir, name)
}

func Ptr[T any](v T) *T {
	return &v
}
