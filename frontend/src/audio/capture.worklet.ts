import { resampler } from "./resample.ts";

declare const sampleRate: number;
declare function registerProcessor(name: string, processor: unknown): void;
declare class AudioWorkletProcessor {
  readonly port: MessagePort;
}

/** 40 ms at the 16 kHz the recogniser hears. */
const FRAME = 640;

/**
 * Sends the microphone as 16-bit frames between "start" and "stop", then "stopped", and drops all it
 * hears otherwise. It starts with the first sample that is not zero: a microphone still warming up
 * gives exact silence.
 */
class Capture extends AudioWorkletProcessor {
  #resample?: ReturnType<typeof resampler>;
  #frame = new Int16Array(FRAME);
  #filled = 0;
  #flowing = false;

  constructor() {
    super();
    this.port.onmessage = ({ data }) => {
      if (data === "start") {
        this.#resample = resampler(sampleRate, 16000);
        this.#filled = 0;
        this.#flowing = false;
        return;
      }
      this.#resample = undefined;
      if (this.#filled) this.#post(this.#frame.slice(0, this.#filled));
      this.port.postMessage("stopped");
    };
  }

  #post(frame: Int16Array) {
    this.#filled = 0;
    this.port.postMessage(frame.buffer, [frame.buffer]);
  }

  process([input]: Float32Array[][]) {
    if (!this.#resample) return true;
    const channel = input?.[0];
    this.#flowing ||= !!channel?.some((sample) => sample !== 0);
    if (this.#flowing && channel)
      for (const sample of this.#resample(channel)) {
        this.#frame[this.#filled++] = Math.max(-1, Math.min(1, sample)) * 32767;
        if (this.#filled === FRAME) this.#post(this.#frame.slice());
      }
    return true;
  }
}

registerProcessor("capture", Capture);
