import { createSignal } from "solid-js";

/** What this phone remembers: how the screen looks, never what was said. */
export interface Settings {
  layout: "halves" | "flip";
  /** Closes the microphone while a translation plays, so no phone treats it as a call. */
  closeMic: boolean;
  showSpeed: boolean;
}

const KEY = "talk:settings";

function stored(): Settings {
  const fallback: Settings = { closeMic: true, layout: "halves", showSpeed: false };
  try {
    return { ...fallback, ...JSON.parse(localStorage.getItem(KEY) ?? "{}") };
  } catch {
    return fallback;
  }
}

const [settings, setSettings] = createSignal(stored());
export { settings };

export function change(changes: Partial<Settings>) {
  const next = { ...settings(), ...changes };
  setSettings(next);
  try {
    localStorage.setItem(KEY, JSON.stringify(next));
  } catch {
    // Private browsing may keep nothing; the choice still holds until the page closes.
  }
}
