import { createSignal } from "solid-js";

import type { Language, Note, Reply } from "./api.ts";
import { Audio, MicrophoneError } from "./audio/audio.ts";
import { Connection } from "./connection.ts";

/** A press shorter than this was a tap, not speech. */
const SHORTEST_MS = 300;
/** Lets go by itself before Talk's limit on one turn. */
const LONGEST_MS = 60_000;

/** What was last said: in the speaker's language, then in both. */
export interface Exchange {
  from: string;
  text: string;
  translation?: string;
}

/**
 * One conversation, from Start to End. Everything said lives in these signals and in the audio and
 * connection it holds, and goes when it ends.
 */
export function createConversation(other: (code: string) => Language) {
  const [phase, setPhase] = createSignal<"off" | "starting" | "on" | "paused">("off");
  const [holding, setHolding] = createSignal<string>();
  const [waiting, setWaiting] = createSignal(false);
  const [playing, setPlaying] = createSignal(false);
  const [connected, setConnected] = createSignal(true);
  const [exchange, setExchange] = createSignal<Exchange>();
  /** A note, on one half or on both. */
  const [note, setNote] = createSignal<{ is: Note; on?: string }>();
  const [registers, setRegisters] = createSignal<Record<string, string>>({});

  let audio: Audio | undefined;
  let connection: Connection | undefined;
  let lock: WakeLockSentinel | undefined;
  let pressedAt = 0;
  let releasedAt = 0;
  let limit: ReturnType<typeof setTimeout> | undefined;
  /** Counts starts, so one overtaken while the microphone was opening gives way. */
  let run = 0;

  function reply(message: Reply) {
    switch (message.type) {
      case "caption":
        setExchange((e) => e && { ...e, text: message.text });
        break;
      case "translation":
        setWaiting(false);
        setExchange((e) => e && { ...e, text: message.text, translation: message.translation });
        setNote(message.doubt && { is: message.doubt });
        break;
      case "speech":
        audio?.begin(message.rate);
        setPlaying(true);
        break;
      case "spoken":
        audio?.complete();
        break;
      case "failed": {
        const from = exchange()?.from;
        setWaiting(false);
        setExchange(undefined);
        setNote({ is: message.reason, on: from });
        break;
      }
    }
  }

  function shutDown() {
    run++;
    clearTimeout(limit);
    connection?.close();
    audio?.close();
    void lock?.release();
    connection = audio = lock = undefined;
    setHolding(undefined);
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
      const opened = await Audio.open(pause, () => setPlaying(false));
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
        sound(data) {
          const heardAt = audio?.push(data);
          // The delay people feel, for measuring; it holds no words.
          if (heardAt && releasedAt)
            performance.measure("reply", { start: releasedAt, end: heardAt });
          if (heardAt) releasedAt = 0;
        },
        lost() {
          const from = exchange()?.from;
          setHolding(undefined);
          setWaiting(false);
          setPlaying(false);
          void audio?.finish();
          setExchange((e) => (e?.translation ? e : undefined));
          setNote({ is: "offline", on: from });
        },
        ended: () => end("ended"),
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
    setExchange({ from: from.code, text: "" });
    setHolding(from.code);
    pressedAt = performance.now();
    connection!.begin({
      type: "talk",
      from: from.code,
      to: to.code,
      register: register(to) ?? "",
    });
    audio!.record((frame) => connection?.audio(frame));
    limit = setTimeout(() => void release(), LONGEST_MS);
  }

  async function release(cancelled = false) {
    const from = holding();
    if (!from) return;
    clearTimeout(limit);
    releasedAt = performance.now();
    const short = releasedAt - pressedAt < SHORTEST_MS;
    setHolding(undefined);
    if (short || cancelled) {
      connection!.cancel();
      void audio!.finish();
      setExchange(undefined);
      setNote({ is: "short", on: from });
      return;
    }
    setWaiting(true);
    await audio!.finish();
    connection?.finish();
  }

  function replay() {
    if (playing()) {
      connection?.cancel();
      audio!.stop();
      setPlaying(false);
      return;
    }
    const { from, translation } = exchange()!;
    if (audio!.replayable) {
      setPlaying(true);
      audio!.replay();
    } else connection!.begin({ type: "speak", to: other(from).code, text: translation! });
  }

  const register = (language: Language) =>
    registers()[language.code] ?? language.registers?.[0]?.id;

  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") pause();
  });

  return {
    phase,
    holding,
    waiting,
    playing,
    exchange,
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
