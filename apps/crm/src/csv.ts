/** A cell a spreadsheet would run: = + - @ first (after any spaces), or a tab or a carriage return first. The server reads cells the same
 * way (formulaLike in services/crm-core/protect.go). A plain number or a phone number with its sign runs nothing. */
const formulaLike = (text: string) => /^[\t\r]|^ *[=+\-@]/.test(text) && !/^ *[+-]?[\d ().-]+$/.test(text);

/** Rows as a CSV that is safe to open in a spreadsheet. A lead's name comes from a list someone else made: one that reads as a formula
 * would run on the computer of whoever opens the file, so it is kept as text. */
export function csvText(rows: unknown[][]): string {
  const cell = (value: unknown) => {
    const text = String(value ?? "");
    return `"${(formulaLike(text) ? "'" + text : text).replaceAll('"', '""')}"`;
  };
  return rows.map(row => row.map(cell).join(",")).join("\r\n");
}
