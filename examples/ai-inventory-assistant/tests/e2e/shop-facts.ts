const products = [
  { name: "Rice", onHand: 40, minimum: 10 },
  { name: "Cooking oil", onHand: 4, minimum: 6 },
  { name: "Sugar", onHand: 6, minimum: 12 },
  { name: "Biscuits", onHand: 0, minimum: 8 },
  { name: "Soap", onHand: 12, minimum: 4 },
  { name: "Lentils", onHand: 18, minimum: 6 },
  { name: "Salt", onHand: 15, minimum: 5 },
] as const;

const receipts = [
  { product: "Rice", date: "2026-11-02", quantity: 60 },
  { product: "Cooking oil", date: "2026-11-03", quantity: 15 },
  { product: "Sugar", date: "2026-11-04", quantity: 33 },
  { product: "Biscuits", date: "2026-11-05", quantity: 18 },
  { product: "Soap", date: "2026-11-06", quantity: 12 },
  { product: "Lentils", date: "2026-11-08", quantity: 28 },
  { product: "Salt", date: "2026-11-09", quantity: 23 },
] as const;

const sales = [
  { product: "Biscuits", date: "2026-11-10", quantity: 8 },
  { product: "Rice", date: "2026-11-16", quantity: 6 },
  { product: "Cooking oil", date: "2026-11-18", quantity: 4 },
  { product: "Sugar", date: "2026-11-20", quantity: 6 },
  { product: "Biscuits", date: "2026-11-20", quantity: 6 },
  { product: "Rice", date: "2026-11-23", quantity: 2 },
  { product: "Sugar", date: "2026-11-24", quantity: 3 },
  { product: "Lentils", date: "2026-11-25", quantity: 2 },
  { product: "Cooking oil", date: "2026-11-25", quantity: 1 },
  { product: "Salt", date: "2026-11-26", quantity: 2 },
  { product: "Sugar", date: "2026-11-26", quantity: 3 },
  { product: "Rice", date: "2026-11-27", quantity: 4 },
  { product: "Biscuits", date: "2026-11-27", quantity: 1 },
  { product: "Lentils", date: "2026-11-28", quantity: 3 },
  { product: "Cooking oil", date: "2026-11-28", quantity: 2 },
  { product: "Sugar", date: "2026-11-28", quantity: 3 },
  { product: "Rice", date: "2026-11-29", quantity: 8 },
  { product: "Sugar", date: "2026-11-29", quantity: 12 },
  { product: "Lentils", date: "2026-11-29", quantity: 5 },
  { product: "Salt", date: "2026-11-29", quantity: 6 },
  { product: "Cooking oil", date: "2026-11-29", quantity: 4 },
  { product: "Biscuits", date: "2026-11-29", quantity: 3 },
] as const;

const months = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];

export type StockFacts = {
  onHandText: string;
  onHand: { name: string; onHand: number; minimum: number }[];
  receipts: { label: string; quantity: number }[];
  sales: { label: string; quantity: number }[];
  soldWindow: string;
  runningLow: string;
  outOfStock: string;
  runOut: string;
  runOutNames: string[];
  topSellers: { label: string; value: string; name: string; onHand: number }[];
  reorder: { label: string; value: string; name: string }[];
  reorderEstimate: string;
};

function utcToday(now: Date): Date {
  return new Date(Date.UTC(now.getUTCFullYear(), now.getUTCMonth(), now.getUTCDate()));
}

function addDays(date: Date, days: number): Date {
  const next = new Date(date.getTime());
  next.setUTCDate(next.getUTCDate() + days);
  return next;
}

function iso(date: Date): string {
  return date.toISOString().slice(0, 10);
}

function moveLabel(name: string, date: string): string {
  const [, month, day] = date.split("-").map(Number);
  return `${name} · ${day} ${months[month - 1]}`;
}

function windowText(start: Date, end: Date): string {
  if (start.getUTCFullYear() === end.getUTCFullYear() && start.getUTCMonth() === end.getUTCMonth()) {
    return `${start.getUTCDate()}–${end.getUTCDate()} ${months[end.getUTCMonth()]}`;
  }
  return `${start.getUTCDate()} ${months[start.getUTCMonth()]}–${end.getUTCDate()} ${months[end.getUTCMonth()]}`;
}

