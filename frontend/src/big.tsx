import { X } from "lucide";
import { onSettled, Show } from "solid-js";

import type { Language } from "./api.ts";
import type { Conversation } from "./conversation.ts";
import { settings } from "./settings.ts";
import { Icon } from "./ui/icon.tsx";

/** A translation to fill the screen, for the near person or the far one. */
export interface Shown {
  text: string;
  near: boolean;
}

const SMALLEST_PX = 17;
const LARGEST_PX = 240;

/** One translation over the whole screen, facing its reader, until a tap anywhere. */
export function Big(props: {
  text: string;
  language: Language;
  far: boolean;
  done: string;
  conversation: Conversation;
}) {
  let dialog!: HTMLDialogElement;
  let box!: HTMLDivElement;
  const c = () => props.conversation;
  /** Finds the largest size at which the text fits without breaking a word. */
  const fit = () => {
    let [fits, over] = [SMALLEST_PX, LARGEST_PX];
    while (over - fits > 1) {
      const size = (fits + over) >> 1;
      box.style.fontSize = `${size}px`;
      if (box.scrollHeight <= box.clientHeight && box.scrollWidth <= box.clientWidth) fits = size;
      else over = size;
    }
    box.style.fontSize = `${fits}px`;
  };
  onSettled(() => {
    dialog.showModal();
    // Also fits it again when the phone is turned on its side.
    const resized = new ResizeObserver(fit);
    resized.observe(box);
    return () => resized.disconnect();
  });
  return (
    <dialog
      ref={(el) => (dialog = el)}
      class="m-0 size-full max-h-none max-w-none bg-background text-foreground"
      onClick={() => c().showBig(false)}
      onClose={() => c().showBig(false)}
    >
      <div
        class={[
          "flex size-full flex-col px-6 pt-[max(1rem,env(safe-area-inset-top))] pb-[max(1rem,env(safe-area-inset-bottom))]",
          props.far && "rotate-180",
        ]}
      >
        <div class="flex shrink-0 items-center justify-end">
          {/* The microphone may still be on in Auto. */}
          <Show when={settings().auto && c().phase() === "on" && !c().waiting() && !c().playing()}>
            <span class="mr-auto size-3 rounded-full bg-brand" />
          </Show>
          <button
            type="button"
            class="-mr-3 flex size-11 items-center justify-center rounded-xl text-muted focus-visible:focus-ring"
            aria-label={props.done}
          >
            <Icon of={X} class="size-6" />
          </button>
        </div>
        <div
          ref={(el) => (box = el)}
          lang={props.language.code}
          class="flex min-h-0 flex-1 flex-col overflow-auto leading-tight font-semibold"
        >
          <p class="my-auto wrap-normal">{props.text}</p>
        </div>
      </div>
    </dialog>
  );
}
