<script setup lang="ts">
import { computed, ref, nextTick, watch } from "vue";
import { Rejected, saveProduct } from "./api";
import { date, market, money, productSearch, range, type Report, type Stock, type Detail } from "./report";
import Icon from "./Icon.vue";
import PagedList from "./PagedList.vue";

const props = defineProps<{ report: Report; loading: boolean; reload: () => Promise<boolean> }>();
const emit = defineEmits<{ record: [kind: "receipt" | "sale", id: number]; explain: [value: Detail] }>();
const filter = ref("");
const inStock = computed(() => props.report.stock.filter((p) => p.qty > 0).length);
const rows = computed(() =>
  props.report.stock
    .filter((p) => !filter.value || (filter.value === "available" ? p.qty > 0 : p.qty === 0))
    .reverse(),
);
const sales = computed(() => new Map(props.report.groups.name.map((group) => [group.product_id, group])));
const active = ref<number>();
const product = computed(() => props.report.stock.find((p) => p.id === active.value));
const summary = computed(() => product.value && sales.value.get(product.value.id));
const history = computed(() =>
  props.report.operations.filter((op) => op.product_id === active.value).reverse(),
);
const card = ref<HTMLDialogElement>();
const editor = ref<HTMLDialogElement>();
const name = ref("");
const sku = ref("");
const version = ref<number>();
const saving = ref(false);
const error = ref("");
const pane = ref<"lots" | "history">("lots");
const list = ref<{ clear: () => void }>();
const notice = ref("");
defineExpose({ close: () => card.value?.close() });

async function show(id: number) {
  active.value = id;
  pane.value = "lots";
  notice.value = "";
  await nextTick();
  card.value?.showModal();
  if (card.value) card.value.scrollTop = 0;
}
async function edit(item?: Stock) {
  name.value = item?.name ?? "";
  sku.value = item?.sku ?? "";
  version.value = item?.version;
  active.value = item?.id;
  error.value = "";
  await nextTick();
  editor.value?.showModal();
}
async function save() {
  if (saving.value) return;
  error.value = "";
  saving.value = true;
  const creating = version.value === undefined;
  try {
    const result = await saveProduct(
      { name: name.value, sku: sku.value, version: version.value },
      creating ? undefined : active.value,
    );
    editor.value?.close();
    if (creating) {
      filter.value = "";
      list.value?.clear();
    }
    const loaded = await props.reload();
    if (!loaded) {
      card.value?.close();
      return;
    }
    if (creating) await show(result.id);
    notice.value = creating ? "Товар создан" : "Изменения сохранены";
  } catch (e) {
    error.value =
      e instanceof Rejected ? e.message : "Ответ не получен. Обновите список и проверьте карточку товара.";
  } finally {
    saving.value = false;
  }
}
watch(
  () => props.report.revision,
  () => {
    notice.value = "";
  },
);
</script>

