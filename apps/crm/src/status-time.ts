// D427: when a person's shift ends, for switching them Off on their device.

/** The day and time now in a time zone: { day: "mon", minutes: 540 }. */
export function nowIn(timeZone: string | undefined, at: Date = new Date()): { day: string; minutes: number } {
  const parts = Object.fromEntries(
    new Intl.DateTimeFormat("en-US", { timeZone: timeZone || undefined, weekday: "short", hour: "2-digit", minute: "2-digit", hourCycle: "h23" })
      .formatToParts(at)
      .map(part => [part.type, part.value]),
  );
  return { day: parts.weekday.slice(0, 3).toLowerCase(), minutes: Number(parts.hour) * 60 + Number(parts.minute) };
}

/** When the person's shift ends on a day, in minutes after midnight with its grace, or null without a shift that day. */
export function shiftEnd(schedule: { days?: Record<string, string[]>; grace_minutes?: number } | null | undefined, day: string): number | null {
  const today = schedule?.days?.[day];
  if (!today || today.length < 2) return null;
  const [hours, minutes] = today[1].split(":").map(Number);
  return hours * 60 + minutes + (schedule?.grace_minutes || 0);
}

/** True when a shift's end passed between two looks on the same day: only then is the person sent Off. */
export function endPassed(before: { day: string; minutes: number } | null, now: { day: string; minutes: number }, end: number | null): boolean {
  return end != null && Boolean(before) && before!.day === now.day && before!.minutes < end && now.minutes >= end;
}
