<template>
  <section class="matches-import">
    <header class="page-head">
      <n-button size="small" @click="$router.push({ name: 'import-actions' })">← {{ t("common.back") }}</n-button>
      <strong>{{ t("main.import.btn_matches") }}</strong>
      <n-button size="small" :loading="state.loading" @click="refresh">{{ t("main.import.matches_refresh") }}</n-button>
    </header>
    <p class="hint">{{ t("main.import.matches_hint") }}</p>
    <p v-if="state.importingID !== null" class="hint">{{ t("main.import.matches_leave_hint") }}</p>
    <n-alert v-if="state.listError" type="error" :show-icon="false">
      {{ t("main.import.matches_load_failed", { error: state.listError }) }}
    </n-alert>
    <n-alert v-if="state.importError" type="error" :show-icon="false">
      {{ t("main.import.matches_import_failed", { error: state.importError }) }}
    </n-alert>
    <n-alert v-if="state.importedCount" type="success" :show-icon="false">
      {{ t("main.import.matches_success", { count: state.importedCount }) }}
    </n-alert>
    <div class="match-list" :aria-busy="state.loading">
      <div v-if="state.loading" class="empty"><n-spin size="small" /> {{ t("main.import.matches_loading") }}</div>
      <div v-else-if="!state.rows.length && !state.listError" class="empty">{{ t("main.import.matches_empty") }}</div>
      <article v-for="row in state.rows" v-else :key="row.match_id" class="match-row">
        <div class="match-info">
          <div class="teams"><span>{{ row.team1 }}</span><b class="score">{{ row.score || '—' }}</b><span>{{ row.team2 }}</span></div>
          <div class="event">{{ row.event }}</div>
          <div class="meta">
            <span>{{ formatTime(row) }}</span>
            <span v-if="row.winner">{{ t("main.import.matches_winner", { winner: row.winner }) }}</span>
          </div>
          <n-button text size="tiny" class="match-link" @click="openMatch(row)">{{ t("main.import.matches_open") }} ↗</n-button>
        </div>
        <div class="match-action">
          <n-button
            size="small"
            type="primary"
            :loading="state.importingID === row.match_id"
            :disabled="state.importingID !== null || !row.demo_link"
            @click="importMatch(row)"
          >
            {{ t(!row.demo_link ? "main.import.matches_unavailable" : state.importingID === row.match_id ? "main.import.matches_importing" : "main.import.matches_import") }}
          </n-button>
          <n-progress v-if="state.importingID === row.match_id" type="line" :percentage="state.percent ?? 0" :processing="true" :show-indicator="state.percent !== null" :height="4" />
        </div>
      </article>
    </div>
    <footer class="pagination">
      <n-button size="small" :disabled="state.loading || state.page <= 1" @click="previousPage">{{ t("main.import.matches_previous") }}</n-button>
      <span>{{ t("main.import.matches_page", { page: state.page, total: state.total }) }}</span>
      <n-button size="small" :disabled="state.loading || !state.hasNext" @click="nextPage">{{ t("main.import.matches_next") }}</n-button>
    </footer>
  </section>
</template>

<script setup lang="ts">
import { useMessage } from "naive-ui";
import { backend } from "@/shared/backend";
import { t } from "@/shared/i18n";
import type { MatchItem } from "@/shared/types";
import { useMatchesImport } from "../composables/useMatchesImport";

const emit = defineEmits<{ (e: "demos-selected", paths: string[]): void }>();
const { state, loadPage, importMatch } = useMatchesImport((paths) => emit("demos-selected", paths));
const message = useMessage();

function refresh() { void loadPage(1); }
function previousPage() { void loadPage(state.page - 1); }
function nextPage() { void loadPage(state.page + 1); }

function formatTime(row: MatchItem): string {
  const date = new Date(row.match_time);
  return Number.isFinite(date.getTime()) ? date.toLocaleString() : row.match_date;
}

async function openMatch(row: MatchItem) {
  try { await backend.OpenExternalURL(row.url); }
  catch (error: unknown) { message.error(error instanceof Error ? error.message : String(error)); }
}
</script>

<style scoped>
.matches-import { height: 100%; min-height: 0; display: flex; flex-direction: column; gap: 8px; padding: 10px; box-sizing: border-box; }
.page-head { display: flex; align-items: center; gap: 10px; }
.page-head strong { flex: 1; }
.hint { margin: 0; font-size: 12px; color: #97a49c; }
.match-list { flex: 1; min-height: 0; overflow: auto; }
.match-row { display: flex; align-items: center; gap: 12px; padding: 12px 0; border-bottom: 1px solid #303732; }
.match-info { flex: 1; min-width: 0; overflow-wrap: anywhere; }
.teams { display: flex; align-items: center; flex-wrap: wrap; gap: 8px; font-size: 13px; font-weight: 600; }
.score { color: #63d6a0; white-space: nowrap; }
.event { margin-top: 5px; font-size: 12px; }
.meta { display: flex; flex-wrap: wrap; gap: 4px 10px; margin-top: 4px; font-size: 11px; color: #97a49c; }
.match-link { margin-top: 5px; }
.match-action { flex: 0 0 130px; display: flex; flex-direction: column; gap: 8px; }
.empty { display: flex; align-items: center; justify-content: center; gap: 8px; padding: 24px; color: #97a49c; }
.pagination { display: flex; justify-content: space-between; align-items: center; gap: 6px; font-size: 11px; color: #97a49c; }
</style>
