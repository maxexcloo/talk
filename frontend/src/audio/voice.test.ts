import { expect, test } from "vitest";

import { Voice } from "./voice.ts";

/** What is told of a sound, given as [level, frames] pieces. */
function told(...pieces: [number, number][]) {
  const voice = new Voice();
  return pieces
    .flatMap(([level, frames]) => Array.from({ length: frames }, () => level))
    .map((level) =>
      voice.hear(Int16Array.from({ length: 640 }, (_, i) => (i % 2 ? 1 : -1) * level).buffer),
    )
    .filter(Boolean);
}

test("tells a phrase from the room", () => {
  expect(told([30, 50], [3000, 40], [30, 30])).toEqual(["start", "pause", "end"]);
  expect(told([500, 80], [2500, 40], [500, 30])).toEqual(["start", "pause", "end"]);
});

test("carries on after a breath", () => {
  expect(told([30, 50], [3000, 40], [30, 14], [3000, 40], [30, 30])).toEqual([
    "start",
    "pause",
    "resume",
    "pause",
    "end",
  ]);
});

test("ignores knocks and a steady noise", () => {
  expect(told([30, 50], [9000, 2], [30, 50])).toEqual([]);
  expect(told([30, 50], [900, 200])).toEqual(["start", "pause", "end"]);
});
