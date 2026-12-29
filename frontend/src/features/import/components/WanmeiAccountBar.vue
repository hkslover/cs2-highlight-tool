<template>
  <div class="account-bar">
    <span class="source" :class="{ ready, expired }">
      {{ t(phoneLogin ? "main.import.wanmei_phone_source" : "main.import.wanmei_client_source") }}
    </span>
    <span class="identity" :class="{ warning: expired }" :title="identity">{{ identity }}</span>
    <div class="account-actions">
      <n-button v-if="phoneLogin" size="small" quaternary :disabled="disabled || busy" @click="logout">
        {{ t("main.import.wanmei_logout") }}
      </n-button>
      <n-button size="small" type="primary" :secondary="ready" :disabled="disabled || busy" @click="open">
        {{ t(expired ? "main.import.wanmei_relogin" : phoneLogin ? "main.import.wanmei_switch" : "main.import.wanmei_phone_source") }}
      </n-button>
    </div>
  </div>
  <n-modal
    :show="visible"
    preset="card"
    style="width: 388px; max-width: 92vw"
    :closable="!busy"
    :mask-closable="false"
    :close-on-esc="!busy"
    :auto-focus="false"
    @after-enter="focusField"
    @update:show="close"
  >
    <template #header>
      <div class="login-title">
        <img :src="wanmeiIcon" alt="" width="26" height="26" />
        {{ t("main.import.wanmei_login_title") }}
      </div>
    </template>
    <form class="login-form" @submit.prevent="login">
      <label>
        {{ t("main.import.wanmei_phone") }}
        <n-input
          ref="phoneInput"
          v-model:value="phone"
          :disabled="busy"
          :maxlength="24"
          :placeholder="t('main.import.wanmei_phone_hint')"
          :input-props="{ inputmode: 'tel', autocomplete: 'off' }"
          @keydown.enter.prevent="phoneEnter"
        />
      </label>
      <div class="code-field">
        <span>{{ t("main.import.wanmei_sms") }}</span>
        <div class="code-row">
          <n-input
            ref="codeInput"
            v-model:value="code"
            :disabled="busy || !sent"
            :maxlength="8"
            :allow-input="digitsOnly"
            :placeholder="t('main.import.wanmei_sms')"
            :input-props="{ inputmode: 'numeric', autocomplete: 'one-time-code', 'aria-label': t('main.import.wanmei_sms') }"
            @update:value="error = ''"
          />
          <n-button attr-type="button" secondary type="primary" :loading="sending"
            :disabled="busy || !number || seconds > 0" @click="send">
            {{ seconds ? t("main.import.wanmei_resend", { seconds }) : t("main.import.wanmei_send") }}
          </n-button>
        </div>
        <div class="feedback" aria-live="polite">
          <span v-if="error" class="warning" role="alert">{{ error }}</span>
          <n-text v-else-if="sending" type="info">{{ t("main.import.wanmei_verify") }}</n-text>
          <n-text v-else-if="sent && !code" type="success">{{ t("main.import.wanmei_sent") }}</n-text>
        </div>
      </div>
      <div class="actions">
        <n-button attr-type="button" :disabled="busy" @click="close">{{ t("main.import.wanmei_cancel") }}</n-button>
        <n-button attr-type="submit" type="primary" :loading="submitting" :disabled="busy || !canLogin">
          {{ t("main.import.wanmei_login") }}
        </n-button>
      </div>
    </form>
  </n-modal>
</template>

<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { useMessage, type InputInst } from "naive-ui";
import wanmeiIcon from "@/assets/images/platforms/wanmei.ico";
import { backend } from "@/shared/backend";
import type { WanmeiMatchListResult } from "@/shared/types";
import { t } from "@/shared/i18n";

const props = defineProps<{
  phoneLogin: boolean;
  result: WanmeiMatchListResult | null;
  loading: boolean;
  disabled: boolean;
  busy: boolean;
}>();
const emit = defineEmits<{
  (e: "changed"): void;
  (e: "update:busy", busy: boolean): void;
}>();
const message = useMessage();
const visible = ref(false);
const phoneInput = ref<InputInst | null>(null);
const codeInput = ref<InputInst | null>(null);
const sending = ref(false);
const submitting = ref(false);
const phone = ref("");
const code = ref("");
const sentTo = ref("");
const seconds = ref(0);
const error = ref("");
let timer: number | undefined;
let disposed = false;

