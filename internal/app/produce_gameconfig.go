package app

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"cs2-highlight-tool-v2/internal/config"
	"cs2-highlight-tool-v2/internal/producegame"
)

const (
	produceGameInfoBackupSuffix   = ".cs2ht_produce.bak"
	producePluginDLLBackupSuffix  = ".cs2ht_plugin.bak"
	producePluginDLLMissingMarker = "cs2-highlight-tool:plugin-dll-target-missing:v1\n"
)

type gameInfoSessionState struct {
	gameInfoPath string
	backupPath   string
	modified     bool
}

type pluginDLLSessionState struct {
	targetPath       string
	backupPath       string
	binDirPath       string
	pluginDirPath    string
	modified         bool
	binDirCreated    bool
	pluginDirCreated bool
}

// povSessionState tracks POV HUD vpk file lifecycle for a single produce session.
// Per Decision D3 in the POV HUD recording PRD, we never introduce a `.cs2ht_pov.bak`
// backup file: if csgo/pov.vpk already exists when prepare runs we leave the user's
// file untouched (vpkInstalled=false) and never touch it on restore. Only files we
// wrote ourselves (vpkInstalled=true) are removed during restore.
type povSessionState struct {
	vpkPath      string
	vpkInstalled bool
}

// gameInfoPrepOptions is the explicit search-path contract of one game
// environment preparation. The formal produce pipeline always enables the
// plugin path and follows cfg.BrandEnabled and cfg.PovHudEnabled; the debug
// workbench derives every entry from its own launch request.
type gameInfoPrepOptions struct {
	InjectPlugin  bool
	BrandEnabled  bool
	PovHudEnabled bool
}

func (a *App) prepareGameInfoForProduce() error {
	cfg, err := a.loadConfig()
	if err != nil {
		return err
	}
	return a.prepareGameInfoForProduceWithOptions(gameInfoPrepOptions{
		InjectPlugin:  true,
		BrandEnabled:  cfg.BrandEnabled,
		PovHudEnabled: cfg.PovHudEnabled,
	})
}

func (a *App) prepareGameInfoForProduceWithOptions(opts gameInfoPrepOptions) error {
	cfg, err := a.loadConfig()
	if err != nil {
		return err
	}
	return a.prepareGameInfoWithConfig(cfg, opts)
}

// prepareGameInfoWithConfig prepares the gameinfo search paths from one frozen
// config snapshot. Every helper in a launch pipeline must share that snapshot
// so a concurrent CS2 path change cannot split the prepared install from the
// one HLAE starts.
func (a *App) prepareGameInfoWithConfig(cfg *config.Config, opts gameInfoPrepOptions) error {
	cs2Exe, err := resolveCS2ExeForLaunch(cfg)
	if err != nil {
		return err
	}
	gameInfoPath, err := producegame.ResolveGameInfoPath(cs2Exe, config.CleanPath(cfg.CS2Dir))
	if err != nil {
		return err
	}
	if err := a.recoverStaleGameInfoBackup(gameInfoPath); err != nil {
		return err
	}
	contentBytes, err := os.ReadFile(gameInfoPath)
	if err != nil {
		return fmt.Errorf("读取 gameinfo.gi 失败: %w", err)
	}
	content := string(contentBytes)

	// The desired set is injected in a stable order (plugin, brand, POV) so the
	// brand HUD style keeps priority over POV. The disabled set is removed from
	// the effective search paths without deleting the user's own VPK/DLL; the
	// session backup restores the exact original content on exit.
	desired := make([]string, 0, 3)
	if opts.InjectPlugin {
		desired = append(desired, producegame.SearchPathPlugin)
	}
	if opts.BrandEnabled {
		desired = append(desired, producegame.SearchPathBrand)
	}
	if opts.PovHudEnabled {
		desired = append(desired, producegame.SearchPathPOV)
	}
	disabled := make([]string, 0, 3)
	if !opts.InjectPlugin {
		disabled = append(disabled, producegame.SearchPathPlugin)
	}
	if !opts.BrandEnabled {
		disabled = append(disabled, producegame.SearchPathBrand)
	}
	if !opts.PovHudEnabled {
		disabled = append(disabled, producegame.SearchPathPOV)
	}

	needsWork := false
	for _, p := range desired {
		if !producegame.HasSearchPath(content, p) {
			needsWork = true
			break
		}
	}
	if !needsWork {
		for _, p := range disabled {
			if producegame.HasSearchPath(content, p) {
				needsWork = true
				break
			}
		}
	}
	if !needsWork {
		a.produceStateMu.Lock()
		a.produceState.gameInfo = gameInfoSessionState{
			gameInfoPath: gameInfoPath,
			backupPath:   "",
			modified:     false,
		}
		a.produceStateMu.Unlock()
		return nil
	}

	updated := content
	for _, p := range disabled {
		next, _ := producegame.RemoveSearchPath(updated, p)
		updated = next
	}
	for _, p := range desired {
		next, ok := producegame.InjectSearchPath(updated, p)
		if !ok {
			return fmt.Errorf("无法在 gameinfo.gi 中找到可注入位置")
		}
		updated = next
	}
	backupPath := gameInfoPath + produceGameInfoBackupSuffix
	if err := writeGameInfo(backupPath, contentBytes); err != nil {
		return fmt.Errorf("备份 gameinfo.gi 失败: %w", err)
	}
	if err := writeGameInfo(gameInfoPath, []byte(updated)); err != nil {
		return fmt.Errorf("写入 gameinfo.gi 失败: %w", err)
	}
	a.produceStateMu.Lock()
	a.produceState.gameInfo = gameInfoSessionState{
		gameInfoPath: gameInfoPath,
		backupPath:   backupPath,
		modified:     true,
	}
	a.produceStateMu.Unlock()
	return nil
}

