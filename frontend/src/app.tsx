import { ArrowDownUp, ArrowLeftRight, ChevronRight, Maximize2, RotateCcw, Square } from "lucide";
import { For, Show } from "solid-js";

import type { Labels, Language } from "./api.ts";
import { Big } from "./big.tsx";
import { type Conversation, createConversation } from "./conversation.ts";
import { Hold } from "./hold.tsx";
import { Names } from "./names.tsx";
import { Photo } from "./photo.tsx";
import { Phrases } from "./phrases.tsx";
import { Room } from "./room.tsx";
import { change, settings } from "./settings.ts";
import { Sheet } from "./sheet.tsx";
import { SpeedLine } from "./speed.tsx";
import { Icon } from "./ui/icon.tsx";
import { Words } from "./words.tsx";

/** The two people, the near one the phone's owner, whose words the shared controls are in. */
export function App(props: {
  languages: Language[];
  guest?: { room: string; near: string; far: string };
}) {
  let sheet!: HTMLDialogElement;
  let phrases!: HTMLDialogElement;
  let names!: HTMLDialogElement;
  const side = (which: "near" | "far", usual: number) => {
    const code = (props.guest ?? settings())[which];
    return props.languages.find((l) => l.code === code) ?? props.languages[usual]!;
  };
  const near = () => side("near", 0);
  const far = () => side("far", 1);
  const other = (code: string) => (code === near().code ? far() : near());
  const conversation = createConversation({
    get near() {
      return near();
    },
    get far() {
      return far();
    },
    get room() {
      return props.guest?.room;
    },
  });
  /** Who the screen turns to in Flip: whoever has something to read. */
  const reader = () => {
    const talking = conversation.holding();
    if (talking) return talking;
    const note = conversation.note();
    if (note && "on" in note && note.on) return note.on;
    const e = conversation.exchange();
    return e ? (e.translation ? other(e.from).code : e.from) : near().code;
  };
  return (
    <main class="flex h-full flex-col">
      <Show when={conversation.apart()}>
        <Bar
          near={near()}
          far={far()}
          conversation={conversation}
          guest={!!props.guest}
          onSettings={() => sheet.showModal()}
        />
        <Room
          language={near()}
          conversation={conversation}
          guest={!!props.guest}
          onPhrases={() => phrases.showModal()}
        />
      </Show>
      <Show
        when={!conversation.apart() && settings().layout === "flip"}
        fallback={
          <Show when={!conversation.apart()}>
            <Hold
              language={far()}
              conversation={conversation}
              far
              class="min-h-0 flex-1 basis-0"
              top="pt-6"
            >
              <Words language={far()} conversation={conversation} />
            </Hold>
            <Bar
              near={near()}
              far={far()}
              conversation={conversation}
              onSettings={() => sheet.showModal()}
            />
            <Hold
              language={near()}
              conversation={conversation}
              onPhrases={() => phrases.showModal()}
              class="min-h-0 flex-1 basis-0"
              top="pt-6"
            >
              <Words language={near()} conversation={conversation} />
            </Hold>
          </Show>
        }
      >
        <Hold language={far()} conversation={conversation} far class="shrink-0" top="pt-5" />
        <Show
          when={reader() === far().code}
          fallback={
            <div lang={near().code} class="flex min-h-0 flex-1 flex-col px-6 py-6">
              <Words language={near()} conversation={conversation} large />
            </div>
          }
        >
          <div lang={far().code} class="flex min-h-0 flex-1 rotate-180 flex-col px-6 py-6">
            <Words language={far()} conversation={conversation} large />
          </div>
        </Show>
        <Bar
          near={near()}
          far={far()}
          conversation={conversation}
          onSettings={() => sheet.showModal()}
        />
        <Hold
          language={near()}
          conversation={conversation}
          onPhrases={() => phrases.showModal()}
          class="shrink-0"
          top="pt-5"
        />
      </Show>
      {/* Outside the layouts, so choosing another leaves it open. */}
      <SettingsSheet
        ref={(el) => (sheet = el)}
        labels={near().labels}
        languages={props.languages}
        near={near()}
        far={far()}
        onNames={() => names.showModal()}
      />
      <Phrases
        ref={(el) => (phrases = el)}
        language={near()}
        onSay={(text) => void conversation.say(text)}
      />
      <Show when={conversation.big()}>
        {(shown) => (
          <Big
            text={shown().text}
            language={shown().near ? near() : far()}
            far={!shown().near}
            done={near().labels.done}
            conversation={conversation}
          />
        )}
      </Show>
      <Names ref={(el) => (names = el)} labels={near().labels} near={near()} far={far()} />
    </main>
  );
}

const control =
  "flex min-h-11 min-w-11 items-center justify-center rounded-xl px-2 text-base max-[374px]:px-1.5 font-medium whitespace-nowrap focus-visible:focus-ring";

