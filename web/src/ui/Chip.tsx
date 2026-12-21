import type { ReactNode } from "react";

/** What a chip says about a thing: it rests, it passed, it waits, it failed. */
export type Tone = "rest" | "ok" | "wait" | "bad";

const classOf: Record<Tone, string> = { rest: "cr", ok: "cp", wait: "cw", bad: "cf" };

/** A chip: the state of a thing in one or two words. */
export function Chip({ tone, children }: { tone: Tone; children: ReactNode }) {
  return <span className={`c ${classOf[tone]}`}>{children}</span>;
}
