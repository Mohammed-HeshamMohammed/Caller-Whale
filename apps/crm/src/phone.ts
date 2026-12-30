export function phoneNumberKey(value) {
  const digits = String(value || "").replace(/\D/g, "");
  return digits.length === 10 && !String(value).trim().startsWith("+") ? "1" + digits : digits;
}

export function validPhoneNumber(value) {
  const number = String(value || "").trim();
  const digits = number.replace(/\D/g, "");
  return digits.length >= 7 && digits.length <= 15 && /^\+?[\d ()-]+$/.test(number);
}

/** A US or Canadian number the way people write it, "(813) 555-0100", however the list had it; any other, and one shown in part, as it is. */
export function phoneShown(value) {
  const us = /^1?(\d{3})(\d{3})(\d{4})$/.exec(/^[+\d ().-]+$/.test(value || "") ? value.replace(/\D/g, "") : "");
  return us ? `(${us[1]}) ${us[2]}-${us[3]}` : value || "";
}
