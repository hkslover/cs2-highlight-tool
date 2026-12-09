import { onBeforeUnmount, onMounted, reactive } from "vue";
import { backend } from "@/shared/backend";
import type { ProgressMessage } from "@/shared/types";
import { EventsOn } from "../../../../wailsjs/runtime/runtime";
import {
  clearMatchListCache,
  createMatchImportCore,
  createMatchImportState,
  createMatchListCache,
} from "./matchImportCore";

const sharedMatchListCache = createMatchListCache();

export function resetMatchesListCacheForWorkspace() {
  clearMatchListCache(sharedMatchListCache);
}

export function useMatchesImport(onImported: (paths: string[]) => void) {
  const state = reactive(createMatchImportState());
  const core = createMatchImportCore(
    state,
    {
      list: backend.ListMatches,
      importMatch: backend.ImportMatch,
      onImported,
    },
    sharedMatchListCache,
  );
  let off: (() => void) | undefined;
  onMounted(() => {
    off = EventsOn("download_progress", (progress: ProgressMessage) => core.onProgress(progress));
    void core.ensureLoaded();
  });
  onBeforeUnmount(() => {
    core.dispose();
    off?.();
  });

  return {
    state,
    loadPage: core.loadPage,
    refresh: core.refresh,
    importMatch: core.importMatch,
  };
}
