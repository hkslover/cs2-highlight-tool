package app

import (
	"strings"

	"cs2-highlight-tool-v2/internal/envsetup"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// emitImportDownloadStarted emits the opening download_progress event of one
// real import attempt, with stage "preparing" (or "resolving" for pro
// matches) so the tray shows preparation until bytes actually move. Shared
// (requestID empty) events run inside the coordinator closure, so every
// actual download attempt — cache hits included — announces itself exactly
// once, paired with the terminal event from emitImportDownloadFinished; the
// frontend revives the match's previous finished row on this active pulse,
// so a terminal-only retry can neither be mistaken for a duplicate of the
// last attempt nor inherit its prune timer. A non-empty requestID scopes
// the event to one caller's pre-download phase (Steam address resolution):
// it only ever touches that caller's own row, never the shared download row.
func (a *App) emitImportDownloadStarted(componentID string, stage string, requestID string) {
	a.emitImportProgressMessage(envsetup.ProgressMessage{
		ComponentID:   componentID,
		Active:        true,
		Indeterminate: true,
		Stage:         stage,
		RequestID:     requestID,
	})
}

// emitImportDownloadFinished emits the single terminal download_progress
// event for a demo import, after the real import task has returned. The
// component ID (already canonicalized by the platform layer) plus the
// optional request ID are the only correlation the frontend needs: shared
// events close exactly the shared download row, request-scoped events
// close only that caller's resolution row. Shared events run inside the
// coordinator closure, so deduped imports emit them exactly once, and the
// shared download task exclusively owns its row's terminal event. A closed
// workspace suppresses events, matching the pulse emitters.
func (a *App) emitImportDownloadFinished(componentID string, requestID string, err error) {
	message := envsetup.ProgressMessage{
		ComponentID: componentID,
		Finished:    true,
		RequestID:   requestID,
	}
	if err != nil {
		message.Error = err.Error()
	}
	a.emitImportProgressMessage(message)
}

func (a *App) emitImportProgressMessage(message envsetup.ProgressMessage) {
	if a == nil || a.ctx == nil || strings.TrimSpace(message.ComponentID) == "" {
		return
	}
	if session := a.workspaceSnapshot().session; session != nil && session.isClosed() {
		return
	}
	wailsruntime.EventsEmit(a.ctx, "download_progress", message)
}
