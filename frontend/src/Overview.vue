<script setup lang="ts">
import { computed, ref } from "vue";
import {
  date,
  money,
  percent,
  expenseRatio,
  market,
  fees,
  type Detail,
  type Report,
  type Fee,
  type Group,
  type Breakdown,
} from "./report";
import Icon from "./Icon.vue";
import SalesChart from "./SalesChart.vue";

const props = defineProps<{ report: Report }>();
const emit = defineEmits<{ explain: [value: Detail] }>();
const choices = { name: "По товарам", market: "По площадкам" };
const grouping = ref<keyof typeof choices>("name");
const totals = computed(() => props.report.total);

const cards = computed(() => {
  const t = totals.value;
  return [
    {
      key: "profit",
      label: "Прибыль",
      icon: "trend",
      value: t.profit,
      caption: "Маржинальность " + percent(t.margin),
    },
    {
      key: "amount",
      label: "Выручка",
      icon: "wallet",
      value: t.amount,
      caption: "Продано " + t.qty + " шт.",
    },
    {
      key: "expenses",
      label: "Расходы",
      icon: "pie",
      value: t.expenses,
      caption: t.amount ? expenseRatio(t) + " от выручки" : "Расходы площадок",
    },
    {
      key: "stock",
      label: "В остатках",
      icon: "box",
      value: props.report.stock_value,
      caption: props.report.stock_qty + " шт. на " + date(props.report.end),
    },
  ] as const;
});

const expenses = computed(() => {
  const total = totals.value.expenses;
  let offset = 0;
  return (Object.keys(fees) as Fee[]).map((key) => {
    const amount = totals.value[key];
    const share = total ? (amount * 100) / total : 0;
    const length = share === 100 ? 100 : Math.max(0, share - Math.min(0.65, share / 2));
    const segment = {
      key,
      amount,
      label: fees[key],
      pct: percent(Math.round(share * 10) / 10),
      offset: -offset,
      dashes: length + " " + (100 - length),
    };
    offset += share;
    return segment;
  });
});
function metric(item: { key: string; label: string; value: number }) {
  if (item.key === "stock") {
    location.hash = "stock";
    return;
  }
  emit("explain", {
    title: item.label + " · " + money(item.value),
    summary: totals.value,
    rows: props.report.operations.filter((op) => op.kind === "sale"),
  });
}
function title(group: Group, key: Breakdown) {
  if (key === "market") return market(props.report.markets, group.label);
  if (key === "day") return date(group.label);
  return group.label;
}
function explain(group: Group, key: Breakdown) {
  emit("explain", {
    title: title(group, key) + " · " + money(group.profit),
    summary: group,
    rows: props.report.operations.filter(
      (op) =>
        op.kind === "sale" && (key === "name" ? op.product_id === group.product_id : op[key] === group.label),
    ),
  });
}
</script>
<template>
  <div class="cards">
    <button
      v-for="card in cards"
      :key="card.key"
      class="panel kpi"
      :class="card.key"
      @click="metric(card)"
    >
      <span class="between">
        <span class="flex">
          <Icon :name="card.icon" />
          {{ card.label }}
        </span>
        <Icon name="up" />
      </span>
      <strong>{{ money(card.value) }}</strong>
      <small>{{ card.caption }}</small>
    </button>
  </div>
  <div class="charts">
    <SalesChart :days="report.groups.day" @select="explain($event, 'day')" />
    <section class="panel">
      <h2>Структура расходов</h2>
      <p v-if="!totals.expenses" class="empty">За этот период расходов нет</p>
      <div v-else class="split">
        <div class="ring">
          <svg viewBox="0 0 100 100" aria-hidden="true">
            <circle
              v-for="arc in expenses"
              :key="arc.key"
              :class="arc.key"
              cx="50"
              cy="50"
              r="43"
              fill="none"
              pathLength="100"
              stroke-width="13"
              :stroke-dasharray="arc.dashes"
              :stroke-dashoffset="arc.offset"
            />
          </svg>
          <strong>{{ money(totals.expenses) }}</strong>
          <small>Всего</small>
        </div>
        <div class="legend">
          <button
            v-for="fee in expenses"
            :key="fee.key"
            @click="metric({ ...fee, value: fee.amount })"
          >
            <span class="flex">
              <i :class="fee.key"></i>
              {{ fee.label }}
            </span>
            <b>{{ money(fee.amount) }}</b>
            <small>{{ fee.pct }}</small>
          </button>
        </div>
      </div>
    </section>
  </div>
  <section class="panel results">
    <div class="between">
      <h2>Финансовый результат</h2>
      <div class="switch">
        <button
          v-for="(label, key) in choices"
          :key="key"
          :aria-pressed="grouping === key"
          @click="grouping = key"
        >
          {{ label }}
        </button>
      </div>
    </div>
    <p v-if="!report.groups[grouping].length" class="empty">Выберите период с продажами</p>
    <div v-else class="scroll" id="results">
      <table>
        <thead>
          <tr>
            <th>{{ grouping === "name" ? "Товар" : "Площадка" }}</th>
            <th>Продано, шт.</th>
            <th>Выручка</th>
            <th>Себестоимость</th>
            <th>Расходы</th>
            <th>% выручки</th>
            <th>Прибыль</th>
            <th>Маржа, %</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="row in report.groups[grouping]"
            :key="row.product_id ?? row.label"
            @click="explain(row, grouping)"
          >
            <td>
              <button class="plain">
                <Icon v-if="grouping === 'name'" name="box" />
                {{ title(row, grouping) }}
              </button>
              <small class="mobile-cost">Расходы {{ expenseRatio(row) }}</small>
            </td>
            <td>{{ row.qty }}</td>
            <td>{{ money(row.amount) }}</td>
            <td>{{ money(row.cost) }}</td>
            <td>{{ money(row.expenses) }}</td>
            <td>{{ expenseRatio(row) }}</td>
            <td :class="row.profit < 0 ? 'red' : 'good'">{{ money(row.profit) }}</td>
            <td>{{ percent(row.margin) }}</td>
            <td><Icon name="right" /></td>
          </tr>
        </tbody>
        <tfoot>
          <tr>
            <td>
              Итого
              <small class="mobile-cost">Расходы {{ expenseRatio(totals) }}</small>
            </td>
            <td>{{ totals.qty }}</td>
            <td>{{ money(totals.amount) }}</td>
            <td>{{ money(totals.cost) }}</td>
            <td>{{ money(totals.expenses) }}</td>
            <td>{{ expenseRatio(totals) }}</td>
            <td :class="totals.profit < 0 ? 'red' : 'good'">{{ money(totals.profit) }}</td>
            <td>{{ percent(totals.margin) }}</td>
            <td></td>
          </tr>
        </tfoot>
      </table>
    </div>
  </section>
</template>
