/* One icon family for the website: a 24 grid, 1.75 stroke, round ends, drawn here so the pages need no icon package. */
const glyphs = {
  list: <><rect x="3.5" y="4.5" width="17" height="15" rx="2.5" /><path d="M3.5 9.5h17M9 9.5v10" /></>,
  search: <><circle cx="11" cy="11" r="6.5" /><path d="m20 20-4.4-4.4" /></>,
  pin: <><path d="M12 21s-6.5-5.6-6.5-11a6.5 6.5 0 0 1 13 0c0 5.4-6.5 11-6.5 11Z" /><circle cx="12" cy="10" r="2.4" /></>,
  phone: <path d="M5 4.5h3l1.5 4-2 1.5a11 11 0 0 0 6.5 6.5l1.5-2 4 1.5v3a2 2 0 0 1-2 2A16 16 0 0 1 3 6.5a2 2 0 0 1 2-2Z" />,
  board: <><rect x="3.5" y="4.5" width="17" height="15" rx="2.5" /><path d="M9.2 4.5v15M14.8 4.5v15" /></>,
  sparkle: <path d="M12 4.5c.6 4.2 2.8 6.4 7 7-4.2.6-6.4 2.8-7 7-.6-4.2-2.8-6.4-7-7 4.2-.6 6.4-2.8 7-7Z" />,
  download: <path d="M12 4v11m0 0-4-4m4 4 4-4M5 20h14" />,
  undo: <><path d="M9 14 4.5 9.5 9 5" /><path d="M4.5 9.5H14a5.5 5.5 0 0 1 0 11h-3" /></>,
  check: <path d="m5 12.5 4.2 4.2L19 7" />,
  cross: <path d="m7 7 10 10M17 7 7 17" />,
  user: <><circle cx="12" cy="8.5" r="3.5" /><path d="M5 20a7 7 0 0 1 14 0" /></>,
  clock: <><circle cx="12" cy="12" r="8.5" /><path d="M12 7.5V12l3 2" /></>,
  chat: <path d="M6.5 4.5h11a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2h-7l-4.5 3.5v-3.5a2 2 0 0 1-1.5-1.9V6.5a2 2 0 0 1 2-2Z" />,
  handoff: <path d="M5 8.5h13l-3.5-3.5M19 15.5H6l3.5 3.5" />,
  translate: <><path d="M3.5 5.5h9M8 3.5v2M5.5 5.5c.9 3.6 3.1 6.2 6 7.5" /><path d="M10.5 5.5c-.9 4-3.2 7-6.5 8.5" /><path d="m12.5 20.5 4-9 4 9M13.9 17.5h5.2" /></>,
  shield: <path d="M12 3.5 5 6.2v5.3c0 4.3 2.9 7.6 7 9 4.1-1.4 7-4.7 7-9V6.2Z" />,
  mic: <><rect x="9" y="3.5" width="6" height="11" rx="3" /><path d="M5.5 11.5a6.5 6.5 0 0 0 13 0M12 18v2.5" /></>,
  keypad: <path d="M7 6h.01M12 6h.01M17 6h.01M7 11h.01M12 11h.01M17 11h.01M7 16h.01M12 16h.01M17 16h.01M12 20.5h.01" />,
  arrow: <path d="M5 12h14m-5-5 5 5-5 5" />,
};
export type Glyph = keyof typeof glyphs;
export const Icon = ({ name }: { name: Glyph }) => <svg className="lp-icon" viewBox="0 0 24 24" aria-hidden="true" fill="none" stroke="currentColor" strokeWidth="1.75" strokeLinecap="round" strokeLinejoin="round">{glyphs[name]}</svg>;

/** Each feature's icon, the same on the home page and the features pages. */
export const featureGlyph: Record<string, Glyph> = { "import-lists": "list", "skip-tracing": "search", "leads-map": "pin", "dialer-and-sms": "phone", "crm": "board", "ai-campaigns": "sparkle", "exports": "download", "backup-and-restore": "undo" };
