import type { Period, Report } from "./report";

export class Rejected extends Error {}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const response = await fetch(path, { cache: "no-store", signal: AbortSignal.timeout(20000), ...options });
  const data = await response.json();
  if (!response.ok) {
    if (response.status >= 400 && response.status < 500 && response.status !== 408) {
      throw new Rejected(data.error || "Проверьте параметры запроса.");
    }
    throw new Error("Сервер недоступен.");
  }
  return data;
}

export function readReport(period: Period | null) {
  const filter = period ? "?" + new URLSearchParams({ ...period }) : "";
  return request<Report>("/api/report" + filter);
}
export const readStatus = () => request<{ revision: number }>("/api/status");

export interface Intent {
  key: string;
  body: Record<string, string>;
}
export function addOperation({ key, body }: Intent) {
  return request<{ id: number; saved: true }>("/api/operations", {
    method: "POST",
    headers: { "Content-Type": "application/json", "Idempotency-Key": key },
    body: JSON.stringify(body),
  });
}

export function saveProduct(data: { name: string; sku: string; version?: number }, id?: number) {
  return request<{ id: number }>(id ? "/api/products/" + id : "/api/products", {
    method: id ? "PUT" : "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
}
