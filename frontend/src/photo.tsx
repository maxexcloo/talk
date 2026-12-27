import { Camera } from "lucide";
import { createSignal, For, Show } from "solid-js";

import { type Language, type Line, type Note, signedOut, translatePhoto } from "./api.ts";
import { Sheet } from "./sheet.tsx";
import { Icon } from "./ui/icon.tsx";

/**
 * Photographs a menu or sign and lists it in the near person's language, until the sheet closes. Hiding
 * its button leaves an open sheet be.
 */
export function Photo(props: { near: Language; far: Language; class: string; hidden: boolean }) {
  let input!: HTMLInputElement;
  let sheet!: HTMLDialogElement;
  let request: AbortController | undefined;
  const [lines, setLines] = createSignal<Line[]>([]);
  const [note, setNote] = createSignal<Note>();
  const labels = () => props.near.labels;

  async function read(file: File) {
    const mine = (request = new AbortController());
    setNote(undefined);
    sheet.showModal();
    try {
      const response = await translatePhoto(file, props.far.code, props.near.code, mine.signal);
      const found: Line[] | null = response.ok ? await response.json() : [];
      if (mine.signal.aborted) return;
      setLines(found ?? []);
      if (response.status === 503) setNote("busy");
      else if (!response.ok) setNote("photo");
      else if (!found?.length) setNote("blank");
    } catch {
      if (mine.signal.aborted) return;
      setNote("photo");
      if (await signedOut()) location.reload();
    }
  }

  return (
    <>
      <Show when={!props.hidden}>
        <button
          type="button"
          class={props.class}
          aria-label={labels().photo}
          title={labels().photo}
          onClick={() => input.click()}
        >
          <Icon of={Camera} class="size-5" />
        </button>
      </Show>
      <input
        ref={(el) => (input = el)}
        type="file"
        accept="image/*"
        capture="environment"
        hidden
        onChange={(e) => {
          const file = e.currentTarget.files?.[0];
          // Lets go of the photo, and lets the same one be picked again.
          e.currentTarget.value = "";
          if (file) void read(file);
        }}
      />
      <Sheet
        ref={(el) => (sheet = el)}
        title={labels().photo}
        done={labels().done}
        onClose={() => {
          request?.abort();
          setLines([]);
        }}
      >
        <div class="max-h-[60dvh] overflow-y-auto" aria-live="polite">
          <Show
            when={lines().length}
            fallback={
              <p class="text-base font-medium">
                {note() ? labels().notes[note()!] : labels().waiting}
              </p>
            }
          >
            <ul class="flex flex-col divide-y divide-foreground/10">
              <For each={lines()}>
                {(line) => (
                  <li class="flex flex-col gap-0.5 py-3 first:pt-0 last:pb-0">
                    <span class="flex justify-between gap-4 text-base font-semibold">
                      <span class="min-w-0">{line.translation}</span>
                      <span class="shrink-0 tabular-nums">{line.price}</span>
                    </span>
                    <span class="text-sm text-muted">{line.original}</span>
                    <Show when={line.doubt}>
                      {(doubt) => (
                        <span class="text-sm font-medium text-warning">
                          {labels().notes[doubt()]}
                        </span>
                      )}
                    </Show>
                  </li>
                )}
              </For>
            </ul>
          </Show>
        </div>
      </Sheet>
    </>
  );
}