func (a *App) recoverStaleGameInfoBackup(gameInfoPath string) error {
	gameInfoPath = strings.TrimSpace(gameInfoPath)
	if gameInfoPath == "" {
		return nil
	}

	a.produceStateMu.Lock()
	activeState := a.produceState.gameInfo
	a.produceStateMu.Unlock()
	if activeState.modified &&
		samePath(activeState.gameInfoPath, gameInfoPath) &&
		strings.TrimSpace(activeState.backupPath) != "" {
		return nil
	}

	backupPath := gameInfoPath + produceGameInfoBackupSuffix
	if _, err := os.Stat(backupPath); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("读取残留 gameinfo 备份失败: %w", err)
	}
	backupBytes, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("读取残留 gameinfo 备份失败: %w", err)
	}
	if !usableGameInfo(backupBytes) {
		return fmt.Errorf("gameinfo.gi 备份不完整，已保留现场: %s", backupPath)
	}
	currentBytes, err := os.ReadFile(gameInfoPath)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("读取当前 gameinfo.gi 失败: %w", err)
	}
	if !usableGameInfo(currentBytes) {
		// Only replace a missing, empty or recognizably truncated file. An
		// unfamiliar live format may belong to a newer game version.
		stripped, _ := removeStaleInjectedSearchPaths(string(currentBytes), string(backupBytes))
		if len(bytes.TrimSpace(currentBytes)) > 0 && !bytes.HasPrefix(backupBytes, currentBytes) && !strings.HasPrefix(string(backupBytes), stripped) {
			return fmt.Errorf("无法确认 gameinfo.gi 完整性，已保留原文件和备份: %s", backupPath)
		}
		if err := writeGameInfo(gameInfoPath, backupBytes); err != nil {
			return fmt.Errorf("恢复残留 gameinfo.gi 失败: %w", err)
		}
	} else if recovered, changed := removeStaleInjectedSearchPaths(string(currentBytes), string(backupBytes)); changed {
		if err := writeGameInfo(gameInfoPath, []byte(recovered)); err != nil {
			return fmt.Errorf("恢复残留 gameinfo.gi 失败: %w", err)
		}
	}
	if err := os.Remove(backupPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("清理残留 gameinfo 备份失败: %w", err)
	}
	return nil
}

