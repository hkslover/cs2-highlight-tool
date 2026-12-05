import { onBeforeUnmount, onMounted, reactive } from "vue";
import { backend } from "@/shared/backend";
import type { ProgressMessage } from "@/shared/types";
import { EventsOn } from "../../../../wailsjs/runtime/runtime";
import { createMatchImportCore, createMatchImportState } from "./matchImportCore";

export function useMatchesImport(onImported: (paths: string[]) => void) {
  const state = reactive(createMatchImportState());
  const core = createMatchImportCore(state, {
    list: backend.ListMatches,
    importMatch: backend.ImportMatch,
    onImported,
  });
  let off: (() => void) | undefined;
  onMounted(() => {
    off = EventsOn("download_progress", (progress: ProgressMessage) => core.onProgress(progress));
    void core.loadPage();
  });
  onBeforeUnmount(() => {
    core.dispose();
    off?.();
  });
  return { state, loadPage: core.loadPage, importMatch: core.importMatch };
}
