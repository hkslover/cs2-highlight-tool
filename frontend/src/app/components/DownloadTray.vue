<template>
  <n-popover
    v-model:show="panelOpen"
    trigger="click"
    placement="bottom-end"
    :show-arrow="true"
    :disabled="!hasTasks"
  >
    <template #trigger>
      <button
        v-show="hasTasks"
        class="download-btn"
        :class="{ 'has-running': transferringCount > 0 }"
        :title="t('download_tray.entry')"
        :aria-label="t('download_tray.entry')"
      >
        <svg width="14" height="14" viewBox="0 0 24 24" fill="none" aria-hidden="true">
          <path
            d="M12 3.5v10.2m0 0 3.6-3.6M12 13.7l-3.6-3.6M4.5 17.5v1.6a1.4 1.4 0 0 0 1.4 1.4h12.2a1.4 1.4 0 0 0 1.4-1.4v-1.6"
            stroke="currentColor"
            stroke-width="1.5"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
        <span v-if="transferringCount > 0" class="download-badge">{{ transferringCount }}</span>
      </button>
    </template>

    <div class="tray">
      <header class="tray-head">
        <span class="tray-title">{{ t("download_tray.title") }}</span>
        <span class="tray-summary">{{ summaryText }}</span>
      </header>

      <div v-if="!hasTasks" class="tray-empty">
        {{ t("download_tray.empty") }}
      </div>
      <div v-else class="tray-list">
        <article v-for="task in tasks" :key="task.rowId" class="tray-item">
          <div class="tray-row">
            <span class="tray-platform">{{ platformLabel(task.platform) }}</span>
            <span class="tray-name" :title="task.title">{{ task.title }}</span>
            <span class="tray-status" :class="statusClass(task)">{{ statusText(task) }}</span>
          </div>
          <div class="tray-bar">
            <span class="tray-bar-fill" :class="fillClass(task)" :style="fillStyle(task)" />
          </div>
          <p v-if="task.status === 'failed'" class="tray-error">
            {{ task.error || t("download_tray.failed_hint") }}
          </p>
        </article>
      </div>
    </div>
  </n-popover>
</template>

<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { useDownloads, type DownloadPlatform, type DownloadTask } from "@/domains/downloads";
import { useI18n } from "@/shared/i18n";

const { t } = useI18n();
const { tasks, summary, transferringCount, pruneFinishedDownloads } = useDownloads();

const panelOpen = ref(false);
let pruneTimer: ReturnType<typeof setInterval> | undefined;

const hasTasks = computed(() => tasks.value.length > 0);

const summaryText = computed(() => {
  if (summary.value.transferring > 0) {
    return t("download_tray.summary_running", { count: summary.value.transferring });
  }
  if (summary.value.running > 0) {
    // Preparing/extracting/finalizing rows are active work, but none of
    // them is transferring bytes right now.
    return t("download_tray.summary_active", { count: summary.value.running });
  }
  if (summary.value.failed > 0) {
    return t("download_tray.summary_failed", { count: summary.value.failed });
  }
  return t("download_tray.summary_finished");
});

function platformLabel(platform: DownloadPlatform): string {
  switch (platform) {
    case "wanmei":
      return t("download_tray.platform_wanmei");
    case "5e":
      return t("download_tray.platform_5e");
    case "steam":
      return t("download_tray.platform_steam");
    default:
      return t("download_tray.platform_matches");
  }
}

function statusText(task: DownloadTask): string {
  if (task.status === "success") return t("download_tray.status_success");
  if (task.status === "failed") return t("download_tray.status_failed");
  switch (task.stage) {
    case "downloading":
      return task.percent === null
        ? t("download_tray.status_downloading")
        : t("download_tray.status_downloading_percent", { percent: task.percent });
    case "extracting":
      return t("download_tray.status_extracting");
    case "finalizing":
      return t("download_tray.status_finalizing");
    default:
      return t("download_tray.status_preparing");
  }
}

function statusClass(task: DownloadTask): Record<string, boolean> {
  return {
    "is-success": task.status === "success",
    "is-failed": task.status === "failed",
    "is-extracting": task.status === "running" && task.stage === "extracting",
  };
}

function fillClass(task: DownloadTask): Record<string, boolean> {
  const determinate = task.status === "running"
    ? task.percent !== null && task.stage === "downloading"
    : task.status === "success";
  return {
    "is-determinate": determinate,
    "is-indeterminate": task.status === "running" && !determinate,
    "is-success": task.status === "success",
    "is-failed": task.status === "failed",
    "is-extracting": task.status === "running" && task.stage === "extracting",
  };
}

