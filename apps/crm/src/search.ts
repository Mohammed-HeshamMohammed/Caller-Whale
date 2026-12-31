/** Whether a typed search finds a record: its words in the texts, or, when it is a phone number, its digits in the phones however either is
 * written: (813) 555-0100 finds +18135550100. The server's search compares them the same way (searchDigits in services/crm-core/leads.go). */
export function textFinds(term: string, texts: unknown[], ...phones: unknown[]): boolean {
  const words = term.trim().toLowerCase();
  if (!words || [...texts, ...phones].filter(Boolean).join(" ").toLowerCase().includes(words)) return true;
  if (!/^[\d+()\-. ]+$/.test(words)) return false;
  const digits = words.replace(/\D/g, "").replace(/^1(?=\d{10}$)/, ""); // 1 before a whole US number is its country, which many lists leave out
  return digits.length > 2 && phones.some(phone => String(phone || "").replace(/\D/g, "").includes(digits));
}
