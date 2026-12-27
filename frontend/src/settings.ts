import { createSignal } from "solid-js";

/** What this phone remembers: how the screen looks and the phrases its owner saved, never what was said. */
export interface Settings {
  /** One phone in two halves, or turning round to whoever reads, or a phone each. */
  layout: "halves" | "flip" | "phones";
  /** The languages of the phone's owner and the other person, when they are not the usual two. */
  near?: string;
  far?: string;
  showSpeed: boolean;
  /** Listens by itself rather than while a side is held. */
  auto: boolean;
  /** Saved phrases by language, once they are no longer the ones it starts with. */
  phrases?: Record<string, string[]>;
}

const KEY = "talk:settings";

function stored(): Settings {
  const fallback: Settings = { auto: false, layout: "halves", showSpeed: false };
  try {
    return { ...fallback, ...JSON.parse(localStorage.getItem(KEY) ?? "{}") };
  } catch {
    return fallback;
  }
}

const [settings, setSettings] = createSignal(stored());
export { settings };

export function change(changes: Partial<Settings>) {
  // From the last change, which the signal may not show yet.
  const next = setSettings((now) => ({ ...now, ...changes }));
  try {
    localStorage.setItem(KEY, JSON.stringify(next));
  } catch {
    // Private browsing may keep nothing; the choice still holds until the page closes.
  }
}
