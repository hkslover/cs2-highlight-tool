import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { useMessage } from "naive-ui";
import { t } from "@/shared/i18n";
import { backend } from "@/shared/backend";
import {
  EDIT_EXPORT_PLATFORMS,
  EDIT_VERTICAL_FIT_MODES,
  findExportPresetMeta,
  getVariantsForPlatform,
  initEditDomain,
  isExceedingRecommendedDuration,
  isVerticalExportPreset as isVerticalPresetMeta,
  useEditDomain,
  type EditExportPlatform,
  type EditExportPresetId,
  type EditTransitionMode,
  type EditVerticalFitMode,
} from "@/domains/edit";

export function useEditPage() {
  const message = useMessage();
  const mounted = ref(false);
  try {
    // The app shell may initialize this earlier; this idempotent fallback
    // keeps the edit route usable while that integration is being adopted.
    initEditDomain();
  } catch {
    // Export can still use the backend while the Wails event bridge starts.
  }
  const domain = useEditDomain();

  onMounted(() => {
    mounted.value = true;
  });
  onBeforeUnmount(() => {
    mounted.value = false;
  });

  const composeProgressLabel = computed(() => {
    const step = String(domain.composeProgress.value.current_step || "").trim();
    return step || t("main.edit.exporting");
  });
  const exportError = computed(() => {
    const error = String(domain.exportError.value || "");
    return error ? t("main.edit.export_failed", { error }) : "";
  });

  const transitionDurationOptions = [
    { label: "0.3s", value: 0.3 },
    { label: "0.5s", value: 0.5 },
    { label: "1.0s", value: 1.0 },
  ];

  function handleTransitionModeChange(value: string | number) {
    const mode: EditTransitionMode = String(value) === "fade" ? "fade" : "none";
    domain.setTransitionMode(mode);
  }

  function handleTransitionDurationChange(value: string | number | null) {
    const next = Number(value);
    if (!Number.isFinite(next) || next <= 0) return;
    domain.setTransitionDuration(next);
  }

  function handleOpponentFastEditChange(value: boolean) {
    domain.setOpponentFastEditEnabled(value);
  }

  const exportPlatformOptions = computed(() =>
    EDIT_EXPORT_PLATFORMS.map((platform) => ({
      label: t(`main.edit.export_platform_${platform.id}`),
      value: platform.id,
    })),
  );
  const exportVariantOptions = computed(() =>
    getVariantsForPlatform(domain.exportPlatform.value).map((meta) => ({
      label: t(meta.labelKey),
      value: meta.id,
    })),
  );
  const verticalFitOptions = computed(() =>
    EDIT_VERTICAL_FIT_MODES.map((mode) => ({
      label: t(`main.edit.vertical_fit_${mode}`),
      value: mode,
    })),
  );
  const isVerticalExportPreset = computed(() =>
    isVerticalPresetMeta(domain.exportPresetId.value),
  );
  const exportPresetSummary = computed(() => {
    const meta = findExportPresetMeta(domain.exportPresetId.value);
    if (!meta) return "";
    return t("main.edit.export_preset_summary", {
      width: meta.width,
      height: meta.height,
      fps: meta.fps,
      codec: meta.codecLabel,
      maxBitrate: meta.maxBitrateMbps,
      audioBitrate: meta.audioBitrateKbps,
    });
  });
  const exportPresetWarning = computed(() => {
    if (
      !isExceedingRecommendedDuration(
        domain.exportPresetId.value,
        domain.totalDuration.value,
      )
    ) {
      return "";
    }
    return t("main.edit.export_preset_shorts_duration_warning", {
      // Ceil so a 180.1–180.4s sequence never reads as "180 seconds exceeds
      // 3 minutes"; the warning only fires past the 180s limit.
      seconds: Math.ceil(domain.totalDuration.value),
    });
  });
  const exportPresetHint = computed(() => {
    if (!isVerticalExportPreset.value) return "";
    if (domain.verticalFitMode.value !== "center_crop") return "";
    return t("main.edit.vertical_fit_center_crop_hint");
  });

  function handleExportPlatformChange(value: string | number | null) {
    const platform = EDIT_EXPORT_PLATFORMS.find(
      (item) => item.id === String(value ?? ""),
    );
    if (!platform) return;
    domain.setExportPlatform(platform.id as EditExportPlatform);
  }

  function handleExportPresetChange(value: string | number | null) {
    const presetId = String(value ?? "");
    if (presetId === "default") {
      domain.setExportPresetId("default");
      return;
    }
    const meta = findExportPresetMeta(presetId);
    if (!meta) return;
    domain.setExportPresetId(meta.id as EditExportPresetId);
  }

  function handleVerticalFitChange(value: string | number | null) {
    const mode = EDIT_VERTICAL_FIT_MODES.find(
      (item) => item === String(value ?? ""),
    );
    if (!mode) return;
    domain.setVerticalFitMode(mode as EditVerticalFitMode);
  }

  function exportSequence() {
    // The promise is owned by the domain. A route change cannot cancel its
    // backend continuation or make completion depend on this component.
    return domain.exportSequence().then((result) => {
      if (result && mounted.value) {
        message.success(t("main.edit.export_success", { path: basename(result) }));
      }
      return result;
    });
  }

  async function openExportedClipFolder() {
    const target = String(domain.exportPath.value || "").trim();
    if (!target) return;
    try {
      await backend.OpenProducedClipInFolder(target);
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : String(err);
      message.error(msg);
    }
  }

  return {
    sequenceItems: domain.sequenceItems,
    exporting: domain.exporting,
    exportError,
    exportPath: domain.exportPath,
    transitionMode: domain.transitionMode,
    transitionDuration: domain.transitionDuration,
    opponentFastEditEnabled: domain.opponentFastEditEnabled,
    exportPlatform: domain.exportPlatform,
    exportPresetId: domain.exportPresetId,
    verticalFitMode: domain.verticalFitMode,
    exportPlatformOptions,
    exportVariantOptions,
    verticalFitOptions,
    isVerticalExportPreset,
    exportPresetSummary,
    exportPresetWarning,
    exportPresetHint,
    handleExportPlatformChange,
    handleExportPresetChange,
    handleVerticalFitChange,
    totalDuration: domain.totalDuration,
    composeProgress: domain.composeProgress,
    composePercent: domain.composePercent,
    composeProgressLabel,
    transitionDurationOptions,
    handleTransitionModeChange,
    handleTransitionDurationChange,
    handleOpponentFastEditChange,
    exportSequence,
    clearExportError: domain.clearExportError,
    openExportedClipFolder,
  };
}

function basename(path: string): string {
  if (!path) return "";
  return path.replaceAll("\\", "/").split("/").pop() || path;
}
