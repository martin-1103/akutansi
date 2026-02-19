const idFormatter = new Intl.NumberFormat("id-ID", {
  minimumFractionDigits: 2,
  maximumFractionDigits: 2,
});

/**
 * Format number as Indonesian: 1.500.000,00
 * Negative numbers shown in parentheses.
 * Returns { text: string, isNegative: boolean } for conditional red styling.
 */
export function formatIDR(
  value: number | string,
): { text: string; isNegative: boolean } {
  const num = typeof value === "string" ? parseFloat(value) : value;
  if (isNaN(num) || num === 0) return { text: "0,00", isNegative: false };

  const isNegative = num < 0;
  const formatted = idFormatter.format(Math.abs(num));

  return {
    text: isNegative ? `(${formatted})` : formatted,
    isNegative,
  };
}