/** The few controls between the two people. */
function Bar(props: {
  near: Language;
  far: Language;
  conversation: Conversation;
  guest?: boolean;
  onSettings: () => void;
}) {
  const c = () => props.conversation;
  const labels = () => props.near.labels;
  /** The one of the two that can be spoken politely or casually. */
  const styled = () =>
    (c().apart() ? [props.far] : [props.far, props.near]).find(
      (l) => (l.registers?.length ?? 0) > 1,
    );
  /** The camera only fits while no translation has brought its own controls. */
  const roomy = () => c().phase() !== "on" || (!c().exchange() && !c().theirs());
  return (
    <>
      <div class="grid h-13 shrink-0 grid-cols-[1fr_auto_1fr] items-center bg-background px-4 max-[374px]:px-1">
        <span class="flex justify-self-start">
          <button type="button" class={control} onClick={() => c().nextMode()}>
            {settings().auto ? labels().auto : labels().manual}
          </button>
          <Show when={styled()}>
            {(language) => (
              <button type="button" class={control} onClick={() => c().nextRegister(language())}>
                {labels().registers[c().register(language())!]}
              </button>
            )}
          </Show>
        </span>
        <span class="flex justify-self-center">
          <Show when={c().canReplay()}>
            <Show when={c().canSwap()}>
              <button
                type="button"
                class={control}
                aria-label={labels().swap}
                title={labels().swap}
                onClick={() => c().swap()}
              >
                <Icon of={ArrowDownUp} class="size-5" />
              </button>
            </Show>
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
          <Show when={c().canShowBig()}>
            <button
              type="button"
              class={control}
              aria-label={labels().showBig}
              title={labels().showBig}
              onClick={() => c().showBig(true)}
            >
              <Icon of={Maximize2} class="size-5" />
            </button>
          </Show>
        </span>
        <span class="flex justify-self-end">
          <Show when={!props.guest}>
            <Photo near={props.near} far={props.far} class={control} hidden={!roomy()} />
          </Show>
          <Show
            when={c().phase() !== "off"}
            fallback={
              <Show when={!props.guest}>
                <button type="button" class={control} onClick={() => props.onSettings()}>
                  {labels().settings}
                </button>
              </Show>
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
    </>
  );
}

function SettingsSheet(props: {
  ref: (el: HTMLDialogElement) => void;
  labels: Labels;
  languages: Language[];
  near: Language;
  far: Language;
  onNames: () => void;
}) {
  /** Picking the other side's language swaps the two. */
  const pick = (side: "near" | "far", code: string) => {
    const [near, far] = [props.near.code, props.far.code];
    if (code === (side === "near" ? far : near)) change({ near: far, far: near });
    else change({ near, far, [side]: code });
  };
  return (
    <Sheet ref={props.ref} title={props.labels.settings} done={props.labels.done}>
      <div role="group" aria-label={props.labels.languages} class="flex flex-col gap-2">
        <span class="text-sm text-muted">{props.labels.languages}</span>
        <div class="grid grid-cols-[1fr_auto_1fr] items-center gap-1">
          <Picker
            languages={props.languages}
            code={props.near.code}
            onPick={(code) => pick("near", code)}
          />
          <Icon of={ArrowLeftRight} class="size-5 text-muted" />
          <Picker
            languages={props.languages}
            code={props.far.code}
            onPick={(code) => pick("far", code)}
          />
        </div>
      </div>
      <div role="group" aria-label={props.labels.layout} class="flex flex-col gap-2">
        <span class="text-sm text-muted">{props.labels.layout}</span>
        <div class="relative grid grid-cols-3 rounded-xl bg-foreground/8 p-1">
          <span
            class={[
              "absolute inset-y-1 left-1 w-[calc((100%-0.5rem)/3)] rounded-lg bg-background shadow-sm transition-transform duration-(--duration-base) ease-out motion-reduce:transition-none dark:bg-foreground/20",
              { flip: "translate-x-full", halves: "", phones: "translate-x-[200%]" }[
                settings().layout
              ],
            ]}
          />
          <For each={["halves", "flip", "phones"] as const}>
            {(layout) => (
              <button
                type="button"
                class="relative min-h-11 rounded-lg text-sm font-medium focus-visible:focus-ring"
                aria-pressed={settings().layout === layout ? "true" : "false"}
                onClick={() => change({ layout })}
              >
                {props.labels[layout]}
              </button>
            )}
          </For>
        </div>
      </div>
      <button
        type="button"
        role="switch"
        aria-checked={settings().showSpeed ? "true" : "false"}
        class="flex min-h-11 items-center justify-between rounded-lg text-base font-medium focus-visible:focus-ring"
        onClick={() => change({ showSpeed: !settings().showSpeed })}
      >
        {props.labels.showSpeed}
        <span
          class={[
            "h-7 w-12 rounded-full p-0.5 transition-colors duration-(--duration-base) ease-out motion-reduce:transition-none",
            settings().showSpeed ? "bg-foreground" : "bg-foreground/20",
          ]}
        >
          <span
            class={[
              "block size-6 rounded-full bg-background shadow-sm transition-transform duration-(--duration-base) ease-out motion-reduce:transition-none",
              settings().showSpeed && "translate-x-5",
            ]}
          />
        </span>
      </button>
      <button
        type="button"
        class="flex min-h-11 items-center justify-between rounded-lg text-base font-medium focus-visible:focus-ring"
        onClick={() => props.onNames()}
      >
        {props.labels.names}
        <Icon of={ChevronRight} class="size-5 text-muted" />
      </button>
    </Sheet>
  );
}

/** A list of languages, each by its own name. */
function Picker(props: { languages: Language[]; code: string; onPick: (code: string) => void }) {
  return (
    <select
      class="min-h-11 w-full appearance-none rounded-xl bg-foreground/8 px-3 text-center text-base font-medium focus-visible:focus-ring"
      value={props.code}
      onChange={(e) => props.onPick(e.currentTarget.value)}
    >
      <For each={props.languages}>
        {(language) => (
          <option value={language.code} selected={language.code === props.code}>
            {language.name}
          </option>
        )}
      </For>
    </select>
  );
}
