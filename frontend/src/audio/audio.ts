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
/** How long the sound may take to come back by itself before a tap is needed. */
const RECOVER_MS = 1000;

/** Safari's say over how a page's sound is treated. */
function session(type: "auto" | "playback" | "play-and-record") {
  const { audioSession } = navigator as { audioSession?: { type: string } };
  if (audioSession) audioSession.type = type;
}

/**
 * Opens the microphone. The processing is off because echo cancelling puts Android in a call, and
 * nothing plays while someone talks.
 */
async function microphone() {
  session("play-and-record");
  try {
    return await navigator.mediaDevices.getUserMedia({
      audio: {
        autoGainControl: false,
        channelCount: 1,
        echoCancellation: false,
        noiseSuppression: false,
      },
    });
  } catch (error) {
    session("playback");
    const denied = error instanceof DOMException && error.name === "NotAllowedError";
    throw new MicrophoneError(denied ? "denied" : "microphone");
  }
}

/** An open microphone, whose capture node drops all it hears unless told to record. */
interface Microphone {
  stream: MediaStream;
  source: MediaStreamAudioSourceNode;
  capture: AudioWorkletNode;
}

/**
 * The microphone and speaker for one conversation, over one AudioContext. It must be opened from a
 * tap, which is what unlocks sound on iOS. The microphone stays warm between turns so a hold starts at
 * once, and closes while a translation plays, as an open one makes phones play it as a call.
 */
export class Audio {
  #context: AudioContext;
  #interrupted: () => void;
  #ended: () => void;
  #microphone?: Promise<Microphone>;
  /** The hold under way, which one after it replaces. */
  #hold = 0;
  #finished?: () => void;
  #sources = new Set<AudioBufferSourceNode>();
  #resample?: ReturnType<typeof resampler>;
  #next = 0;
  #started = false;
  /** The last translation's speech, kept to play again. */
  #kept: Float32Array<ArrayBuffer>[] = [];
  #complete = false;

  private constructor(context: AudioContext, interrupted: () => void, ended: () => void) {
    this.#context = context;
    this.#interrupted = interrupted;
    this.#ended = ended;
    // A call takes the sound away; opening the microphone may too, for a moment.
    context.addEventListener("statechange", () => {
      if (context.state === "running" || context.state === "closed") return;
      void context.resume().catch(() => {});
      setTimeout(() => {
        if (context.state !== "running" && context.state !== "closed") interrupted();
      }, RECOVER_MS);
    });
  }

  /** Unlocks sound and opens the microphone. */
  static async open(interrupted: () => void, ended: () => void) {
    const context = new AudioContext({ latencyHint: "interactive" });
    const audio = new Audio(context, interrupted, ended);
    try {
      await Promise.all([context.resume(), context.audioWorklet.addModule(captureUrl)]);
      await audio.warm();
      return audio;
    } catch (error) {
      audio.close();
      throw error;
    }
  }

  close() {
    this.stop();
    this.#kept = [];
    this.#hold++;
    this.cool();
    void this.#context.close();
    session("auto");
  }

  /** Opens the microphone, if it is not open, ready for the next hold. */
  warm() {
    return (this.#microphone ??= this.#open().catch((error) => {
      this.#microphone = undefined;
      throw error;
    }));
  }

  async #open(): Promise<Microphone> {
    const stream = await microphone();
    const capture = new AudioWorkletNode(this.#context, "capture", { numberOfOutputs: 0 });
    const source = this.#context.createMediaStreamSource(stream);
    source.connect(capture);
    stream.getAudioTracks()[0]!.addEventListener("ended", this.#interrupted);
    return { stream, source, capture };
  }

  /** Closes the microphone, so what plays next is media and not a call. */
  cool() {
    const closing = this.#microphone;
    this.#microphone = undefined;
    void closing?.then(
      ({ stream, source }) => {
        source.disconnect();
        for (const track of stream.getTracks()) track.stop();
        // The loudspeaker at media volume, whatever the silent switch says.
        if (!this.#microphone) session("playback");
      },
      () => {},
    );
  }

  /** Passes on speech from the first real sound until `finish`. */
  async record(frame: (frame: ArrayBuffer) => void) {
    const hold = ++this.#hold;
    const { capture } = await this.warm();
    if (hold !== this.#hold) return;
    capture.port.onmessage = ({ data }) => (data === "stopped" ? this.#finished?.() : frame(data));
    capture.port.postMessage("start");
  }

  /** Stops recording, once the last of the speech has been passed on. */
  async finish() {
    this.#hold++;
    if (!this.#microphone) return;
    const { capture } = await this.#microphone;
    await new Promise<void>((resolve) => {
      this.#finished = resolve;
      capture.port.postMessage("stop");
      // A suspended context never answers.
      setTimeout(resolve, 200);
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
