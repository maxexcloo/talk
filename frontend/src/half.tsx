import type { Language } from "./api.ts";
import type { Conversation } from "./conversation.ts";

/** Fits what was said to half a phone: large while it is short, never too small to read. */
const size = (text: string) =>
  text.length <= 60 ? "text-2xl" : text.length <= 160 ? "text-xl" : "text-base";

/**
 * One person's half of the phone, all of it their button: tap to start, then hold to talk. It is
 * amber only while their microphone is on.
 */
export function Half(props: { language: Language; conversation: Conversation; far?: boolean }) {
  const c = () => props.conversation;
  const labels = () => props.language.labels;
  const mine = () => c().exchange()?.from === props.language.code;
  const talking = () => c().holding() === props.language.code;
  const text = () => {
    const e = c().exchange();
    return (mine() ? e?.text : e?.translation) ?? "";
  };
  const note = () => {
    const n = c().note();
    return n && (!n.on || n.on === props.language.code) ? labels().notes[n.is] : undefined;
  };
  const action = () => {
    switch (c().phase()) {
      case "off":
        return labels().start;
      case "starting":
      case "paused":
        return labels().continue;
    }
    if (talking()) return labels().release;
    if (c().holding()) return labels().listening;
    if (c().waiting()) return labels().waiting;
    return labels().hold;
  };
  /** My own words, once translated, step back for the reply to them. */
  const quiet = () => mine() && !!c().exchange()?.translation;

  return (
    <button
      type="button"
      lang={props.language.code}
      class={[
        "flex min-h-0 w-full flex-1 touch-none flex-col justify-between gap-3 px-6 text-left transition-colors duration-(--duration-base) ease-out focus-visible:focus-ring motion-reduce:transition-none",
        props.far
          ? "rotate-180 pb-[max(1.25rem,env(safe-area-inset-top))]"
          : "pb-[max(1.25rem,env(safe-area-inset-bottom))]",
        "pt-6",
        talking() ? "bg-brand text-brand-foreground" : "bg-surface text-foreground",
      ]}
      aria-disabled={c().holding() && !talking() ? "true" : "false"}
      onClick={() => void c().start()}
      onPointerDown={(e) => {
        if (e.button !== 0) return;
        e.currentTarget.setPointerCapture(e.pointerId);
        c().press(props.language);
      }}
      onPointerUp={() => talking() && void c().release()}
      onPointerCancel={() => talking() && void c().release(true)}
      onKeyDown={(e) => {
        if ((e.key === " " || e.key === "Enter") && c().phase() === "on") {
          e.preventDefault();
          if (!e.repeat) c().press(props.language);
        }
      }}
      onKeyUp={(e) => {
        if ((e.key === " " || e.key === "Enter") && talking()) {
          e.preventDefault();
          void c().release();
        }
      }}
      onBlur={() => talking() && void c().release()}
      onContextMenu={(e) => e.preventDefault()}
    >
      <span class="flex min-h-0 flex-1 flex-col gap-3 overflow-hidden" aria-live="polite">
        <span
          class={[
            "block min-h-0 overflow-hidden",
            // While someone talks the newest words matter, so older ones leave at the top.
            talking() && "flex flex-col justify-end",
            quiet() ? "text-xl text-muted" : [size(text()), "font-semibold text-balance"],
          ]}
        >
          <span class="block">
            {text() || (c().phase() === "off" && !note() ? labels().intro : "")}
          </span>
        </span>
        <span
          class={["shrink-0 text-base font-medium", text() ? "text-warning" : "text-foreground"]}
        >
          {note()}
        </span>
      </span>
      <span class="flex min-h-11 shrink-0 items-center justify-center text-xl font-semibold">
        {action()}
      </span>
    </button>
  );
}
