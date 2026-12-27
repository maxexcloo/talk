import { For } from "solid-js";

import type { Labels } from "./api.ts";
import type { Conversation } from "./conversation.ts";
import { Sheet } from "./sheet.tsx";

/** How long a phrase took, in milliseconds, from letting go to its first sound on this phone. */
export interface Speed {
  total: number;
  heard: number;
  translated: number;
  spoken: number;
  /** What Talk did not spend: the trip both ways and starting to play. */
  connection: number;
  /** How long after the press the microphone was ready, which is not part of the total. */
  microphone: number;
}

const PARTS = ["heard", "translated", "spoken", "connection"] as const;
const seconds = (ms: number) => `${(ms / 1000).toFixed(2)} s`;

/** The middle of several figures, which one slow phrase does not move. */
export function typical(figures: number[]) {
  const sorted = figures.toSorted((a, b) => a - b);
  const middle = sorted.length >> 1;
  return sorted.length % 2 ? sorted[middle]! : (sorted[middle - 1]! + sorted[middle]!) / 2;
}

/** How long the last phrase took; a tap opens the conversation's typical and slowest times. */
export function SpeedLine(props: { labels: Labels; conversation: Conversation }) {
  let sheet!: HTMLDialogElement;
  const speeds = () => props.conversation.speeds();
  const last = () => speeds().at(-1);
  const figures = (part: keyof Speed) => speeds().map((s) => s[part]);
  return (
    <>
      <button
        type="button"
        class="flex min-h-11 w-full shrink-0 items-center justify-between gap-2 bg-background px-6 text-xs text-muted tabular-nums focus-visible:focus-ring"
        disabled={!last()}
        onClick={() => sheet.showModal()}
      >
        <span class="text-sm font-semibold text-foreground">
          {last() ? seconds(last()!.total) : props.labels.speed.title}
        </span>
        <For each={last() ? PARTS : []}>
          {(part) => (
            <span class="text-center">
              {props.labels.speed[part]}
              <span class="block">{seconds(last()![part])}</span>
            </span>
          )}
        </For>
      </button>
      <Sheet ref={(el) => (sheet = el)} title={props.labels.speed.title} done={props.labels.done}>
        <table class="w-full text-base tabular-nums">
          <thead class="text-sm text-muted">
            <tr>
              <th class="text-left font-medium">
                {props.labels.speed.phrases} {speeds().length}
              </th>
              <th class="text-right font-medium">{props.labels.speed.typical}</th>
              <th class="text-right font-medium">{props.labels.speed.slowest}</th>
            </tr>
          </thead>
          <tbody>
            <For each={speeds().length ? [...PARTS, "total" as const, "microphone" as const] : []}>
              {(part) => (
                <tr class={part === "total" ? "font-semibold" : ""}>
                  <td class="py-1.5">{props.labels.speed[part]}</td>
                  <td class="text-right">{seconds(typical(figures(part)))}</td>
                  <td class="text-right">{seconds(Math.max(...figures(part)))}</td>
                </tr>
              )}
            </For>
          </tbody>
        </table>
      </Sheet>
    </>
  );
}