// removeStaleInjectedSearchPaths removes only extra known search-path entries
// that the previous produce session could have added. Entries already present
// in the backup are kept, preserving pre-existing user/Steam configuration.
func removeStaleInjectedSearchPaths(current string, backup string) (string, bool) {
	backupCounts := make(map[string]int, len(knownInjectedSearchPaths()))
	currentCounts := make(map[string]int, len(knownInjectedSearchPaths()))
	for _, searchPath := range knownInjectedSearchPaths() {
		backupCounts[searchPath] = countSearchPathEntries(backup, searchPath)
		currentCounts[searchPath] = countSearchPathEntries(current, searchPath)
	}

	removeCounts := make(map[string]int, len(knownInjectedSearchPaths()))
	for _, searchPath := range knownInjectedSearchPaths() {
		// One produce session can add at most one entry for each path. Remove
		// only that one so additional entries written by the user/Steam survive.
		if currentCounts[searchPath] > backupCounts[searchPath] {
			removeCounts[searchPath] = 1
		}
	}

	changed := false
	lines := strings.Split(current, "\n")
	kept := make([]string, 0, len(lines))
	for _, line := range lines {
		removed := false
		for _, searchPath := range knownInjectedSearchPaths() {
			if removeCounts[searchPath] > 0 && producegame.HasSearchPath(line, searchPath) {
				removeCounts[searchPath]--
				changed = true
				removed = true
				break
			}
		}
		if !removed {
			kept = append(kept, line)
		}
	}
	if !changed {
		return current, false
	}
	return strings.Join(kept, "\n"), true
}

func countSearchPathEntries(content string, searchPath string) int {
	count := 0
	for _, line := range strings.Split(content, "\n") {
		if producegame.HasSearchPath(line, searchPath) {
			count++
		}
	}
	return count
}

// preparePovForProduce drops the embedded pov.vpk into csgo/pov.vpk when the
// POV HUD toggle is enabled. Per Decision D3 in the POV HUD recording PRD, an
// existing pov.vpk file is left strictly alone (sourcing the user's own bytes),
// and only files we write ourselves are removed on restore — there is no
// .cs2ht_pov.bak. Callers must invoke forceRestoreProduceEnvironmentForProduce
// on failure to roll back any earlier gameinfo / plugin-DLL preparation.
func (a *App) preparePovForProduce() error {
	cfg, err := a.loadConfig()
	if err != nil {
		return err
	}
	return a.preparePovForProduceWithOptions(cfg.PovHudEnabled)
}

func (a *App) preparePovForProduceWithOptions(povHudEnabled bool) error {
	cfg, err := a.loadConfig()
	if err != nil {
		return err
	}
	return a.preparePovWithConfig(cfg, povHudEnabled)
}

// preparePovWithConfig installs the POV VPK from one frozen config snapshot.
func (a *App) preparePovWithConfig(cfg *config.Config, povHudEnabled bool) error {
	if !povHudEnabled {
		// Toggle off — leave POV session state empty. A pre-existing pov.vpk is
		// never deleted; the disabled search path is handled by gameinfo prep.
		return nil
	}
	cs2Exe, err := resolveCS2ExeForLaunch(cfg)
	if err != nil {
		return err
	}
	gameInfoPath := ""
	a.produceStateMu.Lock()
	gameInfoPath = strings.TrimSpace(a.produceState.gameInfo.gameInfoPath)
	a.produceStateMu.Unlock()
	if gameInfoPath == "" {
		gameInfoPath, err = producegame.ResolveGameInfoPath(cs2Exe, config.CleanPath(cfg.CS2Dir))
		if err != nil {
			return err
		}
	}
	csgoDir := filepath.Dir(gameInfoPath)
	vpkPath := filepath.Join(csgoDir, "pov.vpk")

	if info, statErr := os.Stat(vpkPath); statErr == nil {
		if info.IsDir() {
			return fmt.Errorf("POV vpk 目标路径被目录占用: %s", vpkPath)
		}
		// User-supplied (or pre-existing) vpk — do not touch.
		a.produceStateMu.Lock()
		a.produceState.pov = povSessionState{
			vpkPath:      vpkPath,
			vpkInstalled: false,
		}
		a.produceStateMu.Unlock()
		return nil
	} else if !os.IsNotExist(statErr) {
		return fmt.Errorf("读取 POV vpk 失败: %w", statErr)
	}

	if len(producegame.PovVPK) == 0 {
		return fmt.Errorf("POV vpk 资源为空，无法投放")
	}
	if err := os.WriteFile(vpkPath, producegame.PovVPK, 0644); err != nil {
		return fmt.Errorf("写入 POV vpk 失败: %w", err)
	}
	a.produceStateMu.Lock()
	a.produceState.pov = povSessionState{
		vpkPath:      vpkPath,
		vpkInstalled: true,
	}
	a.produceStateMu.Unlock()
	return nil
}

