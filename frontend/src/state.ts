import { createSignal } from "solid-js";

import type { Language, Load, Note } from "./api.ts";
import type { Shown } from "./big.tsx";
import { settings } from "./settings.ts";
import type { Speed } from "./speed.tsx";
import type { Exchange } from "./words.tsx";

/** What a conversation shows: the signals it sets as it goes, and the view the app draws from them. */
export function createState(props: { near: Language; far: Language; room?: string }) {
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

  /** Nobody is talking or waits for an answer. */
  const resting = () => phase() === "on" && !holding() && !waiting();

  const view = {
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
  };

  return {
    view,
    setPhase,
    setHolding,
    setRecording,
    setWaiting,
    setPlaying,
    setConnected,
    setExchange,
    setNote,
    setLoad,
    setSpeeds,
    room,
    setRoom,
    setPartner,
    setTheirs,
    setShown,
    setBig,
  };
}
