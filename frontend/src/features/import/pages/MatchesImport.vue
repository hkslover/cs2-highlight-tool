<template>
  <div class="sub-page">
    <n-card
      :bordered="true"
      class="sub-card"
      content-style="height: 100%; display: flex; flex-direction: column; padding: 0;"
      content-class="matches-sub-card-content"
    >
      <div class="panel-head">
        <div class="panel-head-row">
          <n-space align="center" :size="8" class="panel-head-left">
            <n-button
              quaternary
              circle
              size="small"
              :title="t('common.back')"
              :aria-label="t('common.back')"
              @click="$router.push({ name: 'import-actions' })"
            >
              <template #icon>
                <n-icon size="16"><BackIcon /></n-icon>
              </template>
            </n-button>
            <span class="panel-title">{{ t("main.import.btn_matches") }}</span>
            <span v-if="state.total > 0" class="total-count">
              {{ t("main.import.matches_total_badge", { total: state.total }) }}
            </span>
          </n-space>
          <div class="header-actions">
            <n-button size="small" :loading="state.loading" @click="refresh">
              {{ t("main.import.matches_refresh") }}
            </n-button>
          </div>
        </div>
      </div>

      <div class="matches-body">
        <div v-if="state.listError || state.importError || state.importedCount" class="alerts-stack">
          <n-alert v-if="state.listError" type="error" :show-icon="false" class="compact-alert">
            {{ t("main.import.matches_load_failed", { error: state.listError }) }}
          </n-alert>
          <n-alert v-if="state.importError" type="error" :show-icon="false" class="compact-alert">
            {{ t("main.import.matches_import_failed", { error: state.importError }) }}
          </n-alert>
          <n-alert v-if="state.importedCount" type="success" :show-icon="false" class="compact-alert">
            {{ t("main.import.matches_success", { count: state.importedCount }) }}
          </n-alert>
        </div>

        <div class="match-list" :class="{ 'is-loading': state.loading && state.rows.length > 0 }" :aria-busy="state.loading">
          <div v-if="state.loading && !state.rows.length" class="empty-state">
            <n-spin size="small" />
            <span>{{ t("main.import.matches_loading") }}</span>
          </div>
          <div v-else-if="!state.rows.length && !state.listError" class="empty-state">
            <span>{{ t("main.import.matches_empty") }}</span>
          </div>
          <div v-else class="date-groups">
            <section v-for="group in dateGroups" :key="group.key" class="date-group">
              <header class="date-header">
                <span class="date-label" :class="{ 'is-today': group.kind === 'today' }">
                  {{ formatDateGroupLabel(group) }}
                </span>
                <span class="date-line" aria-hidden="true" />
                <span class="date-count">
                  {{ t("main.import.matches_group_count", { count: group.rows.length }) }}
                </span>
              </header>

              <div class="match-cards">
                <article
                  v-for="row in group.rows"
                  :key="row.match_id"
                  class="match-card"
                  :class="cardClasses(row)"
                >
                  <div class="time-rail" :title="formatMatchTime(row)">
                    <span class="time-clock">{{ formatMatchClock(row) }}</span>
                  </div>

                  <div class="fixture-stage">
                    <div class="scoreboard">
                      <span
                        class="team-name team-left"
                        :class="sideClass(row, 'team1')"
                        :title="row.team1"
                      >{{ row.team1 }}</span>

                      <div class="score-box" :aria-label="row.score || 'VS'">
                        <template v-if="parsedScore(row)">
                          <span class="score-num" :class="sideClass(row, 'team1')">{{ parsedScore(row)?.left }}</span>
                          <span class="score-colon">:</span>
                          <span class="score-num" :class="sideClass(row, 'team2')">{{ parsedScore(row)?.right }}</span>
                        </template>
                        <span v-else class="score-fallback">{{ row.score || "VS" }}</span>
                      </div>

                      <span
                        class="team-name team-right"
                        :class="sideClass(row, 'team2')"
                        :title="row.team2"
                      >{{ row.team2 }}</span>
                    </div>

                    <div class="fixture-meta">
                      <span class="inline-clock" :title="formatMatchTime(row)">
                        {{ formatMatchClock(row) }}
                      </span>
                      <span class="event-text" :title="row.event">{{ row.event || "—" }}</span>
                      <span v-if="row.winner && !winnerSide(row)" class="winner-fallback">
                        {{ t("main.import.matches_winner", { winner: row.winner }) }}
                      </span>
                      <button
                        v-if="row.url"
                        type="button"
                        class="hltv-link"
                        :title="t('main.import.matches_open')"
                        @click="openMatch(row)"
                      >
                        <span>{{ t("main.import.matches_open") }}</span>
                        <span aria-hidden="true">↗</span>
                      </button>
                    </div>
                  </div>

                  <div class="match-action">
                    <button
                      type="button"
                      class="import-btn"
                      :class="importButtonClasses(row)"
                      :disabled="state.importingID !== null || !row.demo_link"
                      @click="importMatch(row)"
                    >
                      <span
                        v-if="isImportingRow(row)"
                        class="import-btn-fill"
                        :class="importFillClasses()"
                        :style="importFillStyle()"
                        aria-hidden="true"
                      />
                      <span class="import-btn-content">
                        <span v-if="isImportingRow(row)" class="btn-spinner" aria-hidden="true" />
                        <span class="btn-label">{{ actionLabel(row) }}</span>
                      </span>
                    </button>
                  </div>
                </article>
              </div>
            </section>
          </div>
        </div>
      </div>

      <footer class="pagination-bar">
        <n-button
          size="small"
          quaternary
          :disabled="state.loading || state.page <= 1"
          @click="previousPage"
        >
          {{ t("main.import.matches_previous") }}
        </n-button>
        <span class="page-summary">{{ pageSummary }}</span>
        <n-button
          size="small"
          quaternary
          :disabled="state.loading || !state.hasNext"
          @click="nextPage"
        >
          {{ t("main.import.matches_next") }}
        </n-button>
      </footer>
    </n-card>
  </div>
