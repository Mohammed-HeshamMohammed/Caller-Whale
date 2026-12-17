// The password rule on the website's side: the same rule the auth service enforces for new passwords (password.go), used to say so
// on the step that has the password field instead of after the account is sent. The service has the final word.

const SPECIAL = "^$*.[]{}()?\"!@#%&/\\,><':;|_~`=+-";

/** What a new password still needs, in the service's own words, or "" when it is fine. */
export function passwordProblem(value: string): string {
  const missing: string[] = [];
  const length = [...value].length;
  if (length < 8 || length > 4096) missing.push("8–4096 characters");
  const chars = [...value];
  if (!chars.some(c => c >= "A" && c <= "Z")) missing.push("an uppercase letter (A–Z)");
  if (!chars.some(c => c >= "a" && c <= "z")) missing.push("a lowercase letter (a–z)");
  if (!chars.some(c => c >= "0" && c <= "9")) missing.push("a number (0–9)");
  if (!chars.some(c => SPECIAL.includes(c))) missing.push("a special character, such as !, @ or #");
  return missing.length ? `Password needs ${missing.join(", ")}.` : "";
}

/** Whether an error the service sent is about the password, so the form can go back to the step that has it. */
export const isPasswordError = (message: string) => /^Password needs /.test(message) || /uppercase letter, a lowercase letter/.test(message);
