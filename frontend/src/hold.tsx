import type { JSX } from "@solidjs/web";
import { Bookmark, Speech } from "lucide";
import { Show } from "solid-js";

import type { Language } from "./api.ts";
import type { Conversation } from "./conversation.ts";
import { settings } from "./settings.ts";
import { Icon } from "./ui/icon.tsx";

/**
 * One person's button, which faces them: tap to start, then hold to talk, or just talk and tap to stop
 * what is playing. It is amber only while it hears them.
 */
export function Hold(props: {
  language: Language;
  conversation: Conversation;
  far?: boolean;
  class: string;
  /** The space over what it shows. */
  top: string;
  /** Opens the saved phrases, on their owner's side. */
  onPhrases?: () => void;
  children?: JSX.Element;
}) {
  const c = () => props.conversation;
  const talking = () => c().holding() === props.language.code;
  const recording = () => talking() && c().recording();
  const action = () => {
    const labels = props.language.labels;
    if (c().phase() === "off" || c().phase() === "starting") return labels.start;
    if (c().phase() === "paused") return labels.continue;
    if (settings().auto) {
      if (c().waiting()) return labels.waiting;
      return c().holding() || c().playing() ? labels.listening : labels.talk;
    }
    if (talking()) return recording() ? labels.release : labels.opening;
    if (c().holding()) return labels.listening;
    if (c().waiting()) return labels.waiting;
    return labels.hold;
  };
  const key = (e: KeyboardEvent) => e.key === " " || e.key === "Enter";

  const bottom = () =>
    props.far
      ? "pb-[max(1rem,env(safe-area-inset-top))]"
      : "pb-[max(1rem,env(safe-area-inset-bottom))]";
  const own = () => c().own(props.language);
  return (
    <div class={["relative w-full", props.far && "rotate-180", props.class]}>
      <button
        type="button"
        lang={props.language.code}
        class={[
          "flex size-full touch-none flex-col justify-end gap-3 px-6 text-left transition-colors duration-(--duration-base) ease-out focus-visible:focus-ring motion-reduce:transition-none",
          bottom(),
          recording() ? "bg-brand text-brand-foreground" : "bg-surface text-foreground",
          props.top,
        ]}
        ref={(el) => {
          // iOS selects text and shows its magnifier on a long press unless the touch is taken, which
          // would also take the tap that starts and unlocks sound.
          el.addEventListener(
            "touchstart",
            (e) => c().phase() === "on" && !settings().auto && e.preventDefault(),
            { passive: false },
          );
        }}
        aria-disabled={c().holding() && !talking() ? "true" : "false"}
        onClick={() => {
          if (settings().auto && c().playing()) c().replay();
          else void c().start();
        }}
        onPointerDown={(e) => {
          if (e.button !== 0) return;
          e.currentTarget.setPointerCapture(e.pointerId);
          c().press(props.language);
        }}
        onPointerUp={() => talking() && void c().release()}
        onPointerCancel={() => talking() && void c().release(true)}
        onKeyDown={(e) => {
          if (!key(e) || c().phase() !== "on") return;
          e.preventDefault();
          if (!e.repeat) c().press(props.language);
        }}
        onKeyUp={(e) => {
          if (!key(e) || !talking()) return;
          e.preventDefault();
          void c().release();
        }}
        onBlur={() => talking() && void c().release()}
      >
        {props.children}
        <span class="flex min-h-11 shrink-0 items-center justify-center px-8 text-center text-xl font-semibold">
          <Show when={settings().auto && c().phase() === "on" && !c().waiting() && !c().playing()}>
            <span
              class={["mr-3 size-3 rounded-full", recording() ? "bg-brand-foreground" : "bg-brand"]}
            />
          </Show>
          {action()}
        </span>
      </button>
      <Show when={props.onPhrases && c().canSay()}>
        <span class={["absolute bottom-0 left-3", bottom()]}>
          <button
            type="button"
            class="flex size-11 items-center justify-center rounded-xl text-muted focus-visible:focus-ring"
            aria-label={props.language.labels.saved}
            title={props.language.labels.saved}
            onClick={() => props.onPhrases!()}
          >
            <Icon of={Bookmark} class="size-6" />
          </button>
        </span>
      </Show>
      <Show when={c().phase() !== "off" && !c().holding()}>
        <span class={["absolute right-3 bottom-0", bottom()]}>
          <button
            type="button"
            lang={props.language.code}
            class={[
              "flex size-11 items-center justify-center rounded-xl focus-visible:focus-ring",
              own() ? "bg-foreground text-background" : "text-muted",
            ]}
            aria-label={props.language.labels.own}
            aria-pressed={own() ? "true" : "false"}
            title={props.language.labels.own}
            onClick={() => c().toggleOwn(props.language)}
          >
            <Icon of={Speech} class="size-6" />
          </button>
        </span>
      </Show>
    </div>
  );
}