</template>

<script setup lang="ts">
import { computed, h } from "vue";
import { useMessage } from "naive-ui";
import { backend } from "@/shared/backend";
import { t } from "@/shared/i18n";
import type { MatchItem } from "@/shared/types";
import {
  formatMatchClock,
  formatMatchTime,
  groupMatchesByDate,
  parseMatchScore,
  resolveMatchWinnerSide,
  type MatchDateGroup,
} from "../composables/matchImportCore";
import { useMatchesImport } from "../composables/useMatchesImport";

const emit = defineEmits<{ (e: "demos-selected", paths: string[]): void }>();
const { state, loadPage, refresh, importMatch } = useMatchesImport((paths: string[]) =>
  emit("demos-selected", paths),
);
const message = useMessage();

const dateGroups = computed<MatchDateGroup[]>(() => groupMatchesByDate(state.rows));

const pageSummary = computed(() =>
  state.totalPages > 0
    ? t("main.import.matches_page_short", {
        page: state.page,
        totalPages: state.totalPages,
      })
    : t("main.import.matches_page_only", { page: state.page }),
);

function formatDateGroupLabel(group: MatchDateGroup): string {
  if (group.kind === "today") {
    return `${t("main.import.matches_date_today")} · ${group.shortDate}`;
  }
  if (group.kind === "yesterday") {
    return `${t("main.import.matches_date_yesterday")} · ${group.shortDate}`;
  }
  return group.key === "unknown" ? "—" : group.key;
}

function previousPage() {
  void loadPage(state.page - 1);
}

function nextPage() {
  void loadPage(state.page + 1);
}

function parsedScore(row: MatchItem) {
  return parseMatchScore(row.score);
}

function winnerSide(row: MatchItem) {
  return resolveMatchWinnerSide(row);
}

function sideClass(row: MatchItem, side: "team1" | "team2") {
  const winner = winnerSide(row);
  if (!winner) return "";
  return winner === side ? "is-winner" : "is-loser";
}

function isImportingRow(row: MatchItem): boolean {
  return state.importingID === row.match_id;
}

function cardClasses(row: MatchItem) {
  return {
    "is-importing": isImportingRow(row),
    "is-extracting": isImportingRow(row) && state.importStage === "extracting",
  };
}

function importButtonClasses(row: MatchItem) {
  const importingThis = isImportingRow(row);
  return {
    "is-unavailable": !row.demo_link,
    "is-active": importingThis,
    "is-extracting": importingThis && state.importStage === "extracting",
    "is-other-busy": !importingThis && state.importingID !== null && !!row.demo_link,
  };
}

function importFillClasses() {
  const determinate = state.importStage === "downloading" && state.percent !== null;
  return {
    "is-determinate": determinate,
    "is-indeterminate": !determinate,
    "is-extracting": state.importStage === "extracting",
  };
}

function importFillStyle(): Record<string, string> | undefined {
  if (state.importStage === "downloading" && state.percent !== null) {
    return { width: `${Math.max(4, state.percent)}%` };
  }
  return undefined;
}

function actionLabel(row: MatchItem): string {
  if (!row.demo_link) return t("main.import.matches_unavailable");
  if (!isImportingRow(row)) return t("main.import.matches_import");
  switch (state.importStage) {
    case "resolving":
      return t("main.import.matches_stage_resolving");
    case "downloading":
      return state.percent !== null
        ? t("main.import.matches_stage_downloading_percent", { percent: state.percent })
        : t("main.import.matches_stage_downloading");
    case "extracting":
      return t("main.import.matches_stage_extracting");
    default:
      return t("main.import.matches_stage_preparing");
  }
}

