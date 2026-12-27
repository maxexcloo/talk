import { Plus, Trash2 } from "lucide";
import { createSignal, For, Show } from "solid-js";

import type { Labels, Language } from "./api.ts";
import { change, settings } from "./settings.ts";
import { Sheet } from "./sheet.tsx";
import { Icon } from "./ui/icon.tsx";

/** Talk's limits on the list (internal/interpret/names.go). */
const MOST = 30;
const LONGEST = 30;

/** The people and places Talk spells its owner's way. */
export function Names(props: {
  ref: (el: HTMLDialogElement) => void;
  labels: Labels;
  near: Language;
  far: Language;
}) {
  const saved = () => settings().names.map((name) => ({ ...name }));
  /** The names while they are edited, each changed in place so the one being typed stays. */
  const [rows, setRows] = createSignal<Record<string, string>[]>(saved());
  const save = (rows: Record<string, string>[]) =>
    change({
      names: rows
        .map((row) =>
          Object.fromEntries(
            Object.entries(row).flatMap(([code, name]) =>
              name.trim() ? [[code, name.trim()]] : [],
            ),
          ),
        )
        .filter((row) => Object.keys(row).length),
    });
  return (
    <Sheet
      ref={props.ref}
      title={props.labels.names}
      done={props.labels.done}
      onClose={() => setRows(saved())}
    >
      <div class="flex flex-col gap-2">
        <Show when={rows().length}>
          <div class="flex gap-1 pr-12 text-sm text-muted">
            <span class="flex-1 px-3">{props.near.name}</span>
            <span class="flex-1 px-3">{props.far.name}</span>
          </div>
        </Show>
        <For each={rows()}>
          {(row) => (
            <div class="flex items-center gap-1">
              <For each={[props.near, props.far]}>
                {(language) => (
                  <input
                    ref={(el) => {
                      if (!Object.keys(row).length && language.code === props.near.code)
                        queueMicrotask(() => el.focus());
                    }}
                    type="text"
                    maxlength={LONGEST}
                    lang={language.code}
                    autocomplete="off"
                    autocorrect="off"
                    spellcheck={false}
                    aria-label={language.name}
                    // A name listed under other languages still shows which it is.
                    placeholder={Object.values(row).find(Boolean)}
                    class="min-h-11 w-0 flex-1 rounded-xl bg-foreground/8 px-3 text-base font-medium focus-visible:focus-ring"
                    value={row[language.code] ?? ""}
                    onInput={(e) => {
                      row[language.code] = e.currentTarget.value;
                      save(rows());
                    }}
                  />
                )}
              </For>
              <button
                type="button"
                class="flex size-11 shrink-0 items-center justify-center rounded-xl text-muted focus-visible:focus-ring"
                aria-label={props.labels.delete}
                title={props.labels.delete}
                onClick={() => save(setRows((all) => all.filter((r) => r !== row)))}
              >
                <Icon of={Trash2} class="size-5" />
              </button>
            </div>
          )}
        </For>
      </div>
      <Show when={rows().length < MOST}>
        <button
          type="button"
          class="flex min-h-11 items-center justify-center gap-2 rounded-xl text-base font-medium focus-visible:focus-ring"
          onClick={() => setRows((all) => [...all, {}])}
        >
          <Icon of={Plus} class="size-5" />
          {props.labels.addName}
        </button>
      </Show>
    </Sheet>
  );
}
