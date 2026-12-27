import { Plus, Trash2 } from "lucide";
import { createSignal, For, Show } from "solid-js";

import type { Language } from "./api.ts";
import { change, settings } from "./settings.ts";
import { Sheet } from "./sheet.tsx";
import { Icon } from "./ui/icon.tsx";

/** Talk's limit on a typed turn (internal/web/session.go). */
const LONGEST = 200;

/** What the phone's owner says often: a tap says it. */
export function Phrases(props: {
  ref: (el: HTMLDialogElement) => void;
  language: Language;
  onSay: (text: string) => void;
}) {
  let sheet!: HTMLDialogElement;
  const labels = () => props.language.labels;
  const saved = () =>
    settings().phrases?.[props.language.code] ?? [...labels().examples, ...labels().usual];
  /** The phrases while they are edited, whose text changes in place so the one being typed stays. */
  const [rows, setRows] = createSignal<{ text: string }[]>();
  const save = (rows: { text: string }[]) =>
    change({
      phrases: {
        ...settings().phrases,
        [props.language.code]: rows.map((row) => row.text.trim()).filter(Boolean),
      },
    });
  return (
    <Sheet
      ref={(el) => props.ref((sheet = el))}
      title={labels().saved}
      done={labels().done}
      onClose={() => setRows(undefined)}
    >
      <Show
        when={rows()}
        fallback={
          <>
            <div class="flex flex-col gap-2">
              <For each={saved()}>
                {(text) => (
                  <button
                    type="button"
                    class="min-h-11 rounded-xl bg-foreground/8 px-4 py-2.5 text-left text-base font-medium wrap-anywhere focus-visible:focus-ring"
                    onClick={() => {
                      sheet.close();
                      props.onSay(text);
                    }}
                  >
                    <Show when={labels().examples.includes(text)}>
                      <span class="block text-sm text-muted">{labels().example}</span>
                    </Show>
                    {text}
                  </button>
                )}
              </For>
            </div>
            <button
              type="button"
              class="min-h-11 rounded-xl text-base font-medium focus-visible:focus-ring"
              onClick={() => setRows(saved().map((text) => ({ text })))}
            >
              {labels().edit}
            </button>
          </>
        }
      >
        <div class="flex flex-col gap-2">
          <For each={rows()}>
            {(row) => (
              <div class="flex items-center gap-1">
                <textarea
                  ref={(el) => {
                    if (!row.text) queueMicrotask(() => el.focus());
                  }}
                  rows={2}
                  maxlength={LONGEST}
                  lang={props.language.code}
                  aria-label={labels().saved}
                  class="min-w-0 flex-1 resize-none rounded-xl bg-foreground/8 px-4 py-2.5 text-base font-medium focus-visible:focus-ring"
                  value={row.text}
                  onInput={(e) => {
                    row.text = e.currentTarget.value;
                    save(rows()!);
                  }}
                />
                <button
                  type="button"
                  class="flex size-11 shrink-0 items-center justify-center rounded-xl text-muted focus-visible:focus-ring"
                  aria-label={labels().delete}
                  title={labels().delete}
                  onClick={() => save(setRows((all) => all!.filter((r) => r !== row))!)}
                >
                  <Icon of={Trash2} class="size-5" />
                </button>
              </div>
            )}
          </For>
        </div>
        <button
          type="button"
          class="flex min-h-11 items-center justify-center gap-2 rounded-xl text-base font-medium focus-visible:focus-ring"
          onClick={() => setRows((all) => [...all!, { text: "" }])}
        >
          <Icon of={Plus} class="size-5" />
          {labels().add}
        </button>
      </Show>
    </Sheet>
  );
}
