const maxDatabaseInteger = 2_147_483_647;

export function parseInteger(raw: string, min: number): number | null {
  if (!/^\d+$/.test(raw)) return null;
  const number = Number(raw);
  return Number.isSafeInteger(number) &&
    number >= min &&
    number <= maxDatabaseInteger
    ? number
    : null;
}

interface OrderLine {
  sku: string;
  qty: string;
}

export function validateOrder(customer: string, lines: OrderLine[]) {
  if (!customer.trim() || lines.length === 0) {
    return { error: "Enter a customer and at least one item." } as const;
  }
  const items = [];
  const seen = new Set<string>();
  for (const [index, line] of lines.entries()) {
    const sku = line.sku.trim();
    const qty = parseInteger(line.qty, 1);
    if (!sku || qty === null) {
      return {
        error: `Item ${index + 1} requires a SKU and a positive whole quantity.`,
      } as const;
    }
    if (seen.has(sku)) {
      return { error: `SKU ${sku} appears more than once.` } as const;
    }
    seen.add(sku);
    items.push({ sku, qty });
  }
  return { input: { customer: customer.trim(), items } } as const;
}
