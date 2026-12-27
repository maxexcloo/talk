import { createSignal } from "solid-js";

import { type Language, type Note, type Reply, signedOut } from "./api.ts";
import { Audio, MicrophoneError } from "./audio/audio.ts";
import { Connection } from "./connection.ts";
import { settings } from "./settings.ts";

/** A press shorter than this is a tap or a resting hand, and starts nothing. */
const SHORTEST_MS = 300;
/** Lets go by itself before Talk's limit on one turn. */
const LONGEST_MS = 60_000;

/** What was last said: in the speaker's language, then in both. */
export interface Exchange {
  from: string;
  text: string;
  /** How much of the text is certain while it is still being said. */
  settled?: number;
  translation?: string;
}

/** How long a phrase took, in milliseconds, from letting go to its first sound on this phone. */
export interface Speed {
  total: number;
  heard: number;
  translated: number;
  spoken: number;
  /** What Talk did not spend: the trip both ways and starting to play. */
  connection: number;
  /** How long after the press the microphone was ready, which is not part of the total. */
  microphone: number;
}

/**
 * One conversation, from Start to End. Everything said lives in these signals and in the audio and
 * connection it holds, and goes when it ends.
 */
export function createConversation(other: (code: string) => Language) {
  const [phase, setPhase] = createSignal<"off" | "starting" | "on" | "paused">("off");
  const [holding, setHolding] = createSignal<string>();
  /** Sound is really coming from the microphone, which takes a moment to open. */
  const [recording, setRecording] = createSignal(false);
  const [waiting, setWaiting] = createSignal(false);
  const [playing, setPlaying] = createSignal(false);
  const [connected, setConnected] = createSignal(true);
  const [exchange, setExchange] = createSignal<Exchange>();
  /** A note, on one half or on both. */
  const [note, setNote] = createSignal<{ is: Note; on?: string }>();
  const [registers, setRegisters] = createSignal<Record<string, string>>({});

  const [speeds, setSpeeds] = createSignal<Speed[]>([]);

  let audio: Audio | undefined;
  let connection: Connection | undefined;
  let lock: WakeLockSentinel | undefined;
  let releasedAt = 0;
  /** What Talk spent on the phrase under way. */
  let spent = { heard: 0, translated: 0, spoken: 0 };
  /** Sends the turn once the press has proved to be one. */
  let hold: ReturnType<typeof setTimeout> | undefined;
  /** How long the microphone took to open for the phrase under way. */
  let opening = 0;
  let begun = false;
  let limit: ReturnType<typeof setTimeout> | undefined;
  /** Counts starts, so one overtaken while the microphone was opening gives way. */
  let run = 0;

  function reply(message: Reply) {
    switch (message.type) {
      case "working":
        // A model is loading, or busy with someone else.
        if (waiting()) setNote({ is: "loading" });
        break;
      case "caption":
        setExchange((e) => e && { ...e, text: message.text, settled: message.settled ?? 0 });
        break;
      case "translation":
        setWaiting(false);
        setExchange(
          (e) => e && { from: e.from, text: message.text, translation: message.translation },
        );
        setNote(message.doubt && { is: message.doubt });
        spent = { heard: message.heard ?? 0, translated: message.translated ?? 0, spoken: 0 };
        break;
      case "speech":
        audio?.begin(message.rate);
        spent.spoken = message.spoken ?? 0;
        setPlaying(true);
        break;
      case "spoken":
        audio?.complete();
        break;
      case "failed": {
        // A translation that could not be spoken can still be read.
        const e = exchange();
        setWaiting(false);
        if (!e?.translation) {
          setExchange(undefined);
          setNote({ is: message.reason, on: e?.from });
        }
        quiet();
        break;
      }
    }
  }

  /** Nothing plays any more, so the microphone gets ready for the next hold. */
  function quiet() {
    setPlaying(false);
    // A hold that can't have the microphone says so.
    audio?.warm().catch(() => {});
  }

  /** Something is about to play. */
  function aloud() {
    if (settings().closeMic) audio?.cool();
  }

  function shutDown() {
    run++;
    connection?.close();
    audio?.close();
    void lock?.release();
    connection = audio = lock = undefined;
    letGo();
    setWaiting(false);
    setPlaying(false);
    setConnected(true);
  }

  /** Stops for a call or another app, keeping the words; iOS needs a tap to give sound back. */
  function pause() {
    if (phase() !== "on") return;
    const unanswered = holding() || waiting();
    shutDown();
    if (unanswered) setExchange(undefined);
    setPhase("paused");
    setNote({ is: "paused" });
  }

  function end(because?: Note) {
    shutDown();
    setExchange(undefined);
    setSpeeds([]);
    setNote(because && { is: because });
    setPhase("off");
  }

  /** Starts, or carries on after a pause. Call it from a tap. */
  async function start() {
    if (phase() === "starting" || phase() === "on") return;
    const before = phase();
    const mine = ++run;
    setPhase("starting");
    setNote(undefined);
    try {
      const opened = await Audio.open(pause, quiet);
      if (mine !== run) return opened.close();
      audio = opened;
    } catch (error) {
      if (mine !== run) return;
      setPhase(before);
      setNote({ is: error instanceof MicrophoneError ? error.reason : "failed" });
      return;
    }
    connection = new Connection(
      () => new WebSocket(new URL("/api/session", location.href.replace(/^http/, "ws"))),
      {
        reply,
        connected: setConnected,
        async refused() {
          if (await signedOut()) location.reload();
        },
        sound(data) {
          const soundAt = audio?.push(data);
          if (soundAt === undefined || !releasedAt) return;
          const total = Math.round(soundAt - releasedAt);
          releasedAt = 0;
          const talk = spent.heard + spent.translated + spent.spoken;
          const connection = Math.max(0, total - talk);
          setSpeeds((all) => [...all, { ...spent, total, connection, microphone: opening }]);
        },
        lost() {
          const from = exchange()?.from;
          letGo();
          setWaiting(false);
          void audio?.finish().then(quiet);
          setExchange((e) => (e?.translation ? e : undefined));
          setNote({ is: "offline", on: from });
        },
        ended: end,
      },
    );
    setPhase("on");
    lock = await navigator.wakeLock?.request("screen").catch(() => undefined);
    if (mine !== run) void lock?.release();
  }

  function press(from: Language) {
    if (phase() !== "on" || holding() || waiting()) return;
    const to = other(from.code);
    audio!.stop();
    setPlaying(false);
    setNote(undefined);
    setHolding(from.code);
    const pressedAt = performance.now();
    const early: ArrayBuffer[] = [];
    let held = false;
    begun = false;
    const send = () => {
      if (!held || !early.length) return;
      begun = true;
      setExchange({ from: from.code, text: "" });
      connection!.begin({
        type: "talk",
        from: from.code,
        to: to.code,
        register: register(to) ?? "",
      });
      for (const frame of early) connection!.audio(frame);
    };
    hold = setTimeout(() => {
      held = true;
      send();
    }, SHORTEST_MS);
    limit = setTimeout(() => void release(), LONGEST_MS);
    audio!
      .record((frame) => {
        if (begun) return connection?.audio(frame);
        if (!early.length) {
          opening = Math.round(performance.now() - pressedAt);
          setRecording(true);
        }
        early.push(frame);
        send();
      })
      .catch((error: MicrophoneError) => {
        if (holding() !== from.code) return;
        letGo();
        setNote({ is: error.reason });
      });
  }

  /** Ends the hold, whatever comes of it. */
  function letGo() {
    clearTimeout(hold);
    clearTimeout(limit);
    setHolding(undefined);
    setRecording(false);
  }

  async function release(cancelled = false) {
    const from = holding();
    if (!from) return;
    letGo();
    if (!begun || cancelled) {
      void audio!.finish();
      if (begun) {
        connection!.cancel();
        setExchange(undefined);
      }
      setNote({ is: "short", on: from });
      return;
    }
    releasedAt = performance.now();
    setWaiting(true);
    await audio!.finish();
    aloud();
    connection?.finish();
  }

  function replay() {
    if (playing()) {
      connection?.cancel();
      audio!.stop();
      quiet();
      return;
    }
    const { from, translation } = exchange()!;
    aloud();
    if (audio!.replayable) {
      setPlaying(true);
      audio!.replay();
    } else {
      releasedAt = 0;
      connection!.begin({ type: "speak", to: other(from).code, text: translation! });
    }
  }

  const register = (language: Language) =>
    registers()[language.code] ?? language.registers?.[0]?.id;

  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") pause();
  });

  return {
    phase,
    holding,
    recording,
    waiting,
    playing,
    exchange,
    speeds,
    note: () => (phase() === "on" && !connected() ? { is: "reconnecting" as const } : note()),
    canReplay: () => phase() === "on" && !holding() && !waiting() && !!exchange()?.translation,
    register,
    /** Moves a language to its next register. */
    nextRegister(language: Language) {
      const all = language.registers!.map((r) => r.id);
      const next = all[(all.indexOf(register(language)!) + 1) % all.length]!;
      setRegisters((r) => ({ ...r, [language.code]: next }));
    },
    start,
    end: () => end(),
    press,
    release,
    replay,
  };
}

export type Conversation = ReturnType<typeof createConversation>;