async function openMatch(row: MatchItem) {
  try {
    await backend.OpenExternalURL(row.url);
  } catch (error: unknown) {
    message.error(error instanceof Error ? error.message : String(error));
  }
}

const BackIcon = {
  render: () =>
    h(
      "svg",
      {
        xmlns: "http://www.w3.org/2000/svg",
        viewBox: "0 0 24 24",
        fill: "none",
        stroke: "currentColor",
        "stroke-width": "2",
        "stroke-linecap": "round",
        "stroke-linejoin": "round",
      },
      [h("polyline", { points: "15 18 9 12 15 6" })],
    ),
};
</script>

<style scoped>
.sub-page {
  height: 100%;
}

.sub-card {
  height: 100%;
  background: #181b19;
  display: flex;
  flex-direction: column;
}

.sub-card :deep(.matches-sub-card-content) {
  flex: 1;
  min-height: 0;
  overflow: hidden;
}

.panel-head {
  flex-shrink: 0;
  min-height: 34px;
  padding: 6px 10px;
  border-bottom: 1px solid #303732;
}

.panel-head-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  width: 100%;
  gap: 10px;
}

.panel-head-left {
  min-width: 0;
}

.panel-title {
  font-size: 13px;
  font-weight: 600;
}

.total-count {
  font-size: 12px;
  color: #7c8a81;
  font-variant-numeric: tabular-nums;
}

