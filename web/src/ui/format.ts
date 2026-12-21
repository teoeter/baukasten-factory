// How the web UI writes money, a length of time and a time of day.

/** Money as the artboards write it: $0.64. */
export function money(usd: number): string {
  return `$${usd.toFixed(2)}`;
}

/** A length of time in the short form of a row: 36s, 1m 31s, 1h 02m. */
export function short(ms: number): string {
  const s = Math.round(ms / 1000);
  if (s < 60) {
    return `${s}s`;
  }
  const m = Math.floor(s / 60);
  if (m < 60) {
    return `${m}m ${String(s % 60).padStart(2, "0")}s`;
  }
  return `${Math.floor(m / 60)}h ${String(m % 60).padStart(2, "0")}m`;
}

/** A length of time in the long form of a chip: 6 min 12 s. */
export function long(ms: number): string {
  const s = Math.round(ms / 1000);
  if (s < 60) {
    return `${s} s`;
  }
  const m = Math.floor(s / 60);
  if (m < 60) {
    return `${m} min ${s % 60} s`;
  }
  return `${Math.floor(m / 60)} h ${m % 60} min`;
}

/** The time of day of a moment, as 12:33. timeZone is for the tests. */
export function clock(iso: string, timeZone?: string): string {
  return new Intl.DateTimeFormat("en-GB", { hour: "2-digit", minute: "2-digit", hour12: false, timeZone }).format(
    new Date(iso),
  );
}

/** A text cut to max characters, with a mark where it was cut. */
export function cut(text: string, max: number): string {
  const line = text.replace(/\s+/g, " ").trim();
  return line.length <= max ? line : `${line.slice(0, max - 1).trimEnd()}…`;
}

/** The time of day of a moment with its seconds, as 12:33:04. timeZone is for the tests. */
export function second(iso: string, timeZone?: string): string {
  return new Intl.DateTimeFormat("en-GB", {
    hour: "2-digit",
    minute: "2-digit",
    second: "2-digit",
    hour12: false,
    timeZone,
  }).format(new Date(iso));
}

/** A limit of time in words: 45 s, 20 min, 2 h. */
export function span(ms: number): string {
  const s = Math.round(ms / 1000);
  if (s < 60) {
    return `${s} s`;
  }
  const m = Math.round(s / 60);
  return m < 120 ? `${m} min` : `${Math.round(m / 60)} h`;
}

/** A list in words: "a", "a and b", "a, b and c". */
export function listOf(items: string[]): string {
  if (items.length <= 1) {
    return items.join("");
  }
  return `${items.slice(0, -1).join(", ")} and ${items[items.length - 1]}`;
}

const counts = ["no", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"];

/** A small number as a word: three. Above ten it stays a number. */
export function word(n: number): string {
  return counts[n] ?? String(n);
}

/** A number of things: 1 file, 9 files. */
export function count(n: number, one: string, many = `${one}s`): string {
  return `${n} ${n === 1 ? one : many}`;
}

/** Money without cents when it has none: $15, $1.50. For a button and a field. */
export function dollars(usd: number): string {
  return Number.isInteger(usd) ? `$${usd}` : money(usd);
}

/** How long something waits: 17 min, 22 h, 1 d 2 h. */
export function waited(since: string, now: Date): string {
  const minutes = Math.max(0, Math.floor((now.getTime() - new Date(since).getTime()) / 60000));
  if (minutes < 1) {
    return "under a minute";
  }
  if (minutes < 60) {
    return `${minutes} min`;
  }
  const hours = Math.floor(minutes / 60);
  if (hours < 24) {
    return `${hours} h`;
  }
  const rest = hours % 24;
  return rest > 0 ? `${Math.floor(hours / 24)} d ${rest} h` : `${Math.floor(hours / 24)} d`;
}
