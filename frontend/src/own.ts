import { createSignal } from "solid-js";

import type { Language } from "./api.ts";
import { change, settings } from "./settings.ts";

/**
 * Whose voice is copied, each saying so on their own side. The phone remembers its owner's choice, and
 * everybody else, a guest in a room too, agrees every time.
 */
export function createOwn(props: { near: Language; far: Language; room?: string }) {
  const owner = (code: string) => !props.room && code === props.near.code;
  const [agreed, setAgreed] = createSignal<string[]>([]);
  const has = (code: string) => (owner(code) ? settings().own : agreed().includes(code));
  return {
    has,
    /** Their languages. */
    codes: () => [props.near.code, props.far.code].filter(has),
    set(code: string, on: boolean) {
      if (owner(code)) change({ own: on });
      else setAgreed((all) => [...all.filter((c) => c !== code), ...(on ? [code] : [])]);
    },
    end: () => setAgreed([]),
  };
}
