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
          <div v-else class="match-cards">
            <article
              v-for="row in state.rows"
              :key="row.match_id"
              class="match-card"
              :class="{ 'is-importing': state.importingID === row.match_id }"
            >
              <div class="card-top">
                <div class="event-group" :title="row.event">
                  <span class="event-dot" aria-hidden="true" />
                  <span class="event-name">{{ row.event || "—" }}</span>
                </div>
                <div class="top-meta">
                  <span class="match-time">{{ formatMatchTime(row) }}</span>
                  <button
                    v-if="row.url"
                    type="button"
                    class="hltv-link"
                    :title="t('main.import.matches_open')"
                    @click="openMatch(row)"
                  >
                    <span>{{ t("main.import.matches_open") }}</span>
                    <n-icon size="12"><ExternalLinkIcon /></n-icon>
                  </button>
                </div>
              </div>

              <div class="card-main">
                <div class="scoreboard">
                  <div
                    class="team team-left"
                    :class="teamClass(row, 'team1')"
                    :title="row.team1"
                  >
                    <span class="team-name">{{ row.team1 }}</span>
                    <span
                      v-if="winnerSide(row) === 'team1'"
                      class="winner-pip"
                      aria-hidden="true"
                    />
                  </div>

                  <div class="score-pill" :aria-label="row.score || 'VS'">
                    <template v-if="parsedScore(row)">
                      <span
                        class="score-num"
                        :class="scoreClass(row, 'team1')"
                      >{{ parsedScore(row)?.left }}</span>
                      <span class="score-sep">:</span>
                      <span
                        class="score-num"
                        :class="scoreClass(row, 'team2')"
                      >{{ parsedScore(row)?.right }}</span>
                    </template>
                    <span v-else class="score-fallback">{{ row.score || "VS" }}</span>
                  </div>

                  <div
                    class="team team-right"
                    :class="teamClass(row, 'team2')"
                    :title="row.team2"
                  >
                    <span
                      v-if="winnerSide(row) === 'team2'"
                      class="winner-pip"
                      aria-hidden="true"
                    />
                    <span class="team-name">{{ row.team2 }}</span>
                  </div>
                </div>

                <div class="match-action">
                  <n-button
                    size="small"
                    :type="row.demo_link ? 'primary' : 'default'"
                    :secondary="state.importingID === row.match_id || !row.demo_link"
                    class="action-btn"
                    :loading="state.importingID === row.match_id"
                    :disabled="state.importingID !== null || !row.demo_link"
                    @click="importMatch(row)"
                  >
                    {{ actionLabel(row) }}
                  </n-button>
                  <div v-if="state.importingID === row.match_id" class="progress-wrap">
                    <n-progress
                      v-if="state.importStage === 'downloading' && state.percent !== null"
                      type="line"
                      :percentage="state.percent"
                      :processing="true"
                      :show-indicator="false"
                      :height="3"
                    />
                    <div
                      v-else
                      class="indeterminate-bar"
                      :class="{ 'is-extracting': state.importStage === 'extracting' }"
                    />
                  </div>
                </div>
              </div>

              <div v-if="row.winner && !winnerSide(row)" class="winner-fallback">
                {{ t("main.import.matches_winner", { winner: row.winner }) }}
              </div>
            </article>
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
  formatMatchTime,
  parseMatchScore,
  resolveMatchWinnerSide,
} from "../composables/matchImportCore";
import { useMatchesImport } from "../composables/useMatchesImport";

const emit = defineEmits<{ (e: "demos-selected", paths: string[]): void }>();
const { state, loadPage, refresh, importMatch } = useMatchesImport((paths: string[]) =>
  emit("demos-selected", paths),
);
const message = useMessage();

const pageSummary = computed(() =>
  state.totalPages > 0
    ? t("main.import.matches_page_with_total", {
        page: state.page,
        totalPages: state.totalPages,
        total: state.total,
      })
    : t("main.import.matches_page", { page: state.page, total: state.total }),
);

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

function teamClass(row: MatchItem, side: "team1" | "team2") {
  const winner = winnerSide(row);
  if (!winner) return "";
  return winner === side ? "is-winner" : "is-loser";
}

function scoreClass(row: MatchItem, side: "team1" | "team2") {
  const winner = winnerSide(row);
  if (!winner) return "";
  return winner === side ? "is-winner" : "is-loser";
}

