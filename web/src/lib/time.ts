export function duration(seconds: number): string[] {
  const left = Math.max(0, Math.floor(seconds));
  return [
    Math.floor(left / 86400),
    Math.floor(left / 3600) % 24,
    Math.floor(left / 60) % 60,
    left % 60,
  ].map((n) => String(n).padStart(2, "0"));
}
export function when(
  seconds: number,
  zone: string,
  lang: string,
  includeSeconds = false,
): string {
  if (!seconds) return "—";
  return new Intl.DateTimeFormat(lang, {
    timeZone: zone,
    dateStyle: "medium",
    timeStyle: includeSeconds ? "medium" : "short",
  }).format(seconds * 1000);
}
export function dateInput(seconds: number, zone: string): string {
  if (!seconds) return "";
  const fields = new Intl.DateTimeFormat("sv-SE", {
    timeZone: zone,
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  }).formatToParts(seconds * 1000);
  const val = (key: string) =>
    fields.find((field) => field.type === key)?.value;
  return `${val("year")}-${val("month")}-${val("day")}T${val("hour")}:${val("minute")}`;
}
export function parseDateInput(input: string, zone: string): number {
  if (!input) return 0;
  const wanted = Date.parse(input + "Z") / 1000;
  let instant = wanted;
  for (let i = 0; i < 4; i++) {
    const mapped = dateInput(instant, zone);
    if (mapped === input) return instant;
    instant += wanted - Date.parse(mapped + "Z") / 1000;
  }
  throw new Error("Invalid local time");
}