<template>
  <div class="stock-strip panel">
    <div>
      <small>В остатках на {{ date(report.end) }}</small>
      <strong>{{ money(report.stock_value) }}</strong>
    </div>
    <div>
      <small>Единиц на складе</small>
      <strong>{{ report.stock_qty }} шт.</strong>
    </div>
    <div>
      <small>Товаров в наличии</small>
      <strong>
        {{ inStock }}
        <span>из {{ report.stock.length }}</span>
      </strong>
    </div>
    <button class="primary" :disabled="loading || saving" @click="edit()">
      <Icon name="plus" />
      Новый товар
    </button>
  </div>
  <PagedList
    ref="list"
    :rows="rows"
    :search="productSearch"
    placeholder="Поиск по названию или артикулу"
    empty="Нет товаров с таким остатком"
    :reset-on="filter + report.end"
  >
    <template #controls>
      <select v-model="filter" aria-label="Наличие товара">
        <option value="">Все товары</option>
        <option value="available">В наличии</option>
        <option value="empty">Нет в наличии</option>
      </select>
    </template>
    <template #default="{ items }">
      <div class="scroll">
        <table class="inventory">
          <thead>
            <tr>
              <th>Товар и артикул</th>
              <th>Продано, шт.</th>
              <th>Прибыль</th>
              <th>Партий</th>
              <th>Остаток, шт.</th>
              <th>Стоимость остатка</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="item in items" :key="item.id" @click="show(item.id)">
              <td>
                <button class="plain identity">
                  <span class="product-icon"><Icon name="box" /></span>
                  <span>
                    {{ item.name }}
                    <small>{{ item.sku }}</small>
                  </span>
                </button>
              </td>
              <td>{{ sales.get(item.id)?.qty ?? 0 }}</td>
              <td :class="(sales.get(item.id)?.profit ?? 0) < 0 ? 'red' : 'good'">
                {{ sales.has(item.id) ? money(sales.get(item.id)!.profit) : "—" }}
              </td>
              <td>{{ item.lots.length }}</td>
              <td>
                <span class="tag" :class="{ zero: !item.qty }">{{ item.qty }}</span>
              </td>
              <td>
                <b>{{ money(item.value) }}</b>
                <small class="compact">{{ item.qty }} шт.</small>
              </td>
              <td><Icon name="right" /></td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </PagedList>
  <dialog ref="editor" id="editor" aria-labelledby="editTitle" @cancel="saving && $event.preventDefault()">
    <form @submit.prevent="save">
      <div class="between">
        <h2 id="editTitle">{{ version === undefined ? "Новый товар" : "Изменить товар" }}</h2>
        <button
          type="button"
          class="close"
          :disabled="saving"
          aria-label="Закрыть"
          @click="editor?.close()"
        >
          <Icon name="x" />
        </button>
      </div>
      <label>
        Название
        <input
          v-model.trim="name"
          name="name"
          required
          maxlength="100"
          autofocus
          placeholder="Например, термокружка 450 мл"
        />
      </label>
      <label>
        Внутренний артикул
        <input v-model.trim="sku" name="sku" required maxlength="48" placeholder="Например, TM-450" />
      </label>
      <small>
        {{
          version === undefined
            ? "Товар появится с нулевым остатком. Первую партию можно принять в карточке."
            : "Новое название и артикул будут видны и в прошлых операциях."
        }}
      </small>
      <p class="error" role="alert">{{ error }}</p>
      <button class="primary" :disabled="saving">
        {{ saving ? "Сохранение…" : version === undefined ? "Создать товар" : "Сохранить изменения" }}
      </button>
    </form>
  </dialog>
  <dialog ref="card" id="product" aria-labelledby="productTitle">
    <template v-if="product">
      <div class="between">
        <div>
          <h2 id="productTitle">{{ product.name }}</h2>
          <small>{{ product.sku }} · {{ range(report) }}</small>
        </div>
        <div class="flex">
          <button
            class="close"
            aria-label="Изменить товар"
            title="Изменить товар"
            :disabled="loading"
            @click="edit(product)"
          >
            <Icon name="edit" />
          </button>
          <button class="close" aria-label="Закрыть" @click="card?.close()"><Icon name="x" /></button>
        </div>
      </div>
      <small v-if="product.codes?.length">Внешние артикулы · {{ product.codes.join(" · ") }}</small>
      <div v-if="notice" role="status" class="good">{{ notice }}</div>
      <div class="balances">
        <div>
          <small>В наличии</small>
          <strong>{{ product.qty }} шт.</strong>
        </div>
        <div>
          <small>В остатках</small>
          <strong>{{ money(product.value) }}</strong>
        </div>
        <div>
          <small>Продано</small>
          <strong>{{ summary?.qty ?? 0 }} шт.</strong>
        </div>
        <div>
          <small>Прибыль</small>
          <strong :class="summary && summary.profit < 0 ? 'red' : 'good'">
            {{ summary ? money(summary.profit) : "—" }}
          </strong>
        </div>
      </div>
      <div class="pair">
        <button class="primary" :disabled="loading" @click="emit('record', 'receipt', product.id)">
          <Icon name="plus" />
          Поступление
        </button>
        <button :disabled="loading || !product.qty" @click="emit('record', 'sale', product.id)">
          <Icon name="swap" />
          Продажа
        </button>
      </div>
      <div class="switch">
        <button :aria-pressed="pane === 'lots'" @click="pane = 'lots'">
          Партии · {{ product.lots.length }}
        </button>
        <button :aria-pressed="pane === 'history'" @click="pane = 'history'">
          Операции · {{ history.length }}
        </button>
      </div>
      <div v-if="pane === 'lots'" class="lot-list">
        <small>Остатки по партиям на {{ date(report.end) }}</small>
        <div class="between" v-for="lot in product.lots" :key="lot.id">
          <span>
            №{{ lot.id }} · {{ date(lot.day) }}
            <small>{{ lot.qty }} шт. × {{ money(lot.price) }}</small>
          </span>
          <b>{{ money(lot.qty * lot.price) }}</b>
        </div>
        <p v-if="!product.qty" class="empty">Нет остатка. Добавьте поступление, чтобы оформить продажу.</p>
      </div>
      <div v-else class="lot-list">
        <small>{{ range(report) }}</small>
        <p v-if="!history.length" class="empty">Нет операций за этот период</p>
        <button
          v-for="op in history"
          :key="op.id"
          class="between plain"
          @click="emit('explain', { title: 'Детали операции', rows: [op] })"
        >
          <span>
            {{ op.kind === "receipt" ? "Поступление" : "Продажа · " + market(report.markets, op.market) }}
            <small>{{ date(op.day) }} · {{ op.qty }} шт.</small>
          </span>
          <span class="flex">
            {{ money(op.amount) }}
            <Icon name="right" />
          </span>
        </button>
      </div>
    </template>
  </dialog>
</template>