const ready = computed(() => props.result?.status === "ready");
const expired = computed(() => props.result?.status === "phone_expired");
const identity = computed(() => {
  if (expired.value) return t("main.import.wanmei_expired");
  if (props.loading && !props.result) return t("main.import.wanmei_checking");
  if (props.result?.status === "client_not_running") return t("main.import.wanmei_client_off");
  if (props.result?.status === "client_not_logged_in") return t("main.import.wanmei_client_out");
  return [props.result?.nickname, props.result?.steam_id].filter(Boolean).join(" · ")
    || t("main.import.wanmei_read_error");
});
const number = computed(() => {
  const value = phone.value.replace(/[\s()-]/g, "").replace(/^\+86(?=1\d{10}$)/, "").replace(/^\+/, "");
  return /^\d{7,15}$/.test(value) ? value : "";
});
const sent = computed(() => !!number.value && sentTo.value === number.value);
const canLogin = computed(() => sent.value && /^\d{4,8}$/.test(code.value));

watch(number, () => { code.value = error.value = ""; });

function digitsOnly(value: string) {
  return /^\d*$/.test(value);
}

function open() {
  phone.value = seconds.value > 0 ? sentTo.value : "";
  error.value = "";
  visible.value = true;
}

function close() {
  if (sending.value || submitting.value) return;
  visible.value = false;
  phone.value = code.value = error.value = "";
}

function focusField() {
  if (sent.value) codeInput.value?.focus();
  else phoneInput.value?.focus();
}

function phoneEnter() {
  if (sent.value) codeInput.value?.focus();
  else void send();
}

async function send() {
  if (!number.value || seconds.value || props.busy || sending.value) return;
  const recipient = number.value;
  sending.value = true;
  emit("update:busy", true);
  error.value = "";
  try {
    await backend.SendWanmeiSMS(recipient);
    if (disposed) return;
    sentTo.value = recipient;
    code.value = "";
    seconds.value = 60;
    const until = Date.now() + 60000;
    timer = window.setInterval(() => {
      seconds.value = Math.max(0, Math.ceil((until - Date.now()) / 1000));
      if (!seconds.value) window.clearInterval(timer);
    }, 1000);
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    sending.value = false;
    emit("update:busy", false);
    if (!disposed) void nextTick(focusField);
  }
}

async function login() {
  if (!canLogin.value || props.busy || submitting.value) return;
  submitting.value = true;
  emit("update:busy", true);
  error.value = "";
  try {
    await backend.LoginWanmeiBySMS(number.value, code.value);
    if (disposed) return;
    visible.value = false;
    phone.value = code.value = sentTo.value = "";
    emit("changed");
  } catch (err) {
    error.value = err instanceof Error ? err.message : String(err);
  } finally {
    submitting.value = false;
    emit("update:busy", false);
    if (!disposed && error.value) void nextTick(() => codeInput.value?.select());
  }
}

async function logout() {
  if (props.disabled || props.busy) return;
  emit("update:busy", true);
  try {
    await backend.LogoutWanmei();
    sentTo.value = "";
    if (!disposed) emit("changed");
  } catch (err) {
    if (!disposed) message.error(err instanceof Error ? err.message : String(err));
  } finally {
    emit("update:busy", false);
  }
}

onBeforeUnmount(() => {
  disposed = true;
  window.clearInterval(timer);
});
</script>

<style scoped>
.account-bar, .account-actions, .login-title, .source {
  display: flex;
  align-items: center;
  gap: 8px;
}
.account-bar { flex-wrap: wrap; font-size: 12px; }
.account-actions { margin-left: auto; flex-wrap: wrap; gap: 4px; }
.source { color: #b2c1b8; }
.source::before {
  content: "";
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #818d85;
}
.source.ready::before { background: #41cb88; }
.source.expired::before { background: #f2c97d; }
.identity {
  min-width: 80px;
  flex: 1;
  color: #aebbb4;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  user-select: text;
}
.login-title { font-size: 17px; font-weight: 600; }
.login-form, .login-form label, .code-field, .code-row, .actions {
  display: grid;
  grid-template-columns: minmax(0, 1fr);
  gap: 6px;
}
.login-form { gap: 14px; font-size: 13px; }
.code-row { grid-template-columns: minmax(0, 1fr) auto; gap: 8px; }
.actions { grid-template-columns: auto minmax(0, 1fr); gap: 10px; }
.feedback { min-height: 18px; font-size: 12px; overflow-wrap: anywhere; }
.warning { color: #f2c97d; }
</style>
