<script setup lang="ts">
import { ref, shallowRef } from "vue";
import { type Detail, type Report, money, market, percent, date, fees } from "./report";
import Icon from "./Icon.vue";

defineProps<{ report: Report }>();
const dialog = ref<HTMLDialogElement>();
const info = shallowRef<Detail>();
function show(data: Detail) {
  info.value = data;
  dialog.value?.showModal();
  if (dialog.value) dialog.value.scrollTop = 0;
}
defineExpose({ show });
</script>
<template>
  <dialog ref="dialog" id="details" aria-labelledby="detailTitle">
    <div class="between">
      <h2 id="detailTitle">{{ info?.title }}</h2>
      <button class="close" aria-label="Закрыть" @click="dialog?.close()"><Icon name="x" /></button>
    </div>
    <div id="explain" v-if="info">
      <p v-if="!info.rows.length">Нет продаж за период</p>
      <template v-else-if="info.summary">
        <p>Выручка − себестоимость − расходы</p>
        <strong>
          {{ money(info.summary.amount) }} − {{ money(info.summary.cost) }} −
          {{ money(info.summary.expenses) }} = {{ money(info.summary.profit) }}
        </strong>
        <p>Маржинальность (прибыль / выручка) · {{ percent(info.summary.margin) }}</p>
      </template>
      <article v-for="op in info.rows" :key="op.id">
        <h3>
          {{ op.name }} · {{ op.kind === "sale" ? market(report.markets, op.market) : "Поступление" }}
        </h3>
        <small>№{{ op.id }} от {{ date(op.day) }}</small>
        <div class="between">
          <span>
            {{ op.kind === "sale" ? "Выручка" : "Закупка" }} · {{ op.qty }} × {{ money(op.price) }}
          </span>
          <b>{{ money(op.amount) }}</b>
        </div>
        <template v-if="op.kind === 'sale'">
          <div class="between">
            <span>Себестоимость продажи</span>
            <b>{{ money(op.cost) }}</b>
          </div>
          <div class="inset">
            <small>Сначала списываем товар из самой ранней партии.</small>
            <div v-for="lot in op.parts" :key="lot.id" class="between">
              <span>№{{ lot.id }} от {{ date(lot.day) }} · {{ lot.qty }} × {{ money(lot.price) }}</span>
              <b>{{ money(lot.qty * lot.price) }}</b>
            </div>
          </div>
          <div class="between">
            <span>Расходы</span>
            <b>{{ money(op.expenses) }}</b>
          </div>
          <div class="inset">
            <div v-for="(name, key) in fees" :key="key" class="between">
              <span>{{ name }}</span>
              <b>{{ money(op[key]) }}</b>
            </div>
          </div>
          <div class="between">
            <span>Прибыль</span>
            <b>{{ money(op.profit) }}</b>
          </div>
        </template>
      </article>
    </div>
  </dialog>
</template>
