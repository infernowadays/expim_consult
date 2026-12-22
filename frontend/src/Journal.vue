<script setup lang="ts">
import { computed, ref } from "vue";
import { type Report, type Detail, type Operation, date, market, money, productSearch } from "./report";
import Icon from "./Icon.vue";
import PagedList from "./PagedList.vue";

const props = defineProps<{ report: Report }>();
const emit = defineEmits<{ explain: [value: Detail] }>();
const kind = ref("");
const operations = computed(() =>
  props.report.operations.filter((op) => !kind.value || op.kind === kind.value).reverse(),
);
const products = computed(() => new Map(props.report.stock.map((p) => [p.id, p])));
function search(op: Operation) {
  const product = products.value.get(op.product_id);
  return [
    product ? productSearch(product) : op.name,
    market(props.report.markets, op.market),
    op.market,
    date(op.day),
    "№" + op.id,
  ].join(" ");
}
</script>
<template>
  <PagedList
    :rows="operations"
    :search="search"
    placeholder="Товар, артикул, площадка или дата"
    empty="За этот период нет подходящих операций"
    :reset-on="report.start + report.end + kind + report.revision"
  >
    <template #controls>
      <select v-model="kind" aria-label="Тип операции">
        <option value="">Все операции</option>
        <option value="receipt">Поступления</option>
        <option value="sale">Продажи</option>
      </select>
    </template>
    <template #default="{ items }">
      <div class="scroll">
        <table class="journal">
          <thead>
            <tr>
              <th>Товар</th>
              <th>Дата</th>
              <th>Операция</th>
              <th>Площадка</th>
              <th>Кол-во, шт.</th>
              <th>Цена</th>
              <th>Сумма</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="op in items"
              :key="op.id"
              @click="emit('explain', { title: 'Детали операции', rows: [op] })"
            >
              <td>
                <button class="plain identity">
                  <span>
                    {{ op.name }}
                    <small>{{ products.get(op.product_id)?.sku }} · №{{ op.id }}</small>
                    <small class="compact">
                      {{ date(op.day) }} ·
                      {{ op.kind === "sale" ? market(report.markets, op.market) : "Поступление" }}
                    </small>
                  </span>
                </button>
              </td>
              <td>{{ date(op.day) }}</td>
              <td>
                <span class="tag" :class="{ sale: op.kind === 'sale' }">
                  {{ op.kind === "sale" ? "Продажа" : "Поступление" }}
                </span>
              </td>
              <td>{{ market(report.markets, op.market) }}</td>
              <td>{{ op.qty }}</td>
              <td>{{ money(op.price) }}</td>
              <td>
                <b>{{ money(op.amount) }}</b>
                <small class="compact">{{ op.qty }} шт.</small>
              </td>
              <td><Icon name="right" /></td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </PagedList>
</template>