func (a *App) preparePluginDLLForProduce() (retErr error) {
	cfg, err := a.loadConfig()
	if err != nil {
		return err
	}
	return a.preparePluginDLLWithConfig(cfg)
}

// preparePluginDLLWithConfig injects the plugin DLL resolved from one frozen
// config snapshot.
func (a *App) preparePluginDLLWithConfig(cfg *config.Config) (retErr error) {
	cs2Exe, err := resolveCS2ExeForLaunch(cfg)
	if err != nil {
		return err
	}
	pluginSourcePath := a.resolvePluginDLLSourcePath(cfg)
	if pluginSourcePath == "" {
		return fmt.Errorf("插件 DLL 路径为空，请先在设置中配置")
	}
	sourceInfo, err := os.Stat(pluginSourcePath)
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("插件 DLL 不存在: %s", pluginSourcePath)
		}
		return fmt.Errorf("读取插件 DLL 失败: %w", err)
	}
	if sourceInfo.IsDir() {
		return fmt.Errorf("插件 DLL 路径不是文件: %s", pluginSourcePath)
	}

	gameInfoPath := ""
	a.produceStateMu.Lock()
	gameInfoPath = strings.TrimSpace(a.produceState.gameInfo.gameInfoPath)
	a.produceStateMu.Unlock()
	if gameInfoPath == "" {
		gameInfoPath, err = producegame.ResolveGameInfoPath(cs2Exe, config.CleanPath(cfg.CS2Dir))
		if err != nil {
			return err
		}
	}

	csgoDir := filepath.Dir(gameInfoPath)
	pluginDirPath := filepath.Join(csgoDir, "plugin")
	binDirPath := filepath.Join(pluginDirPath, "bin")
	targetPath := filepath.Join(binDirPath, "server.dll")
	modified := !samePath(pluginSourcePath, targetPath)
	backupPath := ""
	pluginDirCreated := false
	binDirCreated := false
	if err := a.recoverStalePluginDLLBackup(targetPath); err != nil {
		return err
	}

	defer func() {
		if retErr == nil {
			return
		}
		if modified {
			if strings.TrimSpace(backupPath) != "" {
				_ = restorePluginDLLBackup(backupPath, targetPath)
			} else if strings.TrimSpace(targetPath) != "" {
				_ = os.Remove(targetPath)
			}
		}
		if binDirCreated {
			_ = removeDirIfEmpty(binDirPath)
		}
		if pluginDirCreated {
			_ = removeDirIfEmpty(pluginDirPath)
		}
	}()

	pluginInfo, err := os.Stat(pluginDirPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("读取插件目录失败: %w", err)
		}
		pluginDirCreated = true
	} else if !pluginInfo.IsDir() {
		return fmt.Errorf("插件目录路径被文件占用: %s", pluginDirPath)
	}

	binInfo, err := os.Stat(binDirPath)
	if err != nil {
		if !os.IsNotExist(err) {
			return fmt.Errorf("读取插件 bin 目录失败: %w", err)
		}
		binDirCreated = true
	} else if !binInfo.IsDir() {
		return fmt.Errorf("插件 bin 目录路径被文件占用: %s", binDirPath)
	}

	if err := os.MkdirAll(binDirPath, 0755); err != nil {
		return fmt.Errorf("创建插件 bin 目录失败: %w", err)
	}

	if modified {
		targetInfo, targetErr := os.Stat(targetPath)
		if targetErr == nil {
			if targetInfo.IsDir() {
				return fmt.Errorf("目标插件 DLL 路径被目录占用: %s", targetPath)
			}
			backupPath = targetPath + producePluginDLLBackupSuffix
			if err := copyFileWithReplace(targetPath, backupPath); err != nil {
				return fmt.Errorf("备份目标插件 DLL 失败: %w", err)
			}
		} else if !os.IsNotExist(targetErr) {
			return fmt.Errorf("读取目标插件 DLL 失败: %w", targetErr)
		} else {
			backupPath = targetPath + producePluginDLLBackupSuffix
			if err := os.WriteFile(backupPath, []byte(producePluginDLLMissingMarker), 0644); err != nil {
				return fmt.Errorf("记录目标插件 DLL 缺失状态失败: %w", err)
			}
		}

		if err := copyFileWithReplace(pluginSourcePath, targetPath); err != nil {
			return fmt.Errorf("注入插件 DLL 失败: %w", err)
		}
	}

	a.produceStateMu.Lock()
	a.produceState.pluginDLL = pluginDLLSessionState{
		targetPath:       targetPath,
		backupPath:       backupPath,
		binDirPath:       binDirPath,
		pluginDirPath:    pluginDirPath,
		modified:         modified,
		binDirCreated:    binDirCreated,
		pluginDirCreated: pluginDirCreated,
	}
	a.produceStateMu.Unlock()
	return nil
}

