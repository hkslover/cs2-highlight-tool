package app

import (
	"context"
	"strconv"

	"cs2-highlight-tool-v2/internal/envsetup"
	"cs2-highlight-tool-v2/internal/matches"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// ListMatches is read-only: it registers with the workspace lifecycle but does
// not hold a file reservation or prevent clearing Demo/output directories.
func (a *App) ListMatches(page int) (*matches.MatchListResult, error) {
	session := a.ensureWorkspaceSession()
	if session == nil {
		return nil, workspaceNotInitializedErr()
	}
	ctx, release, ok := session.beginTask()
	if !ok {
		return nil, workspaceNotInitializedErr()
	}
	defer release()
	return matches.NewClient().List(ctx, page)
}

// ImportMatch returns every map demo in one match archive, in a stable order.
func (a *App) ImportMatch(request matches.ImportRequest) ([]string, error) {
	request, err := matches.ValidateRequest(request)
	if err != nil {
		return nil, err
	}
	ctx, release, dataDir, err := a.beginManagedWorkspaceTaskUse()
	if err != nil {
		return nil, err
	}
	defer release()
	id := strconv.FormatInt(request.MatchID, 10)
	paths, _, err := a.importCoordinator().doPaths(ctx, ctx,
		platformImportKey{platform: platformImportMatches, matchID: id},
		func(runCtx context.Context) ([]string, error) {
			a.emitImportDownloadStarted(matches.ProgressPrefix+id, matches.StageResolving, "")
			paths, err := matches.NewClient().ImportWithStage(runCtx, request, dataDir, func(stage string, active bool, percent float64, indeterminate bool) {
				if a.ctx == nil || runCtx.Err() != nil {
					return
				}
				wailsruntime.EventsEmit(a.ctx, "download_progress", envsetup.ProgressMessage{
					ComponentID: matches.ProgressPrefix + id,
					Active:      active, Percent: percent, Indeterminate: indeterminate,
					Stage: stage,
				})
			})
			a.emitImportDownloadFinished(matches.ProgressPrefix+id, "", err)
			return paths, err
		})
	return paths, err
}
