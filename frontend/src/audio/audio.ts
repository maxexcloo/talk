// oxlint-disable-next-line import/default -- Vite makes the default export, the built file's address.
import captureUrl from "./capture.worklet.ts?worker&url";
import { resampler } from "./resample.ts";

/** Why the microphone could not be opened. */
export class MicrophoneError extends Error {
  constructor(readonly reason: "denied" | "microphone") {
    super(reason);
  }
}

/** How far ahead speech is scheduled, to ride out uneven arrival. */
const LEAD_SECONDS = 0.06;

/**
 * The microphone and speaker for one conversation, over one AudioContext. It must be opened from a
 * tap, which is what unlocks sound on iOS, and stays open so holding a button starts at once.
 */
export class Audio {
  #context: AudioContext;
  #stream: MediaStream;
  #capture: AudioWorkletNode;
  #frame?: (frame: ArrayBuffer) => void;
  #stopped?: () => void;
  #sources = new Set<AudioBufferSourceNode>();
  #resample?: ReturnType<typeof resampler>;
  #next = 0;
  #started = false;
  /** The last translation's speech, kept to play again. */
  #kept: Float32Array<ArrayBuffer>[] = [];
  #complete = false;
  #ended: () => void;

  private constructor(
    context: AudioContext,
    stream: MediaStream,
    capture: AudioWorkletNode,
    interrupted: () => void,
    ended: () => void,
  ) {
    this.#context = context;
    this.#stream = stream;
    this.#capture = capture;
    this.#ended = ended;
    capture.port.onmessage = ({ data }) => {
      if (data !== "stopped") return this.#frame?.(data);
      this.#frame = undefined;
      this.#stopped?.();
    };
    // A phone call takes the microphone, and iOS then suspends the sound too.
    for (const track of stream.getAudioTracks()) {
      track.addEventListener("ended", interrupted);
      track.addEventListener("mute", interrupted);
    }
    context.addEventListener("statechange", () => {
      if (context.state !== "running" && context.state !== "closed") interrupted();
    });
  }

  static async open(interrupted: () => void, ended: () => void) {
    // Plays through the speaker with the silent switch on (Safari).
    const session = (navigator as { audioSession?: { type: string } }).audioSession;
    if (session) session.type = "play-and-record";
    const context = new AudioContext({ latencyHint: "interactive" });
    let stream: MediaStream | undefined;
    try {
      const resumed = context.resume();
      // Echo cancelling makes phones play as in a call, quiet and thin, and nothing plays while
      // someone talks.
      stream = await navigator.mediaDevices.getUserMedia({
        audio: { autoGainControl: true, channelCount: 1, echoCancellation: false },
      });
      await Promise.all([resumed, context.audioWorklet.addModule(captureUrl)]);
      const capture = new AudioWorkletNode(context, "capture", { numberOfOutputs: 0 });
      context.createMediaStreamSource(stream).connect(capture);
      return new Audio(context, stream, capture, interrupted, ended);
    } catch (error) {
      for (const track of stream?.getTracks() ?? []) track.stop();
      void context.close();
      if (stream) throw error;
      const denied = error instanceof DOMException && error.name === "NotAllowedError";
      throw new MicrophoneError(denied ? "denied" : "microphone");
    }
  }

  close() {
    this.stop();
    this.#frame = undefined;
    this.#kept = [];
    for (const track of this.#stream.getTracks()) track.stop();
    void this.#context.close();
  }

  record(frame: (frame: ArrayBuffer) => void) {
    this.#frame = frame;
    this.#capture.port.postMessage("start");
  }

  /** Stops recording, once the last of the speech has been passed on. */
  finish() {
    return new Promise<void>((resolve) => {
      this.#stopped = resolve;
      this.#capture.port.postMessage("stop");
    });
  }

  /** Starts a new piece of speech at a rate, in place of any other. */
  begin(rate: number) {
    this.stop();
    this.#kept = [];
    this.#complete = false;
    this.#started = false;
    this.#resample = resampler(rate, this.#context.sampleRate);
  }

  /** Plays the next 16-bit samples, and returns when they are heard if they are the first. */
  push(data: ArrayBuffer): number | undefined {
    const samples = Float32Array.from(new Int16Array(data), (v) => v / 32768);
    const piece = new Float32Array(this.#resample!(samples));
    if (!piece.length) return undefined;
    this.#kept.push(piece);
    const at = this.#play(piece);
    if (this.#started) return undefined;
    this.#started = true;
    const delay = at - this.#context.currentTime + (this.#context.outputLatency || 0);
    return performance.now() + delay * 1000;
  }

  /** All of the speech has arrived. */
  complete() {
    this.#complete = true;
    if (!this.#sources.size) this.#ended();
  }

  /** Whether the whole of the last speech is here to play again. */
  get replayable() {
    return this.#complete && this.#kept.length > 0;
  }

  replay() {
    this.stop();
    for (const piece of this.#kept) this.#play(piece);
  }

  stop() {
    const playing = [...this.#sources];
    this.#sources.clear();
    for (const source of playing) source.stop();
    this.#next = 0;
  }

  #play(piece: Float32Array<ArrayBuffer>) {
    const context = this.#context;
    const buffer = context.createBuffer(1, piece.length, context.sampleRate);
    buffer.copyToChannel(piece, 0);
    const source = context.createBufferSource();
    source.buffer = buffer;
    source.connect(context.destination);
    if (this.#next < context.currentTime) this.#next = context.currentTime + LEAD_SECONDS;
    const at = this.#next;
    source.start(at);
    this.#next += buffer.duration;
    this.#sources.add(source);
    source.addEventListener("ended", () => {
      if (this.#sources.delete(source) && !this.#sources.size && this.#complete) this.#ended();
    });
    return at;
  }
}
