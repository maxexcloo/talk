import { RotateCcw, Square } from "lucide";
import { Show } from "solid-js";

import type { Language } from "./api.ts";
import { createConversation } from "./conversation.ts";
import { Half } from "./half.tsx";
import { Icon } from "./ui/icon.tsx";

const control =
  "flex min-h-11 min-w-11 items-center justify-center rounded-xl px-3 text-base font-medium focus-visible:focus-ring";

/** Two halves facing the two people, with the few controls between them in the near one's words. */
export function App(props: { near: Language; far: Language }) {
  const conversation = createConversation((code) =>
    code === props.near.code ? props.far : props.near,
  );
  const labels = () => props.near.labels;
  /** The one of the two that can be spoken politely or casually. */
  const styled = () => [props.far, props.near].find((l) => (l.registers?.length ?? 0) > 1);
  return (
    <main class="flex h-full flex-col">
      <Half language={props.far} conversation={conversation} far />
      <div class="grid h-13 shrink-0 grid-cols-3 items-center bg-background px-3">
        <span class="justify-self-start">
          <Show when={styled()}>
            {(language) => (
              <button
                type="button"
                class={control}
                onClick={() => conversation.nextRegister(language())}
              >
                {labels().registers[conversation.register(language())!]}
              </button>
            )}
          </Show>
        </span>
        <span class="justify-self-center">
          <Show when={conversation.canReplay()}>
            <button
              type="button"
              class={control}
              aria-label={conversation.playing() ? labels().stop : labels().replay}
              title={conversation.playing() ? labels().stop : labels().replay}
              onClick={conversation.replay}
            >
              <Icon of={conversation.playing() ? Square : RotateCcw} class="size-5" />
            </button>
          </Show>
        </span>
        <span class="justify-self-end">
          <Show when={conversation.phase() !== "off"}>
            <button type="button" class={control} onClick={conversation.end}>
              {labels().end}
            </button>
          </Show>
        </span>
      </div>
      <Half language={props.near} conversation={conversation} />
    </main>
  );
}
