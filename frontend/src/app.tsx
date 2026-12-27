import { RotateCcw, Square } from "lucide";
import { For, Show } from "solid-js";

import type { Labels, Language } from "./api.ts";
import { type Conversation, createConversation } from "./conversation.ts";
import { Hold } from "./hold.tsx";
import { change, settings } from "./settings.ts";
import { Sheet } from "./sheet.tsx";
import { SpeedLine } from "./speed.tsx";
import { Icon } from "./ui/icon.tsx";
import { Words } from "./words.tsx";

/** The two people, the near one the phone's owner, whose words the shared controls are in. */
export function App(props: { near: Language; far: Language }) {
  const other = (code: string) => (code === props.near.code ? props.far : props.near);
  const conversation = createConversation(other);
  /** Who the screen turns to in Flip: whoever has something to read. */
  const reader = () => {
    const talking = conversation.holding();
    if (talking) return talking;
    const note = conversation.note();
    if (note && "on" in note && note.on) return note.on;
    const e = conversation.exchange();
    return e ? (e.translation ? other(e.from).code : e.from) : props.near.code;
  };
  return (
    <main class="flex h-full flex-col">
      <Show
        when={settings().layout === "flip"}
        fallback={
          <>
            <Hold
              language={props.far}
              conversation={conversation}
              far
              class="min-h-0 flex-1 basis-0 pt-6"
            >
              <Words language={props.far} conversation={conversation} />
            </Hold>
            <Bar near={props.near} far={props.far} conversation={conversation} />
            <Hold
              language={props.near}
              conversation={conversation}
              class="min-h-0 flex-1 basis-0 pt-6"
            >
              <Words language={props.near} conversation={conversation} />
            </Hold>
          </>
        }
      >
        <Hold language={props.far} conversation={conversation} far class="shrink-0 pt-5" />
        <Show
          when={reader() === props.far.code}
          fallback={
            <div lang={props.near.code} class="flex min-h-0 flex-1 flex-col px-6 py-6">
              <Words language={props.near} conversation={conversation} large />
            </div>
          }
        >
          <div lang={props.far.code} class="flex min-h-0 flex-1 rotate-180 flex-col px-6 py-6">
            <Words language={props.far} conversation={conversation} large />
          </div>
        </Show>
        <Bar near={props.near} far={props.far} conversation={conversation} />
        <Hold language={props.near} conversation={conversation} class="shrink-0 pt-5" />
      </Show>
    </main>
  );
}

const control =
  "flex min-h-11 min-w-11 items-center justify-center rounded-xl px-3 text-base font-medium focus-visible:focus-ring";

/** The few controls between the two people. */
function Bar(props: { near: Language; far: Language; conversation: Conversation }) {
  let sheet!: HTMLDialogElement;
  const c = () => props.conversation;
  const labels = () => props.near.labels;
  /** The one of the two that can be spoken politely or casually. */
  const styled = () => [props.far, props.near].find((l) => (l.registers?.length ?? 0) > 1);
  return (
    <>
      <div class="grid h-13 shrink-0 grid-cols-3 items-center bg-background px-3">
        <span class="justify-self-start">
          <Show when={styled()}>
            {(language) => (
              <button type="button" class={control} onClick={() => c().nextRegister(language())}>
                {labels().registers[c().register(language())!]}
              </button>
            )}
          </Show>
        </span>
        <span class="justify-self-center">
          <Show when={c().canReplay()}>
            <button
              type="button"
              class={control}
              aria-label={c().playing() ? labels().stop : labels().replay}
              title={c().playing() ? labels().stop : labels().replay}
              onClick={() => c().replay()}
            >
              <Icon of={c().playing() ? Square : RotateCcw} class="size-5" />
            </button>
          </Show>
        </span>
        <span class="justify-self-end">
          <Show
            when={c().phase() !== "off"}
            fallback={
              <button type="button" class={control} onClick={() => sheet.showModal()}>
                {labels().settings}
              </button>
            }
          >
            <button type="button" class={control} onClick={() => c().end()}>
              {labels().end}
            </button>
          </Show>
        </span>
      </div>
      <Show when={settings().showSpeed && c().phase() !== "off"}>
        <SpeedLine labels={labels()} conversation={c()} />
      </Show>
      <SettingsSheet ref={(el) => (sheet = el)} labels={labels()} />
    </>
  );
}

function SettingsSheet(props: { ref: (el: HTMLDialogElement) => void; labels: Labels }) {
  return (
    <Sheet ref={props.ref} title={props.labels.settings} done={props.labels.done}>
      <fieldset class="flex flex-col gap-2">
        <legend class="mb-2 text-sm text-muted">{props.labels.layout}</legend>
        <div class="grid grid-cols-2 gap-1 rounded-xl bg-surface p-1">
          <For each={["halves", "flip"] as const}>
            {(layout) => (
              <label class="flex min-h-11 items-center justify-center rounded-lg text-base font-medium has-checked:bg-background has-focus-visible:focus-ring">
                <input
                  type="radio"
                  name="layout"
                  class="sr-only"
                  checked={settings().layout === layout}
                  onChange={() => change({ layout })}
                />
                {props.labels[layout]}
              </label>
            )}
          </For>
        </div>
      </fieldset>
      <For each={["closeMic", "showSpeed"] as const}>
        {(name) => (
          <label class="flex min-h-11 items-center justify-between text-base font-medium">
            {props.labels[name]}
            <input
              type="checkbox"
              class="size-6 accent-foreground focus-visible:focus-ring"
              checked={settings()[name]}
              onChange={(e) => change({ [name]: e.currentTarget.checked })}
            />
          </label>
        )}
      </For>
    </Sheet>
  );
}
