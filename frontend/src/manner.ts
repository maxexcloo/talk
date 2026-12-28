import { createSignal } from "solid-js";

import type { Language } from "./api.ts";

/** How politely both people speak, in the languages that tell. */
export function createManner(props: { near: Language; far: Language }) {
  const [manner, setManner] = createSignal<string>();
  const register = (language: Language) =>
    (language.registers?.find((r) => r.id === manner()) ?? language.registers?.[0])?.id;
  return {
    register,
    /** The registers picked for the languages that have them. */
    registers: () =>
      Object.fromEntries([props.near, props.far].map((l) => [l.code, register(l) ?? ""])),
    /** Moves both people to a language's next register. */
    next(language: Language) {
      const all = language.registers!.map((r) => r.id);
      setManner(all[(all.indexOf(register(language)!) + 1) % all.length]!);
    },
  };
}
