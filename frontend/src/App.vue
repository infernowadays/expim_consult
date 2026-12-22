<script setup lang="ts">
import { onMounted, onUnmounted, ref, shallowRef } from "vue";
import { readReport, readStatus, Rejected } from "./api";
import { range, type Report, type Detail, type Period } from "./report";
import Journal from "./Journal.vue";
import Catalog from "./Catalog.vue";
import Overview from "./Overview.vue";
import Entry from "./Entry.vue";
import Details from "./Details.vue";
import Icon from "./Icon.vue";

const tabs = {
  overview: { label: "Обзор", title: "Финансовая сводка", icon: "grid" },
  journal: { label: "Операции", title: "Операции", icon: "swap" },
  stock: { label: "Товары", title: "Товары и остатки", icon: "box" },
} as const;
const tab = ref<keyof typeof tabs>("overview");
function changeTab() {
  const hash = location.hash.slice(1);
  tab.value = hash === "stock" || hash === "journal" ? hash : "overview";
}

const report = shallowRef<Report>();
const period = ref<Period | null>(null);
const loading = ref(false);
const warning = ref("");
const fresh = ref(false);
const toast = ref("");
const dates = ref<HTMLDialogElement>();
const start = ref("");
const end = ref("");
const dateError = ref("");
const catalog = ref<InstanceType<typeof Catalog>>();
const entry = ref<InstanceType<typeof Entry>>();
const detail = ref<InstanceType<typeof Details>>();

let task = 0;
let timer: number;
let poll: number;
async function load(filter: Period | null, saved = false): Promise<boolean> {
  const request = ++task;
  loading.value = true;
  warning.value = "";
  dateError.value = "";
  try {
    const next = await readReport(filter);
    if (request !== task) return false;
    report.value = next;
    period.value = filter;
    fresh.value = false;
    dates.value?.close();
    return true;
  } catch (e) {
    if (request !== task) return false;
    const message = e instanceof Rejected ? e.message : "Не удалось загрузить отчёт. Проверьте соединение.";
    if (dates.value?.open) dateError.value = message;
    else {
      warning.value = saved ? "Изменения сохранены. " + message : message;
      if (saved) period.value = filter;
    }
    return false;
  } finally {
    if (request === task) loading.value = false;
  }
}
async function checkStatus() {
  if (!report.value || document.hidden || loading.value || fresh.value) return;
  const current = report.value;
  try {
    const status = await readStatus();
    if (current === report.value) fresh.value = status.revision !== current.revision;
  } catch {
    // Не мешаем читать последний ответ, если фоновая проверка временно недоступна.
  }
}
function openDates() {
  start.value = report.value?.start ?? "";
  end.value = report.value?.end ?? "";
  dateError.value = "";
  dates.value?.showModal();
}
async function saved(day: string) {
  const outside = period.value && (day < period.value.start || day > period.value.end);
  toast.value = outside ? "Операция добавлена. Показан весь период." : "Операция добавлена";
  clearTimeout(timer);
  timer = window.setTimeout(() => (toast.value = ""), 3500);
  if (!(await load(outside ? null : period.value, true))) catalog.value?.close();
}
function explain(item: Detail) {
  detail.value?.show(item);
}
onMounted(() => {
  changeTab();
  load(null);
  window.addEventListener("hashchange", changeTab);
  document.addEventListener("visibilitychange", checkStatus);
  window.addEventListener("focus", checkStatus);
  poll = window.setInterval(checkStatus, 30000);
});
onUnmounted(() => {
  window.removeEventListener("hashchange", changeTab);
  document.removeEventListener("visibilitychange", checkStatus);
  window.removeEventListener("focus", checkStatus);
  clearTimeout(timer);
  clearInterval(poll);
});
</script>
<template>
  <header>
    <div class="wrap top">
      <a class="brand" href="#overview" aria-label="EXPIM, обзор">
        <svg viewBox="0 0 34 32" width="34" height="32" fill="currentColor" aria-hidden="true">
          <path d="M7 2h27l-5 7H2zM7 13h22l-5 7H2zM7 24h27l-5 7H2z" />
        </svg>
        EXPIM
      </a>
      <nav aria-label="Отчёты">
        <a
          v-for="(page, key) in tabs"
          :key="key"
          :href="'#' + key"
          :aria-current="key === tab ? 'page' : undefined"
        >
          <Icon :name="page.icon" />
          {{ page.label }}
        </a>
      </nav>
      <button class="primary" id="add" :disabled="!report || loading" @click="entry?.show()">
        <Icon name="plus" />
        Добавить операцию
      </button>
    </div>
  </header>
  <main class="wrap">
    <div class="heading">
      <h1>{{ tabs[tab].title }}</h1>
      <button id="period" :disabled="loading" @click="openDates">
        <Icon name="date" />
        {{ report ? range(report) : "Период" }}
        <Icon name="down" />
      </button>
    </div>
    <div role="status" aria-atomic="true">
      <div v-if="warning || fresh" class="notice panel">
        <span :class="{ error: warning }">{{ warning || "Доступна новая версия отчёта" }}</span>
        <button :disabled="loading" @click="load(period)">{{ warning ? "Повторить" : "Обновить" }}</button>
      </div>
    </div>
    <div id="content" :aria-busy="loading">
      <template v-if="report">
        <Overview v-if="tab === 'overview'" :report="report" @explain="explain" />
        <Journal v-else-if="tab === 'journal'" :report="report" @explain="explain" />
        <Catalog
          v-else
          ref="catalog"
          :report="report"
          :loading="loading"
          :reload="() => load(period, true)"
          @explain="explain"
          @record="(kind, id) => entry?.show(kind, id)"
        />
        <Entry ref="entry" :report="report" @saved="saved" />
        <Details ref="detail" :report="report" />
      </template>
      <p v-else-if="loading" role="status">Загружаем данные…</p>
    </div>
  </main>
  <dialog id="dates" ref="dates" aria-labelledby="dateTitle">
    <form @submit.prevent="load({ start, end })">
      <div class="between">
        <h2 id="dateTitle">Период отчёта</h2>
        <button class="close" type="button" aria-label="Закрыть" @click="dates?.close()">
          <Icon name="x" />
        </button>
      </div>
      <div class="pair">
        <label>
          С
          <input v-model="start" name="start" type="date" required />
        </label>
        <label>
          По
          <input v-model="end" name="end" type="date" required />
        </label>
      </div>
      <div class="error" role="alert">{{ dateError }}</div>
      <div class="between">
        <button type="button" id="all" :disabled="loading" @click="load(null)">За всё время</button>
        <button class="primary" :disabled="loading">{{ loading ? "Загрузка…" : "Применить" }}</button>
      </div>
    </form>
  </dialog>
  <div id="toast" role="status">{{ toast }}</div>
</template>
