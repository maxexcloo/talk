import { resampler } from "./resample.ts";

declare const sampleRate: number;
declare function registerProcessor(name: string, processor: unknown): void;
declare class AudioWorkletProcessor {
  readonly port: MessagePort;
}

/** 40 ms at the 16 kHz the recogniser hears. */
const FRAME = 640;

/** Sends 16-bit frames while a button is held: "start" and "stop" in, frames and "stopped" out. */
class Capture extends AudioWorkletProcessor {
  #resample?: ReturnType<typeof resampler>;
  #frame = new Int16Array(FRAME);
  #filled = 0;

  constructor() {
    super();
    this.port.onmessage = ({ data }) => {
      if (data === "start") {
        this.#resample = resampler(sampleRate, 16000);
        this.#filled = 0;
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
    const channel = input?.[0];
    if (this.#resample && channel)
      for (const sample of this.#resample(channel)) {
        this.#frame[this.#filled++] = Math.max(-1, Math.min(1, sample)) * 32767;
        if (this.#filled === FRAME) this.#post(this.#frame.slice());
      }
    return true;
  }
}

registerProcessor("capture", Capture);
