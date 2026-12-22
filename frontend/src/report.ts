export const fees = { commission: "Комиссия", logistics: "Логистика", ads: "Реклама" };
export type Fee = keyof typeof fees;
type Amounts = Record<Fee, number> & {
  qty: number;
  amount: number;
  cost: number;
  expenses: number;
  profit: number;
};
export type Summary = Amounts & { margin: number | null };
export type Group = Summary & { label: string; product_id?: number };
type Groups = {
  name: (Group & { product_id: number })[];
  market: Group[];
  day: Group[];
};
export type Breakdown = keyof Groups;

export interface Lot {
  id: number;
  day: string;
  qty: number;
  price: number;
}

export type Operation = Lot &
  Amounts & {
    product_id: number;
    kind: "receipt" | "sale";
    name: string;
    market: string;
    parts: Lot[];
  };
export interface Stock {
  sku: string;
  version: number;
  codes?: string[];
  id: number;
  name: string;
  lots: Lot[];
  qty: number;
  value: number;
}
export interface Market {
  code: string;
  name: string;
}

export interface Period {
  start: string;
  end: string;
}
export interface Report extends Period {
  revision: number;
  markets: Market[];
  total: Summary;
  groups: Groups;
  operations: Operation[];
  stock: Stock[];
  stock_qty: number;
  stock_value: number;
}
export type Detail = { title: string; rows: Operation[]; summary?: Summary };

export function market(markets: Market[], code: string) {
  return markets.find((m) => m.code === code)?.name || code || "—";
}
export const number = (n: number) => n.toLocaleString("ru-RU", { maximumFractionDigits: 2 });
export function rubles(kopecks: number) {
  const amount = Math.abs(kopecks);
  const whole = Math.floor(amount / 100);
  const fraction = amount % 100;
  return (kopecks < 0 ? "−" : "") + number(whole) + (fraction ? "," + String(fraction).padStart(2, "0") : "");
}
export const money = (kopecks: number) => rubles(kopecks) + " ₽";
export const percent = (n: number | null) => (n === null ? "—" : number(n) + " %");
export const expenseRatio = (r: Summary) => (r.amount ? percent((100 * r.expenses) / r.amount) : "—");
export const date = (d: string) => d.split("-").reverse().join(".");
export function range({ start, end }: Period) {
  if (start === end) return date(start);
  if (start.slice(0, 7) === end.slice(0, 7)) {
    const last = new Date(end + "T12:00:00").toLocaleDateString("ru-RU", {
      day: "numeric",
      month: "long",
      year: "numeric",
    });
    return Number(start.slice(-2)) + "–" + last.replace(" г.", "");
  }
  return date(start) + " – " + date(end);
}

export const productSearch = (p: Stock) => [p.name, p.sku, ...(p.codes ?? [])].join(" ");
