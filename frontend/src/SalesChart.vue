<script setup lang="ts">
import { computed } from "vue";
import { date, money, number, rubles, type Group } from "./report";
const props = defineProps<{ days: Group[] }>();
defineEmits<{ select: [day: Group] }>();
const chart = computed(() => {
  const values = props.days.flatMap((d) => [d.amount, d.profit]);
  const low = Math.min(0, ...values),
    high = Math.max(0, ...values);
  const approx = (high - low || 400) / 4;
  const scale = 10 ** Math.floor(Math.log10(approx));
  const step = Math.ceil(
    ([1, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10].find((x) => x * scale >= approx) ?? 10) * scale,
  );
  const min = Math.floor(low / step) * step,
    max = high || low ? Math.ceil(high / step) * step : 4 * step;
  const ticks = [];
  for (let i = min; i <= max; i += step)
    ticks.push({ value: i, bottom: (100 * (i - min)) / (max - min) + "%" });
  const width = values.some((v) => Math.abs(v) > 999999 || v % 100 !== 0) ? 156 : 78;
  return { ticks, width: width * props.days.length + "px", min, max };
});
function style(value: number) {
  const { min, max } = chart.value;
  return {
    height: (Math.abs(value) * 100) / (max - min) + "%",
    bottom: (100 * (Math.min(value, 0) - min)) / (max - min) + "%",
  };
}
</script>
<template>
  <section class="panel">
    <div class="between">
      <h2>По дням продаж, ₽</h2>
      <div class="keys">
        <span>
          <i class="blue"></i>
          Выручка
        </span>
        <span>
          <i class="green"></i>
          Прибыль
        </span>
      </div>
    </div>
    <p v-if="!days.length" class="empty">За этот период продаж нет</p>
    <div v-else class="plotScroll">
      <div class="plot" :style="{ minWidth: chart.width }">
        <div v-for="tick in chart.ticks" class="line" :key="tick.value" :style="{ bottom: tick.bottom }">
          <span>{{ number(tick.value / 100) }}</span>
        </div>
        <button
          v-for="day in days"
          :key="day.label"
          class="bars"
          @click="$emit('select', day)"
          :aria-label="date(day.label) + ', выручка ' + money(day.amount) + ', прибыль ' + money(day.profit)"
        >
          <span class="bar blue" :style="style(day.amount)">
            <b>{{ rubles(day.amount) }}</b>
          </span>
          <span class="bar green" :class="{ negative: day.profit < 0 }" :style="style(day.profit)">
            <b>{{ rubles(day.profit) }}</b>
          </span>
          <span class="xlabel">{{ date(day.label).slice(0, 5) }}</span>
        </button>
      </div>
    </div>
  </section>
</template>