func (a *App) recoverStalePluginDLLBackup(targetPath string) error {
	targetPath = strings.TrimSpace(targetPath)
	if targetPath == "" {
		return nil
	}

	a.produceStateMu.Lock()
	activeState := a.produceState.pluginDLL
	a.produceStateMu.Unlock()
	backupPath := targetPath + producePluginDLLBackupSuffix
	if activeState.modified &&
		samePath(activeState.targetPath, targetPath) &&
		samePath(activeState.backupPath, backupPath) {
		return nil
	}

	backupBytes, err := os.ReadFile(backupPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("读取残留插件 DLL 备份失败: %w", err)
	}
	if string(backupBytes) == producePluginDLLMissingMarker {
		if err := os.Remove(targetPath); err != nil && !os.IsNotExist(err) {
			return fmt.Errorf("移除残留注入插件 DLL 失败: %w", err)
		}
	} else if err := copyFileWithReplace(backupPath, targetPath); err != nil {
		return fmt.Errorf("恢复残留插件 DLL 失败: %w", err)
	}
	if err := os.Remove(backupPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("清理残留插件 DLL 备份失败: %w", err)
	}
	return nil
}

func restorePluginDLLBackup(backupPath string, targetPath string) error {
	backupPath = strings.TrimSpace(backupPath)
	targetPath = strings.TrimSpace(targetPath)
	if backupPath == "" || targetPath == "" {
		return fmt.Errorf("插件 DLL 恢复路径为空")
	}
	backupBytes, err := os.ReadFile(backupPath)
	if err != nil {
		return err
	}
	if string(backupBytes) == producePluginDLLMissingMarker {
		if err := os.Remove(targetPath); err != nil && !os.IsNotExist(err) {
			return err
		}
	} else if err := copyFileWithReplace(backupPath, targetPath); err != nil {
		return err
	}
	if err := os.Remove(backupPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// beginProduceEnvironmentPrep starts a new produce-environment generation.
// Every launch path that is about to prepare gameinfo / plugin DLL / POV
// files must call this first and pass the returned epoch to
// startProduceSessionWorker and to the error-path restores. Session restore
// deferrals are only allowed to touch an environment whose epoch they own, so
// a late-running old session can never restore over a newer session's files.
func (a *App) beginProduceEnvironmentPrep() uint64 {
	a.produceStateMu.Lock()
	defer a.produceStateMu.Unlock()
	a.produceEnvEpoch++
	a.produceState.envEpoch = a.produceEnvEpoch
	return a.produceEnvEpoch
}

func (a *App) forceRestoreGameInfoForProduce() error {
	return a.forceRestoreGameInfoForEpoch(0)
}

func (a *App) forceRestoreGameInfoForEpoch(epoch uint64) error {
	a.produceStateMu.Lock()
	defer a.produceStateMu.Unlock()
	if epoch != 0 && a.produceState.envEpoch != epoch {
		return nil
	}
	state := a.produceState.gameInfo
	if !state.modified || strings.TrimSpace(state.backupPath) == "" {
		return nil
	}
	backup, err := os.ReadFile(state.backupPath)
	if err != nil {
		return fmt.Errorf("读取 gameinfo 备份失败: %w", err)
	}
	if err := writeGameInfo(state.gameInfoPath, backup); err != nil {
		return fmt.Errorf("恢复 gameinfo.gi 失败: %w", err)
	}
	if err := os.Remove(state.backupPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("清理 gameinfo 备份失败: %w", err)
	}
	a.produceState.gameInfo = gameInfoSessionState{}
	return nil
}

func (a *App) forceRestorePluginDLLForProduce() error {
	return a.forceRestorePluginDLLForEpoch(0)
}

func (a *App) forceRestorePluginDLLForEpoch(epoch uint64) error {
	a.produceStateMu.Lock()
	defer a.produceStateMu.Unlock()
	if epoch != 0 && a.produceState.envEpoch != epoch {
		return nil
	}
	state := a.produceState.pluginDLL
	if !state.modified {
		return nil
	}

	var restoreErr error
	if strings.TrimSpace(state.backupPath) != "" {
		if _, err := os.Stat(state.backupPath); err != nil {
			if os.IsNotExist(err) {
				restoreErr = errors.Join(restoreErr, fmt.Errorf("插件 DLL 备份不存在: %s", state.backupPath))
			} else {
				restoreErr = errors.Join(restoreErr, fmt.Errorf("读取插件 DLL 备份失败: %w", err))
			}
		} else if err := restorePluginDLLBackup(state.backupPath, state.targetPath); err != nil {
			restoreErr = errors.Join(restoreErr, fmt.Errorf("恢复目标插件 DLL 失败: %w", err))
		}
	} else if strings.TrimSpace(state.targetPath) != "" {
		if err := os.Remove(state.targetPath); err != nil && !os.IsNotExist(err) {
			restoreErr = errors.Join(restoreErr, fmt.Errorf("移除注入插件 DLL 失败: %w", err))
		}
	}

	if state.binDirCreated {
		if err := removeDirIfEmpty(state.binDirPath); err != nil {
			restoreErr = errors.Join(restoreErr, fmt.Errorf("清理插件 bin 目录失败: %w", err))
		}
	}
	if state.pluginDirCreated {
		if err := removeDirIfEmpty(state.pluginDirPath); err != nil {
			restoreErr = errors.Join(restoreErr, fmt.Errorf("清理插件目录失败: %w", err))
		}
	}

	if restoreErr != nil {
		return restoreErr
	}
	a.produceState.pluginDLL = pluginDLLSessionState{}
	return nil
}

// forceRestorePovForProduce deletes csgo/pov.vpk only when we installed it
// ourselves in this session. Per D3, a pre-existing user file is never touched.
func (a *App) forceRestorePovForProduce() error {
	return a.forceRestorePovForEpoch(0)
}

func (a *App) forceRestorePovForEpoch(epoch uint64) error {
	a.produceStateMu.Lock()
	defer a.produceStateMu.Unlock()
	if epoch != 0 && a.produceState.envEpoch != epoch {
		return nil
	}
	state := a.produceState.pov
	if !state.vpkInstalled || strings.TrimSpace(state.vpkPath) == "" {
		a.produceState.pov = povSessionState{}
		return nil
	}
	if err := os.Remove(state.vpkPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("移除 POV vpk 失败: %w", err)
	}
	a.produceState.pov = povSessionState{}
	return nil
}

// forceRestoreProduceEnvironmentForProduce restores the environment prepared
// by the current produce-environment generation regardless of its epoch. It
// is used by App.Shutdown and by direct callers that are guaranteed to own
// the current environment.
func (a *App) forceRestoreProduceEnvironmentForProduce() error {
	return a.forceRestoreProduceEnvironmentForEpoch(0)
}

// forceRestoreProduceEnvironmentForEpoch restores the produce environment only
// when it is still owned by the given epoch (epoch 0 disables the ownership
// check for legacy/test callers). This is the entry point used by session-end
// deferrals: a session whose environment has been superseded by a newer
// session must not touch the newer session's gameinfo / plugin DLL / POV.
func (a *App) forceRestoreProduceEnvironmentForEpoch(epoch uint64) error {
	var restoreErr error
	if err := a.forceRestorePluginDLLForEpoch(epoch); err != nil {
		restoreErr = errors.Join(restoreErr, fmt.Errorf("恢复插件 DLL 失败: %w", err))
	}
	if err := a.forceRestorePovForEpoch(epoch); err != nil {
		restoreErr = errors.Join(restoreErr, fmt.Errorf("恢复 POV vpk 失败: %w", err))
	}
	if err := a.forceRestoreBrandForEpoch(epoch); err != nil {
		restoreErr = errors.Join(restoreErr, fmt.Errorf("恢复品牌 vpk 失败: %w", err))
	}
	if err := a.forceRestoreGameInfoForEpoch(epoch); err != nil {
		restoreErr = errors.Join(restoreErr, fmt.Errorf("恢复 gameinfo 失败: %w", err))
	}
	return restoreErr
}
