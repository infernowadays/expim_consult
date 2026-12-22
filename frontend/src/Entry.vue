<script setup lang="ts">
import { computed, nextTick, ref } from "vue";
import { addOperation, Rejected, type Intent } from "./api";
import { fees, date, type Report } from "./report";
import Icon from "./Icon.vue";

const props = defineProps<{ report: Report }>();
const emit = defineEmits<{ saved: [day: string] }>();
const dialog = ref<HTMLDialogElement>();
const error = ref("");
const saving = ref(false);
const storageKey = "expim.pending";
const pending = ref<Intent | null>(null);
try {
  pending.value = JSON.parse(sessionStorage.getItem(storageKey) || "null");
} catch {
  // При запрете sessionStorage повтор доступен до закрытия страницы.
}
const fields = ref<Record<string, string>>({});
const selectedId = ref<number>();
const selected = computed(() => props.report.stock.find((p) => p.id === selectedId.value));
const uncertain =
  "Не удалось подтвердить запись. Повторите отправку с тем же номером запроса. Дубликат не появится.";
async function show(kind: "receipt" | "sale" = "receipt", id?: number) {
  selectedId.value = pending.value ? Number(pending.value.body.product_id) : id;
  fields.value = pending.value
    ? { ...pending.value.body }
    : {
        kind,
        day: props.report.end,
        product_id: String(id ?? props.report.stock[0]?.id ?? ""),
        qty: "1",
        price: "",
        market: props.report.markets[0]?.code || "",
        commission: "0",
        logistics: "0",
        ads: "0",
      };
  error.value = pending.value ? uncertain : "";
  await nextTick();
  dialog.value?.showModal();
}
defineExpose({ show });

function remember(intent: Intent | null) {
  pending.value = intent;
  try {
    if (intent) sessionStorage.setItem(storageKey, JSON.stringify(intent));
    else sessionStorage.removeItem(storageKey);
  } catch {
    // Ключ остаётся в памяти вкладки.
  }
}
async function submit(e: SubmitEvent) {
  if (saving.value) return;
  const form = e.target as HTMLFormElement;
  // При потере ответа повторяем ту же команду, даже если пользователь перезагрузил вкладку.
  let intent = pending.value;
  if (!intent) {
    const body = Object.fromEntries(new FormData(form)) as Record<string, string>;
    intent = { key: crypto.randomUUID(), body };
    remember(intent);
  }
  saving.value = true;
  error.value = "";
  try {
    await addOperation(intent);
    remember(null);
    dialog.value?.close();
    emit("saved", intent.body.day);
  } catch (e) {
    if (e instanceof Rejected) {
      remember(null);
      error.value = e.message;
    } else error.value = uncertain;
  } finally {
    saving.value = false;
  }
}
</script>
<template>
  <div v-if="pending && !saving" class="notice panel">
    <span>Есть неподтверждённая операция</span>
    <button @click="show()">Вернуться к записи</button>
  </div>
  <dialog id="entry" ref="dialog" aria-labelledby="entryTitle" @cancel="saving && $event.preventDefault()">
    <form @submit.prevent="submit">
      <div class="between">
        <h2 id="entryTitle">Новая операция</h2>
        <button
          type="button"
          class="close"
          aria-label="Закрыть"
          :disabled="saving"
          @click="dialog?.close()"
        >
          <Icon name="x" />
        </button>
      </div>
      <fieldset :disabled="!!pending">
        <div class="switch">
          <label>
            <input v-model="fields.kind" type="radio" name="kind" value="receipt" />
            Поступление
          </label>
          <label>
            <input v-model="fields.kind" type="radio" name="kind" value="sale" />
            Продажа
          </label>
        </div>
        <div v-if="selected" class="selected-product">
          <strong>{{ selected.name }}</strong>
          <small>{{ selected.sku }} · {{ selected.qty }} шт. на {{ date(report.end) }}</small>
          <input type="hidden" name="product_id" :value="selected.id" />
        </div>
        <div class="pair">
          <label>
            Дата
            <input v-model="fields.day" type="date" required name="day" />
          </label>
          <label v-if="!selected">
            Товар
            <select v-model="fields.product_id" name="product_id" required>
              <option v-for="p in report.stock" :key="p.id" :value="String(p.id)">
                {{ p.name }} · {{ p.sku }}
              </option>
            </select>
          </label>
          <label>
            Количество, шт.
            <input v-model="fields.qty" type="number" name="qty" min="1" max="999999" required />
          </label>
          <label :class="{ wide: selected }">
            Цена за штуку, ₽
            <input
              v-model="fields.price"
              type="number"
              name="price"
              step="0.01"
              min="0"
              max="9999999.99"
              placeholder="0"
              required
            />
          </label>
        </div>
        <template v-if="fields.kind === 'sale'">
          <label>
            Площадка
            <select v-model="fields.market" name="market" required>
              <option v-for="m in report.markets" :key="m.code" :value="m.code">{{ m.name }}</option>
            </select>
          </label>
          <p>Расходы на всю продажу, ₽</p>
          <div class="triple">
            <label v-for="(label, key) in fees" :key="key">
              {{ label }}
              <input
                v-model="fields[key]"
                :name="key"
                type="number"
                step="0.01"
                min="0"
                max="9999999.99"
                required
              />
            </label>
          </div>
        </template>
      </fieldset>
      <div class="error" role="alert">{{ error }}</div>
      <button class="primary" :disabled="saving">
        {{ saving ? "Сохранение…" : pending ? "Повторить отправку" : "Сохранить операцию" }}
      </button>
    </form>
  </dialog>
</template>
