import { expect, test } from "vitest";

import { resampler } from "./resample.ts";

/** A tone resampled in uneven pieces, as a browser delivers it. */
function run(from: number, to: number, hertz: number, piece: number) {
  const resample = resampler(from, to);
  const out: number[] = [];
  for (let at = 0; at < from; at += piece)
    out.push(
      ...resample(
        Float32Array.from({ length: Math.min(piece, from - at) }, (_, i) =>
          Math.sin((2 * Math.PI * hertz * (at + i)) / from),
        ),
      ),
    );
  return out;
}
const level = (samples: number[]) =>
  Math.sqrt(samples.reduce((s, v) => s + v * v, 0) / samples.length);

test.each([
  [48000, 16000, 128],
  [44100, 16000, 128],
  [44100, 48000, 4096],
])("%i Hz to %i Hz keeps a voice's pitch, level and length", (from, to, piece) => {
  const out = run(from, to, 440, piece);
  expect(Math.abs(out.length - to)).toBeLessThan(to / 100);
  const delay = out.length > 0 ? 0 : 1;
  const error = out
    .slice(200, -200)
    .map((v, i) => v - Math.sin((2 * Math.PI * 440 * (i + 200 + delay)) / to));
  expect(level(error)).toBeLessThan(0.02);
});

test("sounds above the lower rate are cut, not folded back", () => {
  expect(level(run(48000, 16000, 11000, 128).slice(200))).toBeLessThan(0.02);
});
