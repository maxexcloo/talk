/** Zero crossings of the filter each side: enough to keep speech clean, cheap enough for a phone. */
const WIDTH = 12;

/**
 * Resamples a stream of mono samples, keeping its place between pieces. A windowed sinc cuts what
 * the lower rate can't hold, which would otherwise fold back as hiss over the speech.
 */
export function resampler(from: number, to: number) {
  if (from === to) return (input: Float32Array) => input.slice();
  const step = from / to;
  const cutoff = Math.min(1, to / from);
  const reach = Math.ceil(WIDTH / cutoff);
  let held = new Float32Array(reach);
  // Where the next output sample falls in `held`.
  let at = reach;
  const weight = (x: number) => {
    const t = x * cutoff;
    if (Math.abs(t) >= WIDTH) return 0;
    const sinc = t === 0 ? 1 : Math.sin(Math.PI * t) / (Math.PI * t);
    return cutoff * sinc * (0.5 + 0.5 * Math.cos((Math.PI * t) / WIDTH));
  };
  return (input: Float32Array) => {
    const all = new Float32Array(held.length + input.length);
    all.set(held);
    all.set(input, held.length);
    const out = new Float32Array(Math.max(0, Math.ceil((all.length - reach - at) / step)));
    let made = 0;
    for (; at + reach < all.length; at += step) {
      const centre = Math.floor(at);
      let sum = 0;
      for (let i = centre - reach + 1; i <= centre + reach; i++) sum += all[i]! * weight(i - at);
      out[made++] = sum;
    }
    const drop = Math.max(0, Math.floor(at) - reach);
    held = all.slice(drop);
    at -= drop;
    return out.subarray(0, made);
  };
}
