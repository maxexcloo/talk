/** Counts are in frames of 40 ms, as the microphone sends them. */
const START = 4;
const START_WITHIN = 6;
/** A gap this long may be the end, so translating starts. */
const PAUSE = 10;
/** One this long is: shorter cuts people off between clauses, and longer keeps them waiting. */
const END = 22;
/** How far back the room is judged from, which has gaps between words even in speech. */
const ROOM = 75;
/** Speech rises this far above the room, stays this far above it, and is never quieter than this. */
const RISES = 2.5;
const STAYS = 1.6;
const QUIETEST = 0.0008;

/** What somebody said in Auto, whole, to send again if they go on or were taken for the other. */
export interface Phrase {
  number: number;
  frames: ArrayBuffer[];
  /** Who had agreed to have their voice copied when it began. */
  own: string[];
}

/** Tells when somebody starts and stops talking from how loud they are against the room. */
export class Voice {
  #levels: number[] = [];
  #loud: boolean[] = [];
  #state: "quiet" | "talking" | "paused" = "quiet";

  /** Forgets the phrase under way, but not the room. */
  rest() {
    this.#state = "quiet";
    this.#loud = [];
  }

  /** `pause` comes first, then `resume` or `end`. */
  hear(frame: ArrayBuffer): "start" | "pause" | "resume" | "end" | undefined {
    const samples = new Int16Array(frame);
    let power = 0;
    for (const v of samples) power += (v / 32768) ** 2;
    const level = Math.sqrt(power / samples.length);
    this.#levels = [...this.#levels.slice(1 - ROOM), level];
    const room = this.#levels.toSorted((a, b) => a - b)[Math.floor(this.#levels.length / 20)]!;
    const factor = this.#state === "quiet" ? RISES : STAYS;
    this.#loud = [...this.#loud.slice(1 - END), level > Math.max(room * factor, QUIETEST)];
    const loud = (frames: number) => this.#loud.slice(-frames).filter(Boolean).length;
    if (this.#state === "quiet") {
      if (loud(START_WITHIN) < START) return undefined;
      this.#state = "talking";
      return "start";
    }
    // One stray knock does not hold a phrase open.
    if (this.#state === "talking") {
      if (this.#loud.length < PAUSE || loud(PAUSE) > 1) return undefined;
      this.#state = "paused";
      return "pause";
    }
    if (loud(START_WITHIN) >= START - 1) {
      this.#state = "talking";
      return "resume";
    }
    if (loud(END) > 2) return undefined;
    this.rest();
    return "end";
  }
}