function joinNames(names: string[]): string {
  if (names.length <= 1) {
    return names[0] ?? "";
  }
  if (names.length === 2) {
    return `${names[0]} and ${names[1]}`;
  }
  return `${names.slice(0, -1).join(", ")}, and ${names[names.length - 1]}`;
}

export function stockFacts(now = new Date()): StockFacts {
  const end = utcToday(now);
  const start = addDays(end, -6);
  const startKey = iso(start);
  const endKey = iso(end);
  const sold = new Map<string, number>();
  for (const sale of sales) {
    if (sale.date < startKey || sale.date > endKey) {
      continue;
    }
    sold.set(sale.product, (sold.get(sale.product) ?? 0) + sale.quantity);
  }

  const ranked = [...sold.entries()]
    .filter(([, units]) => units > 0)
    .sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
    .slice(0, 5);

  const runOut = products
    .filter((product) => product.onHand > 0)
    .map((product) => {
      const units = sold.get(product.name) ?? 0;
      if (units <= 0) {
        return null;
      }
      const days = product.onHand / (units / 7);
      if (days > 3) {
        return null;
      }
      return { name: product.name, days, about: Math.round(days) };
    })
    .filter((item): item is { name: string; days: number; about: number } => item !== null)
    .sort((a, b) => a.days - b.days || a.name.localeCompare(b.name));

  const zeros = products
    .filter((product) => product.onHand === 0)
    .map((product) => ({ name: product.name, value: "None left", sort: 0 }));
  const runs = runOut.map((item) => ({
    name: item.name,
    value: `About ${item.about} days`,
    sort: 1,
    days: item.days,
  }));
  const lows = products
    .filter((product) => product.onHand > 0 && product.onHand <= product.minimum)
    .filter((product) => !runOut.some((item) => item.name === product.name))
    .sort((a, b) => a.onHand - b.onHand || a.name.localeCompare(b.name))
    .map((product) => ({ name: product.name, value: `${product.onHand} left`, sort: 2 }));
  const reorder = [...zeros.sort((a, b) => a.name.localeCompare(b.name)), ...runs, ...lows];

  const lowSentences = products
    .filter((product) => product.onHand > 0 && product.onHand <= product.minimum)
    .map((product) => `${product.name} has ${product.onHand} left.`);
  const outNames = products.filter((product) => product.onHand === 0).map((product) => product.name);
  const estimateNames = runs.map((item) => item.name);

  return {
    onHandText: "Here is the example shop. Questions are about this same shop.",
    onHand: products.map((product) => ({ ...product })),
    receipts: receipts.map((receipt) => ({
      label: moveLabel(receipt.product, receipt.date),
      quantity: receipt.quantity,
    })),
    sales: sales.map((sale) => ({
      label: moveLabel(sale.product, sale.date),
      quantity: sale.quantity,
    })),
    soldWindow: `From ${windowText(start, end)}.`,
    runningLow: lowSentences.length > 0 ? lowSentences.join(" ") : "No product is running low.",
    outOfStock: outNames.length === 1 ? `${outNames[0]} has none left.` : `${joinNames(outNames)} have none left.`,
    runOut:
      runOut.length === 0
        ? "No product is estimated to run out within three days."
        : `${runOut.map((item) => `${item.name} might run out in about ${item.about} days.`).join(" ")} This is an estimate from past sales.`,
    runOutNames: runOut.map((item) => item.name),
    topSellers: ranked.map(([name, units], index) => ({
      label: `${index + 1}. ${name}`,
      value: `${units} sold`,
      name,
      onHand: products.find((product) => product.name === name)?.onHand ?? 0,
    })),
    reorder: reorder.map((item, index) => ({
      label: `${index + 1}. ${item.name}`,
      value: item.value,
      name: item.name,
    })),
    reorderEstimate:
      estimateNames.length === 0
        ? "No row is a run-out estimate."
        : estimateNames.length === 1
          ? `${estimateNames[0]} is an estimate from past sales.`
          : `${joinNames(estimateNames)} are estimates from past sales.`,
  };
}

export function saleDayCount(): number {
  return new Set(sales.map((sale) => sale.date)).size;
}

export function productsWithSales(): string[] {
  return [...new Set(sales.map((sale) => sale.product))];
}
