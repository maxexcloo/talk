import { createSignal, flush, latest } from "solid-js";

import { type Language, type Load, type Note, type Reply, signedOut, type Talk } from "./api.ts";
import { Audio, MicrophoneError } from "./audio/audio.ts";
import { type Phrase, Voice } from "./audio/voice.ts";
import type { Shown } from "./big.tsx";
import { Connection } from "./connection.ts";
import { createManner } from "./manner.ts";
import { createOwn } from "./own.ts";
import { change, names, settings } from "./settings.ts";
import type { Speed } from "./speed.tsx";
import type { Exchange } from "./words.tsx";

/** A press shorter than this is a tap or a resting hand, and starts nothing. */
const SHORTEST_MS = 300;
/** Lets go by itself before Talk's limit on one turn. */
const LONGEST_MS = 60_000;
/** Sound kept from before someone is heard to start, in frames of 40 ms. */
const BEFORE = 10;

/**
 * One conversation, from Start to End. Everything said lives in these signals and in the audio and
 * connection it holds, and goes when it ends.
 */
export function createConversation(props: { near: Language; far: Language; room?: string }) {
  const other = (code: string) => (code === props.near.code ? props.far : props.near);
  /** Whether the other person has a phone of their own: a guest's link names a room. */
  const apart = () => !!props.room || settings().layout === "phones";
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
  /** The model that is loading. */
  const [load, setLoad] = createSignal<Load>();

  const manner = createManner(props);
  const own = createOwn(props);
  const [speeds, setSpeeds] = createSignal<Speed[]>([]);

  /** The room's secret name. A new one does not read back at once, so use what setting it returns. */
  const [room, setRoom] = createSignal<string>();
  /** The other phone is in the room. */
  const [partner, setPartner] = createSignal(false);
  /** What was last said on the other phone. */
  const [theirs, setTheirs] = createSignal<{ text: string; translation: string }>();

  /** The last translation on this phone. */
  const [shown, setShown] = createSignal<Shown>();
  /** The one that fills the screen, whatever is said meanwhile. */
  const [big, setBig] = createSignal<Shown>();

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
  /** Counts phrases, so Talk knows one it is sent again. */
  let phrases = 0;
  /** Auto's phrase under way. */
  let phrase: Phrase | undefined;
  /** The one that was answered last. */
  let answered: Phrase | undefined;
  const voice = new Voice();
  /** What came back in a pause that may not be the end, until it is. */
  let early: (() => void)[] | undefined;
  /** What the other phone sent while this one's person talks, to play once they stop. */
  let later: (() => void)[] = [];
  /** The rest of what is playing is not wanted. */
  let cut = false;
  /** Auto is listening, or waits for an answer. */
  let attending = false;
  /** Counts starts, so one overtaken while the microphone was opening gives way. */
  let run = 0;

  /** Plays what the other phone's person said, once this one's has stopped talking. */
  function hearThem(step: () => void) {
    if (recording() || later.length) later.push(step);
    else step();
  }

  function replyTheirs(message: Reply) {
    switch (message.type) {
      case "translation":
        setTheirs({ text: message.text, translation: message.translation });
        setShown({ text: message.translation, near: true });
        setNote(message.doubt && { is: message.doubt });
        break;
      case "speech":
        hearThem(() => {
          ignore();
          attending = true;
          cut = false;
          audio?.cool();
          audio?.begin(message.rate);
          setPlaying(true);
        });
        break;
      case "spoken":
        hearThem(() => !cut && audio?.complete());
        break;
    }
  }

  function reply(message: Reply) {
    if (message.theirs) return replyTheirs(message);
    if (early && !["ready", "working", "loading", "speaker", "caption"].includes(message.type)) {
      early.push(() => reply(message));
      return;
    }
    switch (message.type) {
      case "partner":
        setPartner(message.here);
        setNote(message.here || !props.room ? undefined : { is: "away" });
        break;
      case "speaker":
        // Someone else in the room, whose own phone hears them.
        if (apart() && message.from !== props.near.code) break;
        setNote(undefined);
        // Someone who went on after a pause keeps the words so far until the new ones come.
        setExchange((e) =>
          e?.from === message.from && !e.translation ? e : { from: message.from, text: "" },
        );
        if (recording()) setHolding(message.from);
        else setWaiting(true);
        break;
      case "loading":
        setLoad(message.model && message);
        break;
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
        setShown({ text: message.translation, near: latest(exchange)?.from !== props.near.code });
        setNote(message.doubt && { is: message.doubt });
        if (settings().auto && !apart()) {
          answered = phrase;
          audio?.cool();
        }
        spent = { heard: message.heard ?? 0, translated: message.translated ?? 0, spoken: 0 };
        break;
      case "speech":
        audio?.begin(message.rate);
        spent.spoken = message.spoken ?? 0;
        setPlaying(true);
        break;
      case "spoken":
        if (!apart()) audio?.complete();
        else if (!playing()) quiet();
        break;
      case "failed": {
        // A translation that could not be spoken can still be read.
        const e = exchange();
        setWaiting(false);
        // Auto hears the room as well, which nobody need be told.
        if (!e?.translation && !(settings().auto && message.reason === "silent")) {
          setExchange(undefined);
          setNote({ is: message.reason, on: e?.from });
        }
        if (!playing()) quiet();
        break;
      }
    }
  }

  /** Nothing plays any more, so the microphone gets ready for the next hold. */
  function quiet() {
    setPlaying(false);
    // A hold that can't have the microphone says so.
    audio?.warm().catch(() => {});
    attending = false;
    attend();
  }

  /** What asks Talk to interpret what a person says, or the text given. */
  const talk = (from: string, phrase: number, more?: Partial<Talk>) => ({
    type: "talk" as const,
    from,
    to: other(from).code,
    phrase,
    registers: manner.registers(),
    own: own.codes(),
    names: names(props.near.code, props.far.code),
    ...more,
  });

  /** Auto: waits for somebody to talk, and sends what they say. */
  function attend() {
    // What was just set only reads back after this.
    flush();
    if (!settings().auto || phase() !== "on" || attending) return;
    attending = true;
    voice.rest();
    const before: ArrayBuffer[] = [];
    // Whoever did not speak last most likely does now.
    const last = exchange()?.from;
    const from = last && !apart() ? other(last) : props.near;
    let talking = false;
    const begin = () => {
      connection!.begin(talk(from.code, phrase!.number, { either: true, own: phrase!.own }));
      for (const frame of phrase!.frames) connection!.audio(frame);
    };
    const finish = async () => {
      clearTimeout(limit);
      if (holding()) setWaiting(true);
      letGo();
      await audio?.finish();
      const answer = early;
      early = undefined;
      for (const step of answer ?? []) {
        step();
        flush();
      }
      catchUp();
    };
    const hear = (frame: ArrayBuffer) => {
      const change = voice.hear(frame);
      if (!talking) {
        before.push(frame);
        if (before.length > BEFORE) before.shift();
        if (change !== "start") return;
        talking = true;
        phrase = { number: ++phrases, frames: before, own: own.codes() };
        setRecording(true);
        begin();
        limit = setTimeout(() => {
          connection?.finish();
          void finish();
        }, LONGEST_MS);
        return;
      }
      phrase!.frames.push(frame);
      switch (change) {
        case "pause":
          // The answer is on its way by the time the pause proves to be the end.
          releasedAt = performance.now();
          early = [];
          connection!.finish();
          break;
        case "resume":
          early = undefined;
          connection!.cancel();
          begin();
          break;
        case "end":
          void finish();
          break;
        default:
          if (!early) connection!.audio(frame);
      }
    };
    audio!.record(hear).catch((error: MicrophoneError) => setNote({ is: error.reason }));
  }

  /** Stops Auto listening, dropping what it was hearing. */
  function ignore() {
    if (!attending) return;
    attending = false;
    early = undefined;
    if (recording()) connection?.cancel();
    letGo();
    void audio?.finish();
  }

  function shutDown(ended = false) {
    run++;
    later = [];
    setPartner(false);
    attending = false;
    early = undefined;
    phrase = answered = undefined;
    connection?.close(ended);
    audio?.close();
    void lock?.release();
    connection = audio = lock = undefined;
    letGo();
    setWaiting(false);
    setPlaying(false);
    setLoad(undefined);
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
    shutDown(true);
    setExchange(undefined);
    setTheirs(undefined);
    setShown(undefined);
    setBig(undefined);
    own.end();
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
    const name = setRoom(before === "off" ? (props.room ?? crypto.randomUUID()) : room()!);
    const url = new URL("api/session", location.href.replace(/^http/, "ws"));
    if (apart()) url.searchParams.set("room", name);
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
    connection = new Connection(() => new WebSocket(url), {
      reply,
      connected(is) {
        setConnected(is);
        if (!is) setLoad(undefined);
      },
      async refused() {
        if (await signedOut()) location.reload();
      },
      sound: function sound(data) {
        if (apart()) return hearThem(() => void (cut || audio?.push(data)));
        if (early) {
          early.push(() => sound(data));
          return;
        }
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
        early = undefined;
        letGo();
        setWaiting(false);
        void audio?.finish().then(quiet).then(catchUp);
        setExchange((e) => (e?.translation ? e : undefined));
        setNote({ is: "offline", on: from });
      },
      ended: end,
    });
    setPhase("on");
    attend();
    lock = await navigator.wakeLock?.request("screen").catch(() => undefined);
    if (mine !== run) void lock?.release();
  }

  function press(from: Language) {
    if (phase() !== "on" || settings().auto || holding() || waiting()) return;
    audio!.stop();
    cut = true;
    setPlaying(false);
    setNote(undefined);
    setHolding(from.code);
    const request = talk(from.code, ++phrases);
    const pressedAt = performance.now();
    const first: ArrayBuffer[] = [];
    let held = false;
    begun = false;
    const send = () => {
      if (!held || !first.length) return;
      begun = true;
      setExchange({ from: from.code, text: "" });
      connection!.begin(request);
      for (const frame of first) connection!.audio(frame);
    };
    hold = setTimeout(() => {
      held = true;
      send();
    }, SHORTEST_MS);
    limit = setTimeout(() => void release(), LONGEST_MS);
    audio!
      .record((frame) => {
        if (begun) return connection?.audio(frame);
        if (!first.length) {
          opening = Math.round(performance.now() - pressedAt);
          setRecording(true);
        }
        first.push(frame);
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

  /** Plays what the other phone sent meanwhile, now that nobody talks here. */
  function catchUp() {
    flush();
    const steps = later;
    later = [];
    for (const step of steps) step();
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
      catchUp();
      return;
    }
    releasedAt = performance.now();
    setWaiting(true);
    await audio!.finish();
    if (!apart()) audio?.cool();
    connection?.finish();
    catchUp();
  }

  /** Auto took one person for the other, so their phrase is interpreted the other way. */
  function swap() {
    const to = exchange()!.from;
    const from = other(to).code;
    ignore();
    audio!.stop();
    setPlaying(false);
    setNote(undefined);
    setExchange({ from, text: "" });
    setWaiting(true);
    attending = true;
    releasedAt = 0;
    phrase = answered!;
    connection!.begin(talk(from, phrase.number, { own: phrase.own }));
    for (const frame of phrase.frames) connection!.audio(frame);
    connection!.finish();
  }

  /** Says one of the near person's saved phrases, starting first if need be. Call it from a tap. */
  async function say(text: string) {
    await start();
    flush();
    if (phase() !== "on") return;
    ignore();
    letGo();
    audio!.stop();
    cut = true;
    setPlaying(false);
    setNote(undefined);
    setExchange({ from: props.near.code, text });
    setWaiting(true);
    attending = true;
    releasedAt = 0;
    // There is no speech to interpret the other way.
    phrase = answered = undefined;
    if (!apart()) audio!.cool();
    connection!.begin(talk(props.near.code, ++phrases, { text }));
    connection!.finish();
    catchUp();
  }

  function replay() {
    if (playing()) {
      if (apart()) cut = true;
      else connection?.cancel();
      audio!.stop();
      quiet();
      return;
    }
    if (apart()) {
      if (!audio!.replayable) return;
      ignore();
      attending = true;
      audio!.cool();
      setPlaying(true);
      audio!.replay();
      return;
    }
    const { from, translation } = exchange()!;
    ignore();
    attending = true;
    audio!.cool();
    if (audio!.replayable) {
      setPlaying(true);
      audio!.replay();
    } else {
      releasedAt = 0;
      connection!.begin({ type: "speak", from, to: other(from).code, text: translation! });
    }
  }

  /** Nobody is talking or waits for an answer. */
  const resting = () => phase() === "on" && !holding() && !waiting();

  document.addEventListener("visibilitychange", () => {
    if (document.visibilityState === "hidden") pause();
  });

  return {
    phase,
    apart,
    partner,
    theirs,
    /** Where the other phone joins, for its camera to read. */
    link: () =>
      `${new URL("guest/", location.href).href}#${room()}/${props.far.code}/${props.near.code}`,
    holding,
    recording,
    waiting,
    playing,
    exchange,
    speeds,
    note: () => (phase() === "on" && !connected() ? { is: "reconnecting" as const } : note()),
    /** The model that is loading, unless there is something else to tell. */
    loading: () => (!note() || note()!.is === "loading" ? load() : undefined),
    canReplay: () => resting() && !!(apart() ? theirs() : exchange())?.translation,
    canShowBig: () => resting() && !!shown() && (apart() || !!exchange()?.translation),
    big,
    /** Fills the screen with the last translation, or stops. */
    showBig: (on: boolean) => setBig(on ? shown() : undefined),
    /** Whether a saved phrase has somewhere to go. */
    canSay: () => phase() !== "starting" && !holding() && (!apart() || partner()),
    say,
    register: manner.register,
    /** Moves both people to a language's next register. */
    nextRegister: manner.next,
    start,
    end: () => end(),
    press,
    release,
    replay,
    canSwap: () => settings().auto && !apart() && !!answered,
    swap,
    /** Whether this person's voice is copied. */
    own: (language: Language) => own.has(language.code),
    /** Copies this person's voice, or stops. */
    toggleOwn({ code }: Language) {
      const using = own.has(code);
      own.set(code, !using);
      if (using) {
        connection?.disown(code);
        for (const said of [phrase, answered])
          if (said) said.own = said.own.filter((c) => c !== code);
      }
      setNote(using ? undefined : { is: "own", on: code });
    },
    /** Moves between Hold and Auto. */
    nextMode() {
      if (holding() || waiting()) return;
      ignore();
      change({ auto: !settings().auto });
      if (!playing()) attend();
    },
  };
}

export type Conversation = ReturnType<typeof createConversation>;
