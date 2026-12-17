// The agency's own handoff form, on the screen side: the same rules the server checks (crm-core handoff_form.go). Three kinds of question:
// yes or no, multiple choice (one answer or several) and a text box (short or long). Any question can be required, and a question can
// show only after a certain answer to an earlier yes-or-no or multiple-choice question. A hidden question is never required.

export type QuestionKind = "yesno" | "choice" | "text";
export type FormQuestion = {
  id: string;
  kind: QuestionKind;
  label: string;
  required: boolean;
  many?: boolean;
  long?: boolean;
  options?: string[];
  show_if?: { question: string; answer: string } | null;
};
/** An answer: "yes" or "no", the choices picked, or the text typed. */
export type Answer = string | string[];
export type Answers = Record<string, Answer>;

export const KIND_NAMES: Record<QuestionKind, string> = { yesno: "Yes or no", choice: "Multiple choice", text: "Text box" };

/** A new question of a kind, with an id no other question has. */
export function newQuestion(kind: QuestionKind, taken: string[] = []): FormQuestion {
  let id = "";
  do id = "q" + Math.random().toString(36).slice(2, 8);
  while (taken.includes(id));
  return { id, kind, label: "", required: false, ...(kind === "choice" ? { many: false, options: ["", ""] } : {}), ...(kind === "text" ? { long: false } : {}) };
}

/** An answer as words: nothing given is an empty list. */
export function answerWords(answer: Answer | undefined): string[] {
  if (Array.isArray(answer)) return answer.map(item => item.trim()).filter(Boolean);
  return typeof answer === "string" && answer.trim() ? [answer.trim()] : [];
}

/** The questions shown for these answers: one that depends on an earlier answer shows only after it. */
export function shownQuestions(form: FormQuestion[], answers: Answers): FormQuestion[] {
  const shown: FormQuestion[] = [];
  const given: Record<string, string[]> = {};
  for (const question of form) {
    if (question.show_if && !(given[question.show_if.question] || []).includes(question.show_if.answer)) continue;
    shown.push(question);
    given[question.id] = answerWords(answers[question.id]);
  }
  return shown;
}

/** The shown required questions still unanswered, by their words. */
export function missingAnswers(form: FormQuestion[], answers: Answers): string[] {
  return shownQuestions(form, answers)
    .filter(question => question.required && answerWords(answers[question.id]).length === 0)
    .map(question => question.label);
}

/** The answers in words, one line per answered question, as the closer reads them. */
export function answersInWords(form: FormQuestion[], answers: Answers): string {
  return shownQuestions(form, answers)
    .map(question => {
      const words = answerWords(answers[question.id]);
      if (!words.length) return "";
      const said = question.kind === "yesno" ? (words[0] === "yes" ? "Yes" : "No") : words.join(", ");
      return `${question.label}: ${said}`;
    })
    .filter(Boolean)
    .join("\n");
}

/** Only the answers to shown questions, as the server keeps them. */
export function shownAnswers(form: FormQuestion[], answers: Answers): Answers {
  const out: Answers = {};
  for (const question of shownQuestions(form, answers)) if (answerWords(answers[question.id]).length) out[question.id] = answers[question.id];
  return out;
}

/** What is wrong with a form before it is saved, or "" when it is fine. Same rules as the server. */
export function formProblem(form: FormQuestion[]): string {
  if (form.length > 40) return "A form has up to 40 questions.";
  const before: FormQuestion[] = [];
  for (const [index, question] of form.entries()) {
    const n = index + 1;
    if (!question.label.trim()) return `Question ${n} needs its words.`;
    if (question.label.trim().length > 200) return `Question ${n} is up to 200 characters.`;
    if (question.kind === "choice") {
      const options = (question.options || []).map(option => option.trim()).filter(Boolean);
      if (options.length < 2 || options.length > 20) return `Question ${n} needs 2 to 20 choices.`;
      if (new Set(options).size !== options.length) return `Question ${n} has the same choice twice.`;
    }
    if (question.show_if) {
      const earlier = before.find(item => item.id === question.show_if?.question);
      if (!earlier || earlier.kind === "text") return `Question ${n} can only depend on a yes-or-no or multiple-choice question above it.`;
      const allowed = earlier.kind === "yesno" ? ["yes", "no"] : (earlier.options || []).map(option => option.trim());
      if (!allowed.includes(question.show_if.answer)) return `Question ${n}: choose when it shows.`;
    }
    before.push(question);
  }
  return "";
}

/** A form cleaned for saving: words trimmed, empty choices dropped. */
export function cleanForm(form: FormQuestion[]): FormQuestion[] {
  return form.map(question => ({
    ...question,
    label: question.label.trim(),
    ...(question.kind === "choice" ? { options: (question.options || []).map(option => option.trim()).filter(Boolean) } : {}),
    show_if: question.show_if || undefined,
  }));
}
