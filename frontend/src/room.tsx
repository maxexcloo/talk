import { createSignal, Show } from "solid-js";

import type { Language } from "./api.ts";
import type { Conversation } from "./conversation.ts";
import { Hold } from "./hold.tsx";
import { Loading } from "./loading.tsx";
import { size } from "./words.tsx";

/** One person's phone when each has their own: what the other said, over their own words. */
export function Room(props: {
  language: Language;
  conversation: Conversation;
  guest: boolean;
  onPhrases: () => void;
}) {
  const c = () => props.conversation;
  const labels = () => props.language.labels;
  const intro = () => {
    if (c().phase() !== "off" || c().note()) return "";
    return props.guest ? labels().introJoin : labels().introHost;
  };
  const text = () => c().theirs()?.translation ?? intro();
  return (
    <Show
      when={!props.guest && c().phase() === "on" && !c().partner()}
      fallback={
        <Hold
          language={props.language}
          conversation={c()}
          class="min-h-0 flex-1"
          top="pt-6"
          onPhrases={props.onPhrases}
        >
          <span class="flex min-h-0 flex-1 flex-col justify-center gap-6" aria-live="polite">
            <span class={size(text(), 2)}>{text()}</span>
            <span class="text-base text-muted">
              {c().exchange()?.text}
              <span class="block font-medium">{c().exchange()?.translation}</span>
            </span>
          </span>
          <Show
            when={c().loading()}
            fallback={
              <span class="shrink-0 text-base font-medium">
                {c().note() && labels().notes[c().note()!.is]}
              </span>
            }
          >
            {(load) => <Loading load={load()} labels={labels()} />}
          </Show>
        </Hold>
      }
    >
      <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-6 p-6">
        <Code text={c().link()} />
        <p class="text-center text-xl font-semibold text-balance">{labels().scan}</p>
      </div>
    </Show>
  );
}

/** A QR code, black on white in dark mode too, as cameras expect. */
function Code(props: { text: string }) {
  const [encode, setEncode] = createSignal<typeof import("uqr").encode>();
  void import("uqr").then((module) => setEncode(() => module.encode));
  const code = () => encode()?.(props.text, { border: 2 });
  const squares = () =>
    code()
      ?.data.flatMap((row, y) => row.map((dark, x) => (dark ? `M${x} ${y}h1v1h-1z` : "")))
      .join("");
  return (
    <svg
      viewBox={`0 0 ${code()?.size ?? 1} ${code()?.size ?? 1}`}
      shape-rendering="crispEdges"
      class="w-full max-w-72 rounded-2xl bg-white"
      aria-hidden="true"
    >
      <path d={squares()} fill="#000" />
    </svg>
  );
}