function fillStyle(task: DownloadTask): Record<string, string> | undefined {
  if (task.status === "success") return { width: "100%" };
  if (task.status === "failed") return { width: "100%" };
  if (task.percent === null || task.stage !== "downloading") return undefined;
  return { width: `${Math.max(4, Math.min(100, task.percent))}%` };
}

// The tray disappears with its last task, so a panel left open over an empty
// list would look broken; close it as soon as the list empties.
watch(hasTasks, (value: boolean) => {
  if (!value) panelOpen.value = false;
});

onMounted(() => {
  pruneTimer = setInterval(() => pruneFinishedDownloads(), 1000);
});

onBeforeUnmount(() => {
  if (pruneTimer) clearInterval(pruneTimer);
  pruneTimer = undefined;
});
</script>

<style scoped>
.download-btn {
  position: relative;
  align-items: center;
  background: transparent;
  border: none;
  border-radius: 6px;
  color: #aeb8b0;
  cursor: pointer;
  display: inline-flex;
  height: 26px;
  justify-content: center;
  padding: 0;
  transition: background 0.15s, color 0.15s;
  width: 28px;
}

.download-btn:hover {
  background: rgba(255, 255, 255, 0.08);
  color: #edf1ee;
}

.download-btn:active {
  background: rgba(255, 255, 255, 0.12);
}

.download-btn.has-running {
  color: #5fdc9b;
}

.download-badge {
  position: absolute;
  top: 0;
  right: 1px;
  min-width: 13px;
  height: 13px;
  padding: 0 3px;
  border-radius: 999px;
  border: 1px solid #111312;
  background: #2fb572;
  color: #0b1310;
  font-size: 10px;
  font-weight: 700;
  line-height: 11px;
  text-align: center;
  font-variant-numeric: tabular-nums;
}

.tray {
  width: 336px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.tray-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.tray-title {
  color: #edf1ee;
  font-size: 13px;
  font-weight: 600;
}

.tray-summary {
  color: #8d9890;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
}

.tray-empty {
  padding: 14px 4px;
  color: #8d9890;
  font-size: 12px;
  text-align: center;
}

.tray-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  max-height: 320px;
  overflow-y: auto;
  padding-right: 2px;
}

.tray-item {
  display: flex;
  flex-direction: column;
  gap: 5px;
  padding: 8px 10px;
  border: 1px solid #2a332d;
  border-radius: 8px;
  background: #141715;
}

.tray-row {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
}

.tray-platform {
  flex: 0 0 auto;
  padding: 1px 6px;
  border-radius: 999px;
  border: 1px solid #34403a;
  background: #1b211d;
  color: #9aa8a0;
  font-size: 10.5px;
  line-height: 15px;
  white-space: nowrap;
}

.tray-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: #dfe7e1;
  font-size: 12.5px;
  font-variant-numeric: tabular-nums;
}

.tray-status {
  flex: 0 0 auto;
  color: #8d9890;
  font-size: 11.5px;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.tray-status.is-success {
  color: #5fdc9b;
}

.tray-status.is-failed {
  color: #e07575;
}

.tray-status.is-extracting {
  color: #f0c479;
}

.tray-bar {
  position: relative;
  height: 3px;
  border-radius: 999px;
  background: #232b26;
  overflow: hidden;
}

.tray-bar-fill {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  border-radius: 999px;
  background: #2fb572;
}

.tray-bar-fill.is-determinate {
  transition: width 0.2s ease-out;
}

.tray-bar-fill.is-extracting {
  background: #e5a93c;
}

.tray-bar-fill.is-success {
  background: #2fb572;
}

.tray-bar-fill.is-failed {
  background: #c95d5d;
}

.tray-bar-fill.is-indeterminate {
  width: 40%;
  background: linear-gradient(
    90deg,
    transparent 0%,
    rgba(47, 181, 114, 0.55) 50%,
    transparent 100%
  );
  animation: tray-fill-sweep 1.3s ease-in-out infinite;
}

.tray-bar-fill.is-indeterminate.is-extracting {
  background: linear-gradient(
    90deg,
    transparent 0%,
    rgba(229, 169, 60, 0.55) 50%,
    transparent 100%
  );
}

@keyframes tray-fill-sweep {
  0% {
    transform: translateX(-120%);
  }
  100% {
    transform: translateX(280%);
  }
}

.tray-error {
  margin: 0;
  color: #e07575;
  font-size: 11.5px;
  line-height: 1.45;
  overflow-wrap: anywhere;
}
</style>
