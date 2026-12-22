<script setup lang="ts" generic="T">
import { computed, ref, watch } from "vue";
import Icon from "./Icon.vue";

const props = defineProps<{
  rows: T[];
  search: (row: T) => string;
  placeholder: string;
  empty: string;
  resetOn: string;
}>();
const query = ref("");
const page = ref(1);
const size = ref(5);
const normalize = (value: string) => value.toLocaleLowerCase("ru").replaceAll("ё", "е").trim();
const filtered = computed(() => {
  const tokens = normalize(query.value).split(/\s+/).filter(Boolean);
  if (!tokens.length) return props.rows;
  return props.rows.filter((row) => {
    const value = normalize(props.search(row));
    return tokens.every((part) => value.includes(part));
  });
});
const total = computed(() => filtered.value.length);
const pages = computed(() => Math.max(1, Math.ceil(total.value / size.value)));
const offset = computed(() => (page.value - 1) * size.value);
watch([query, size, () => props.resetOn], () => {
  page.value = 1;
});
watch(pages, (count) => {
  page.value = Math.min(page.value, count);
});
function clear() {
  query.value = "";
  page.value = 1;
}
defineExpose({ clear });
</script>

<template>
  <section class="panel list-panel">
    <div class="tools">
      <label class="search">
        <Icon name="search" />
        <input v-model="query" type="search" :placeholder="placeholder" :aria-label="placeholder" />
      </label>
      <slot name="controls" />
    </div>
    <template v-if="total">
      <slot :items="filtered.slice(offset, offset + size)" />
    </template>
    <div v-else class="empty" role="status">
      <p>{{ query.trim() ? "Ничего не найдено. Проверьте запрос или фильтр." : empty }}</p>
      <button v-if="query" class="plain" @click="clear">Очистить поиск</button>
    </div>
    <footer v-if="total" class="pages">
      <span role="status">{{ offset + 1 }}–{{ Math.min(offset + size, total) }} из {{ total }}</span>
      <label>
        На странице
        <select v-model.number="size">
          <option v-for="n in [5, 10, 25, 50]" :key="n" :value="n">{{ n }}</option>
        </select>
      </label>
      <div class="flex">
        <button aria-label="Предыдущая страница" :disabled="page === 1" @click="page--">
          <Icon name="left" />
        </button>
        <span>{{ page }} / {{ pages }}</span>
        <button aria-label="Следующая страница" :disabled="page >= pages" @click="page++">
          <Icon name="right" />
        </button>
      </div>
    </footer>
  </section>
</template>
