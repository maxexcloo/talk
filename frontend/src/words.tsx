import { Show } from "solid-js";

import type { Language } from "./api.ts";
import type { Conversation } from "./conversation.ts";
import { Loading } from "./loading.tsx";
import { settings } from "./settings.ts";

/** What was last said: in the speaker's language, then in both. */
export interface Exchange {
  from: string;
  text: string;
  /** How much of the text is certain while it is still being said. */
  settled?: number;
  translation?: string;
}

/**
 * Large while there is little to read, and never too small to: `room` is 1 for half a screen and 2 for
 * a whole one.
 */
export function size(text: string, room: 1 | 2) {
  // Hangul, kana and Chinese characters are nearly twice as wide as letters.
  const length = text.length + 0.7 * (text.match(/[\u1100-\uffdc]/g)?.length ?? 0);
  if (room === 2 && length <= 100) return "text-3xl font-semibold text-balance";
  if (length <= 100 * room) return "text-2xl font-semibold text-balance";
  return length <= 240 * room ? "text-xl font-semibold" : "text-base font-semibold";
}

/** What one person reads: their own words as they speak, or the other's in their language. */
export function Words(props: { language: Language; conversation: Conversation; large?: boolean }) {
  const c = () => props.conversation;
  const mine = () => c().exchange()?.from === props.language.code;
  const said = () => (mine() ? c().exchange()?.text : c().exchange()?.translation) ?? "";
  const note = () => {
    const n = c().note();
    return n && (!n.on || n.on === props.language.code)
      ? props.language.labels.notes[n.is]
      : undefined;
  };
  const text = () => {
    if (c().phase() === "off") {
      const { intro, introAuto } = props.language.labels;
      return note() ? "" : settings().auto ? introAuto : intro;
    }
    return said();
  };
  /** All but the last words of a live caption, which may still change. */
  const settled = () =>
    mine() ? text().slice(0, c().exchange()?.settled ?? text().length) : text();
  const fit = () =>
    // My own words, once translated, step back for the reply to them.
    mine() && c().exchange()?.translation && !props.large
      ? "text-xl text-muted"
      : size(text(), props.large ? 2 : 1);

  return (
    <span
      class={[
        "flex min-h-0 flex-1 flex-col gap-3 overflow-hidden",
        props.large && "justify-center",
      ]}
      aria-live="polite"
    >
      <span
        class={[
          "min-h-0 overflow-hidden",
          // While someone talks the newest words matter, so older ones leave at the top.
          c().holding() === props.language.code && "flex flex-col justify-end",
          fit(),
        ]}
      >
        <span class="block">
          {settled()}
          <span class="opacity-60">{text().slice(settled().length)}</span>
        </span>
      </span>
      <Show
        when={c().loading()}
        fallback={
          <span class={["shrink-0 text-base font-medium", said() && "text-warning"]}>{note()}</span>
        }
      >
        {(load) => <Loading load={load()} labels={props.language.labels} />}
      </Show>
    </span>
  );
}