.header-actions {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.matches-body {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 8px;
  padding: 8px 10px;
  overflow: hidden;
  container-type: inline-size;
}

.alerts-stack {
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.compact-alert {
  font-size: 12px;
}

.match-list {
  flex: 1;
  min-height: 0;
  overflow-y: auto;
  padding-right: 2px;
  transition: opacity 0.16s ease;
}

.match-list.is-loading {
  opacity: 0.55;
  pointer-events: none;
}

.date-groups {
  display: flex;
  flex-direction: column;
  gap: 12px;
  padding-bottom: 2px;
}

.date-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.date-header {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 2px 2px 0;
}

.date-label {
  font-size: 12px;
  font-weight: 600;
  color: #8c9a91;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.date-label.is-today {
  color: #54d694;
}

.date-line {
  flex: 1;
  height: 1px;
  background: #272f2a;
}

.date-count {
  font-size: 11px;
  color: #6d7b72;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.match-cards {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.match-card {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 10px 12px;
  border-radius: 8px;
  border: 1px solid #2a322d;
  background: #1b1f1d;
  transition: border-color 0.15s ease, background-color 0.15s ease;
}

.match-card:hover {
  border-color: #3a463f;
  background: #1e2320;
}

.match-card.is-importing {
  border-color: rgba(47, 181, 114, 0.55);
}

.match-card.is-extracting {
  border-color: rgba(229, 169, 60, 0.55);
}

.time-rail {
  flex: 0 0 auto;
  min-width: 52px;
  padding-right: 12px;
  border-right: 1px solid #29312c;
  display: flex;
  align-items: center;
  justify-content: center;
}

.time-clock {
  font-size: 13px;
  font-weight: 600;
  color: #8f9e95;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
  line-height: 1;
}

.fixture-stage {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.scoreboard {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  align-items: center;
  gap: 10px;
  min-width: 0;
}

.team-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
  font-weight: 600;
  line-height: 1.25;
  color: #dfe7e1;
}

.team-left {
  text-align: right;
}

.team-right {
  text-align: left;
}

.team-name.is-winner {
  color: #f3f7f4;
  font-weight: 700;
}

.team-name.is-loser {
  color: #7d8b82;
  font-weight: 500;
}

.score-box {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  min-width: 58px;
  height: 26px;
  padding: 0 10px;
  border-radius: 6px;
  background: #131715;
  border: 1px solid #28312c;
  font-variant-numeric: tabular-nums;
}

.score-num {
  font-size: 15px;
  font-weight: 700;
  line-height: 1;
  color: #e4ede7;
}

.score-num.is-winner {
  color: #46d98e;
}

.score-num.is-loser {
  color: #738178;
}

.score-colon {
  font-size: 12px;
  font-weight: 600;
  color: #4b5850;
  line-height: 1;
}

.score-fallback {
  font-size: 12.5px;
  font-weight: 600;
  color: #93a198;
  white-space: nowrap;
}

.fixture-meta {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  min-width: 0;
  font-size: 11.5px;
  color: #7f8d84;
}

.inline-clock {
  display: none;
  flex-shrink: 0;
  font-weight: 600;
  color: #8f9e95;
  font-variant-numeric: tabular-nums;
  white-space: nowrap;
}

.event-text {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.winner-fallback {
  flex-shrink: 0;
  color: #6bc694;
}

.hltv-link {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 2px;
  padding: 0 4px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: #7e9286;
  font-size: 11.5px;
  font-family: inherit;
  cursor: pointer;
  white-space: nowrap;
  transition: color 0.15s ease, background-color 0.15s ease;
}

.hltv-link:hover {
  color: #55d996;
  background: rgba(47, 181, 114, 0.1);
}

.match-action {
  flex: 0 0 112px;
  display: flex;
  align-items: center;
}

.import-btn {
  position: relative;
  width: 100%;
  height: 30px;
  padding: 0 10px;
  border-radius: 6px;
  border: 1px solid rgba(47, 181, 114, 0.35);
  background: rgba(47, 181, 114, 0.1);
  color: #5fdc9b;
  font-family: inherit;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  overflow: hidden;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  transition:
    background-color 0.15s ease,
    border-color 0.15s ease,
    color 0.15s ease,
    opacity 0.15s ease;
}

.match-card:hover .import-btn:not(:disabled) {
  background: rgba(47, 181, 114, 0.16);
  border-color: rgba(47, 181, 114, 0.52);
  color: #78e9ae;
}

.import-btn:hover:not(:disabled) {
  background: #2fb572 !important;
  border-color: #2fb572 !important;
  color: #0e1712 !important;
}

.import-btn:active:not(:disabled) {
  background: #25985e !important;
  border-color: #25985e !important;
}

.import-btn:focus-visible {
  outline: 2px solid #2fb572;
  outline-offset: 1px;
}

.import-btn.is-unavailable {
  border-color: #2a312d;
  background: rgba(255, 255, 255, 0.03);
  color: #66736b;
  cursor: not-allowed;
}

.import-btn.is-other-busy {
  opacity: 0.42;
  cursor: not-allowed;
}

.import-btn.is-active {
  cursor: default;
  background: #131815;
  border-color: rgba(47, 181, 114, 0.58);
  color: #edf3ef;
}

.import-btn.is-active.is-extracting {
  border-color: rgba(229, 169, 60, 0.58);
  color: #f3cf7c;
}

.import-btn-fill {
  position: absolute;
  top: 0;
  bottom: 0;
  left: 0;
  pointer-events: none;
}

.import-btn-fill.is-determinate {
  background: rgba(47, 181, 114, 0.36);
  border-right: 1px solid rgba(94, 240, 165, 0.65);
  transition: width 0.2s ease-out;
}

.import-btn-fill.is-indeterminate {
  width: 46%;
  background: linear-gradient(
    90deg,
    transparent 0%,
    rgba(47, 181, 114, 0.32) 50%,
    transparent 100%
  );
  animation: btn-fill-sweep 1.3s ease-in-out infinite;
}

.import-btn-fill.is-indeterminate.is-extracting {
  background: linear-gradient(
    90deg,
    transparent 0%,
    rgba(229, 169, 60, 0.32) 50%,
    transparent 100%
  );
}

@keyframes btn-fill-sweep {
  0% {
    transform: translateX(-120%);
  }
  100% {
    transform: translateX(240%);
  }
}

.import-btn-content {
  position: relative;
  z-index: 1;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 5px;
  min-width: 0;
  font-variant-numeric: tabular-nums;
}

.btn-label {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.btn-spinner {
  flex: 0 0 11px;
  width: 11px;
  height: 11px;
  border-radius: 50%;
  border: 1.8px solid currentColor;
  border-right-color: transparent;
  animation: btn-spin 0.75s linear infinite;
}

@keyframes btn-spin {
  to {
    transform: rotate(360deg);
  }
}

.empty-state {
  height: 100%;
  min-height: 160px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 8px;
  font-size: 12.5px;
  color: #8f9d94;
}

.pagination-bar {
  flex-shrink: 0;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 10px;
  border-top: 1px solid #2b332e;
  background: rgba(14, 17, 16, 0.35);
}

.page-summary {
  font-size: 12px;
  color: #8f9d94;
  font-variant-numeric: tabular-nums;
}

@container (max-width: 500px) {
  .time-rail {
    display: none;
  }

  .inline-clock {
    display: inline;
  }

  .match-card {
    gap: 10px;
    padding: 9px 10px;
  }

  .team-name {
    font-size: 13.5px;
  }

  .match-action {
    flex: 0 0 104px;
  }
}

@container (max-width: 400px) {
  .match-card {
    flex-direction: column;
    align-items: stretch;
  }

  .match-action {
    flex: 0 0 auto;
  }
}
</style>
