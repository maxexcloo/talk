import type { Language } from "./api.ts";
import type { Conversation } from "./conversation.ts";
import { settings } from "./settings.ts";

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
      return note() ? "" : settings().handsFree ? introAuto : intro;
    }
    return said();
  };
  /** All but the last words of a live caption, which may still change. */
  const settled = () =>
    mine() ? text().slice(0, c().exchange()?.settled ?? text().length) : text();
  /** Large while there is little to read, and never too small to. */
  const size = () => {
    // My own words, once translated, step back for the reply to them.
    if (mine() && c().exchange()?.translation && !props.large) return "text-xl text-muted";
    const room = props.large ? 2 : 1;
    // Hangul, kana and Chinese characters are nearly twice as wide as letters.
    const length = text().length + 0.7 * (text().match(/[\u1100-\uffdc]/g)?.length ?? 0);
    if (props.large && length <= 100) return "text-3xl font-semibold text-balance";
    if (length <= 100 * room) return "text-2xl font-semibold text-balance";
    return length <= 240 * room ? "text-xl font-semibold" : "text-base font-semibold";
  };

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
          size(),
        ]}
      >
        <span class="block">
          {settled()}
          <span class="opacity-60">{text().slice(settled().length)}</span>
        </span>
      </span>
      <span class={["shrink-0 text-base font-medium", said() && "text-warning"]}>{note()}</span>
    </span>
  );
}
