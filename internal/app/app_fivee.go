package app

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"cs2-highlight-tool-v2/internal/config"
	"cs2-highlight-tool-v2/internal/envsetup"
	"cs2-highlight-tool-v2/internal/fivee"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) GetFiveEPlayerName() string {
	cfg, err := a.loadConfig()
	if err != nil {
		if a != nil && a.ctx != nil {
			wailsruntime.LogError(a.ctx, fmt.Sprintf("load config for 5e player name failed: %v", err))
		}
		return ""
	}
	return strings.TrimSpace(cfg.FiveEPlayerName)
}

func (a *App) ListFiveERecentMatches(playerName string, page int) (*fivee.FiveEMatchListResult, error) {
	playerName = fivee.NormalizePlayerDomainInput(playerName)
	if err := a.saveFiveEPlayerName(playerName); err != nil {
		return nil, err
	}

	result := &fivee.FiveEMatchListResult{
		PlayerName: playerName,
		Matches:    make([]fivee.FiveEMatchItem, 0),
	}
	if playerName == "" {
		return result, nil
	}

	matches, err := fivee.ListRecentMatches(playerName, page)
	if err != nil {
		return nil, err
	}
	result.Matches = matches
	return result, nil
}

func (a *App) saveFiveEPlayerName(playerName string) error {
	_, err := a.updateConfig(func(cfg *config.Config) error {
		cfg.FiveEPlayerName = strings.TrimSpace(playerName)
		return nil
	})
	return err
}

func (a *App) ImportFiveEMatch(matchID string) ([]string, error) {
	// The admission comes before match-ID validation so a rejected directory
	// operation can never be bypassed by an import; the same reservation is
	// held until the shared import task really exits.
	workCtx, releaseFiles, dataDir, fileErr := a.beginManagedWorkspaceTaskUse()
	if fileErr != nil {
		return nil, fileErr
	}
	defer releaseFiles()

	downloadMatchID, err := fivee.ExtractMatchID(matchID)
	if err != nil {
		return nil, err
	}
	cacheRoot := filepath.Join(dataDir, "demo", "5e", downloadMatchID)
	progressID := fivee.ProgressComponentID(downloadMatchID)

	stablePath, ranImport, err := a.importCoordinator().do(
		workCtx,
		workCtx,
		platformImportKey{platform: platformImportFiveE, matchID: downloadMatchID},
		func(runCtx context.Context) (string, error) {
			a.emitImportDownloadStarted(progressID, "preparing", "")
			path, err := fivee.ImportDemoContext(runCtx, downloadMatchID, cacheRoot, func(active bool, percent float64, indeterminate bool) {
				a.emitFiveEDownloadProgress(progressID, active, percent, indeterminate)
			})
			a.emitImportDownloadFinished(progressID, "", err)
			return path, err
		},
	)
	if err != nil {
		return nil, err
	}
	// Only the caller that performed the real import owns one-time
	// post-processing; waiters reuse the prepared result without repeating it.
	if ranImport {
		a.cleanupLegacyRawDemoCopyAt(stablePath, dataDir)
	}
	return []string{stablePath}, nil
}

func (a *App) emitFiveEDownloadProgress(componentID string, active bool, percent float64, indeterminate bool) {
	if a == nil || a.ctx == nil || strings.TrimSpace(componentID) == "" {
		return
	}
	if session := a.workspaceSnapshot().session; session != nil && session.isClosed() {
		return
	}
	wailsruntime.EventsEmit(a.ctx, "download_progress", envsetup.ProgressMessage{
		ComponentID:   componentID,
		Active:        active,
		Percent:       percent,
		Indeterminate: indeterminate,
	})
}
