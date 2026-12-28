import { createSignal } from "solid-js";

/** What this phone remembers: how the screen looks and the phrases and names its owner saved, never what was said. */
export interface Settings {
  /** One phone in two halves, or turning round to whoever reads, or a phone each. */
  layout: "halves" | "flip" | "phones";
  /** The languages of the phone's owner and the other person, when they are not the usual two. */
  near?: string;
  far?: string;
  showSpeed: boolean;
  /** Translations copy the owner's voice: the choice, never the sound. */
  own: boolean;
  /** Listens by itself rather than while a side is held. */
  auto: boolean;
  /** Saved phrases by language, once they are no longer the ones it starts with. */
  phrases?: Record<string, string[]>;
  /** People and places, each as its spellings by language. */
  names: Record<string, string>[];
}

const KEY = "talk:settings";

function stored(): Settings {
  const fallback: Settings = {
    auto: false,
    layout: "halves",
    names: [],
    own: false,
    showSpeed: false,
  };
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

/** The listed names as two languages spell them. */
export function names(...codes: [string, string]) {
  return settings()
    .names.map((name) => Object.fromEntries(codes.map((code) => [code, name[code] ?? ""])))
    .filter((name) => codes.some((code) => name[code]));
}