function actionLabel(row: MatchItem): string {
  if (!row.demo_link) return t("main.import.matches_unavailable");
  if (state.importingID !== row.match_id) return t("main.import.matches_import");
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

const ExternalLinkIcon = {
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
      [
        h("path", { d: "M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6" }),
        h("polyline", { points: "15 3 21 3 21 9" }),
        h("line", { x1: "10", y1: "14", x2: "21", y2: "3" }),
      ],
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

.match-cards {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.match-card {
  display: flex;
  flex-direction: column;
  gap: 10px;
  padding: 10px 13px 11px;
  border-radius: 10px;
  border: 1px solid #29322c;
  background: linear-gradient(180deg, #1d221f 0%, #171b18 100%);
  transition: border-color 0.18s ease, background-color 0.18s ease, box-shadow 0.18s ease;
}

.match-card:hover {
  border-color: #3a4940;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.22);
}

.match-card.is-importing {
  border-color: rgba(47, 181, 114, 0.58);
  background: linear-gradient(180deg, rgba(47, 181, 114, 0.08) 0%, #171b18 100%);
}

.card-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  min-width: 0;
  padding-bottom: 7px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.05);
}

.event-group {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  flex: 1;
}

.event-dot {
  flex: 0 0 6px;
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #2fb572;
  opacity: 0.85;
}

.event-name {
  font-size: 12px;
  font-weight: 500;
  color: #b7c4bb;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.top-meta {
  flex-shrink: 0;
  display: inline-flex;
  align-items: center;
  gap: 10px;
}

.match-time {
  font-size: 11.5px;
  color: #839188;
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.02em;
  white-space: nowrap;
}

.hltv-link {
  display: inline-flex;
  align-items: center;
  gap: 3px;
  padding: 1px 6px;
  border: 1px solid transparent;
  border-radius: 5px;
  background: transparent;
  color: #86998d;
  font-size: 11.5px;
  font-family: inherit;
  cursor: pointer;
  white-space: nowrap;
  transition: color 0.15s ease, background-color 0.15s ease, border-color 0.15s ease;
}

.hltv-link:hover {
  color: #5ee09e;
  background: rgba(47, 181, 114, 0.1);
  border-color: rgba(47, 181, 114, 0.25);
}

.card-main {
  display: flex;
  align-items: center;
  gap: 14px;
  min-width: 0;
}

.scoreboard {
  flex: 1;
  min-width: 0;
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto minmax(0, 1fr);
  align-items: center;
  gap: 12px;
}

.team {
  display: flex;
  align-items: center;
  gap: 7px;
  min-width: 0;
  font-size: 14.5px;
  font-weight: 600;
  line-height: 1.25;
  color: #dfe7e1;
}

.team-left {
  justify-content: flex-end;
  text-align: right;
}

.team-right {
  justify-content: flex-start;
  text-align: left;
}

.team.is-winner {
  color: #f4f8f5;
  font-weight: 700;
}

.team.is-loser {
  color: #849289;
  font-weight: 500;
}

.team-name {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.winner-pip {
  flex: 0 0 5px;
  width: 5px;
  height: 5px;
  border-radius: 50%;
  background: #38d387;
  box-shadow: 0 0 6px rgba(56, 211, 135, 0.6);
}

.score-pill {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-width: 68px;
  padding: 4px 12px;
  border-radius: 8px;
  background: #111513;
  border: 1px solid #29332d;
  font-variant-numeric: tabular-nums;
  line-height: 1.2;
}

.score-num {
  font-size: 16px;
  font-weight: 700;
  color: #e6eee8;
}

.score-num.is-winner {
  color: #46df93;
}

.score-num.is-loser {
  color: #7c8a81;
}

.score-sep {
  font-size: 13px;
  font-weight: 600;
  color: #4a574f;
}

.score-fallback {
  font-size: 13px;
  font-weight: 600;
  color: #97a49c;
  white-space: nowrap;
}

.match-action {
  flex: 0 0 128px;
  display: flex;
  flex-direction: column;
  gap: 5px;
}

.action-btn {
  width: 100%;
  font-variant-numeric: tabular-nums;
}

.progress-wrap {
  width: 100%;
  height: 3px;
}

.indeterminate-bar {
  position: relative;
  width: 100%;
  height: 3px;
  border-radius: 999px;
  background: rgba(47, 181, 114, 0.16);
  overflow: hidden;
}

.indeterminate-bar::after {
  content: "";
  position: absolute;
  inset: 0;
  width: 42%;
  border-radius: 999px;
  background: #2fb572;
  animation: match-indeterminate 1.2s ease-in-out infinite;
}

.indeterminate-bar.is-extracting {
  background: rgba(229, 169, 60, 0.18);
}

.indeterminate-bar.is-extracting::after {
  background: #e5a93c;
}

@keyframes match-indeterminate {
  0% {
    transform: translateX(-110%);
  }
  100% {
    transform: translateX(260%);
  }
}

.winner-fallback {
  font-size: 11px;
  color: #88968d;
}

.empty-state {
  height: 100%;
  min-height: 140px;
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
  color: #8e9c93;
  font-variant-numeric: tabular-nums;
}

@container (max-width: 470px) {
  .card-top {
    flex-direction: column;
    align-items: flex-start;
    gap: 4px;
  }

  .card-main {
    flex-direction: column;
    align-items: stretch;
    gap: 10px;
  }

  .match-action {
    flex: 0 0 auto;
  }
}
</style>
