package app

import (
	"context"
	"path/filepath"
	"strings"

	"cs2-highlight-tool-v2/internal/envsetup"
	"cs2-highlight-tool-v2/internal/wanmei"
	"cs2-highlight-tool-v2/internal/wanmeicaptcha"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) ListWanmeiRecentMatches(page int) (*wanmei.WanmeiMatchListResult, error) {
	ctx, release, account, err := a.beginWanmeiTask()
	if err != nil {
		return nil, err
	}
	defer release()
	return account.Snapshot().ListRecentMatches(ctx, page)
}

func (a *App) beginWanmeiTask() (context.Context, func(), *wanmei.Account, error) {
	s := a.ensureWorkspaceSession()
	ctx, release, ok := s.beginTask()
	if !ok || s.wanmei == nil {
		release()
		return nil, nil, nil, workspaceNotInitializedErr()
	}
	return ctx, release, s.wanmei, nil
}

func (a *App) HasWanmeiPhoneLogin() (bool, error) {
	_, release, account, err := a.beginWanmeiTask()
	if err != nil {
		return false, err
	}
	defer release()
	return account.HasPhoneLogin(), nil
}

func (a *App) SendWanmeiSMS(phone string) error {
	ctx, release, account, err := a.beginWanmeiTask()
	if err != nil {
		return err
	}
	defer release()
	return account.SendSMS(ctx, phone, wanmeicaptcha.Verify)
}

func (a *App) LoginWanmeiBySMS(phone, code string) error {
	ctx, release, account, err := a.beginWanmeiTask()
	if err != nil {
		return err
	}
	defer release()
	return account.Login(ctx, phone, code)
}

func (a *App) LogoutWanmei() error {
	_, release, account, err := a.beginWanmeiTask()
	if err != nil {
		return err
	}
	defer release()
	return account.Logout()
}

func (a *App) ImportWanmeiMatch(matchID string) ([]string, error) {
	// See ImportFiveEMatch: the workspace reservation precedes normalization so
	// a directory clear cannot be bypassed, and it covers the whole shared task.
	workCtx, releaseFiles, dataDir, fileErr := a.beginManagedWorkspaceTaskUse()
	if fileErr != nil {
		return nil, fileErr
	}
	defer releaseFiles()

	downloadMatchID, err := wanmei.ExtractNumericMatchID(matchID)
	if err != nil {
		return nil, err
	}
	cacheRoot := filepath.Join(dataDir, "demo", "wanmei", downloadMatchID)
	progressID := wanmei.ProgressComponentID(downloadMatchID)

	var login wanmei.Session
	if session := a.workspaceSnapshot().session; session != nil {
		login = session.wanmei.Snapshot()
	}
	stablePath, ranImport, err := a.importCoordinator().do(
		workCtx,
		workCtx,
		platformImportKey{platform: platformImportWanmei, matchID: downloadMatchID},
		func(runCtx context.Context) (string, error) {
			a.emitImportDownloadStarted(progressID, "preparing", "")
			path, err := login.ImportDemoContext(runCtx, downloadMatchID, cacheRoot, func(active bool, percent float64, indeterminate bool) {
				a.emitWanmeiDownloadProgress(progressID, active, percent, indeterminate)
			})
			a.emitImportDownloadFinished(progressID, "", err)
			return path, err
		},
	)
	if err != nil {
		return nil, err
	}
	if ranImport {
		a.cleanupLegacyRawDemoCopyAt(stablePath, dataDir)
	}
	return []string{stablePath}, nil
}

func (a *App) emitWanmeiDownloadProgress(componentID string, active bool, percent float64, indeterminate bool) {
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
