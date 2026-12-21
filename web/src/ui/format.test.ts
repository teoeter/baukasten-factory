import { expect, test } from "vitest";
import { clock, count, cut, dollars, listOf, long, money, second, short, span, waited, word } from "./format";

test("a number as a word, a number of things, and money without cents", () => {
  expect([word(0), word(2), word(10), word(11)]).toEqual(["no", "two", "ten", "11"]);
  expect([count(1, "file"), count(9, "file"), count(2, "pass", "passes")]).toEqual(["1 file", "9 files", "2 passes"]);
  expect([dollars(15), dollars(1.5), dollars(0)]).toEqual(["$15", "$1.50", "$0"]);
});

test("money has two digits after the point", () => {
  expect(money(0.64)).toBe("$0.64");
  expect(money(34)).toBe("$34.00");
  expect(money(2.1267530000000003)).toBe("$2.13");
});

test("the short form of a length of time", () => {
  expect(short(0)).toBe("0s");
  expect(short(36000)).toBe("36s");
  expect(short(91000)).toBe("1m 31s");
  expect(short(127000)).toBe("2m 07s");
  expect(short(3_720_000)).toBe("1h 02m");
});

test("the long form of a length of time", () => {
  expect(long(12000)).toBe("12 s");
  expect(long(372000)).toBe("6 min 12 s");
  expect(long(3_060_000)).toBe("51 min 0 s");
  expect(long(7_500_000)).toBe("2 h 5 min");
});

test("the time of day of a moment", () => {
  expect(clock("2026-12-19T12:33:10Z", "UTC")).toBe("12:33");
  expect(clock("2026-12-19T12:33:10Z", "Europe/Zurich")).toBe("13:33");
});

test("a long text is cut to one line with a mark", () => {
  expect(cut("go install", 40)).toBe("go install");
  expect(cut("Bash: cd app &&\n  python3 - <<'E'\nimport re", 20)).toBe("Bash: cd app && pyt…");
});

test("a time of day with its seconds", () => {
  expect(second("2026-12-19T12:33:04Z", "UTC")).toBe("12:33:04");
});

test("a limit of time in words", () => {
  expect(span(45_000)).toBe("45 s");
  expect(span(1_200_000)).toBe("20 min");
  expect(span(7_200_000)).toBe("2 h");
});

test("a list in words", () => {
  expect(listOf([])).toBe("");
  expect(listOf(["Read"])).toBe("Read");
  expect(listOf(["Read", "Edit"])).toBe("Read and Edit");
  expect(listOf(["Read", "Edit", "Write"])).toBe("Read, Edit and Write");
});

test("a wait is said in minutes, hours and days", () => {
  const now = new Date("2026-12-19T12:34:00Z");
  expect(waited("2026-12-19T12:33:40Z", now)).toBe("under a minute");
  expect(waited("2026-12-19T12:17:00Z", now)).toBe("17 min");
  expect(waited("2026-12-18T14:20:00Z", now)).toBe("22 h");
  expect(waited("2026-12-18T10:31:00Z", now)).toBe("1 d 2 h");
  expect(waited("2026-12-17T12:34:00Z", now)).toBe("2 d");
});
