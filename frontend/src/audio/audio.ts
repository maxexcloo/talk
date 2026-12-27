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

function release(stream: MediaStream) {
  for (const track of stream.getTracks()) track.stop();
  // Media, not a call: the loudspeaker at media volume, whatever the silent switch says.
  session("playback");
}

/** One hold, which has nothing to stop until its microphone has opened. */
interface Recording {
  stop?: () => Promise<void>;
}

/**
 * The microphone and speaker for one conversation, over one AudioContext. It must be opened from a
 * tap, which is what unlocks sound on iOS. The microphone is open only while someone holds their
 * side, as an open one makes phones play everything as a call.
 */
export class Audio {
  #context: AudioContext;
  #interrupted: () => void;
  #ended: () => void;
  #recording?: Recording;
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

  /** Unlocks sound and asks for the microphone, which is let go again until someone talks. */
  static async open(interrupted: () => void, ended: () => void) {
    const context = new AudioContext({ latencyHint: "interactive" });
    try {
      const resumed = context.resume();
      release(await microphone());
      await Promise.all([resumed, context.audioWorklet.addModule(captureUrl)]);
      return new Audio(context, interrupted, ended);
    } catch (error) {
      void context.close();
      throw error;
    }
  }

  close() {
    this.stop();
    this.#kept = [];
    void this.finish();
    void this.#context.close();
    session("auto");
  }

  /** Opens the microphone and passes on speech from the first real sound. */
  async record(frame: (frame: ArrayBuffer) => void) {
    const recording: Recording = {};
    this.#recording = recording;
    const stream = await microphone();
    // Let go before the microphone was ready.
    if (this.#recording !== recording) {
      if (!this.#recording) release(stream);
      else for (const track of stream.getTracks()) track.stop();
      return;
    }
    const capture = new AudioWorkletNode(this.#context, "capture", { numberOfOutputs: 0 });
    const source = this.#context.createMediaStreamSource(stream);
    source.connect(capture);
    stream.getAudioTracks()[0]!.addEventListener("ended", this.#interrupted);
    const stopped = new Promise<void>((resolve) => {
      capture.port.onmessage = ({ data }) => (data === "stopped" ? resolve() : frame(data));
    });
    recording.stop = async () => {
      capture.port.postMessage("stop");
      // A suspended context never answers.
      await Promise.race([stopped, new Promise((resolve) => setTimeout(resolve, 200))]);
      source.disconnect();
      release(stream);
    };
  }

  /** Stops recording and closes the microphone, once the last of the speech has been passed on. */
  async finish() {
    const recording = this.#recording;
    this.#recording = undefined;
    await recording?.stop?.();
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
