import { Show } from "solid-js";

import type { Labels, Load } from "./api.ts";

/** Which model is loading, for how long it has been and about how long is left. */
export function Loading(props: { load: Load; labels: Labels }) {
  const labels = () => props.labels.loading;
  const elapsed = () => props.load.elapsed ?? 0;
  const left = () => props.load.left ?? 0;
  return (
    <span class="flex shrink-0 flex-col gap-1 text-base font-medium">
      <span>{props.load.waiting ? labels().waiting : labels()[props.load.model]}</span>
      {/* Read out once, not every second. */}
      <span class="flex flex-col gap-2 text-sm text-muted tabular-nums" aria-hidden="true">
        <span>
          {Math.round(elapsed() / 1000)} s
          <Show when={left()}>
            {" · "}
            {labels().left.replace("{s}", String(Math.ceil(left() / 1000)))}
          </Show>
        </span>
        <Show when={left()}>
          <span class="h-1 overflow-hidden rounded-full bg-foreground/20">
            <span
              class="block h-full rounded-full bg-foreground transition-[width] duration-1000 ease-linear motion-reduce:transition-none"
              style={{ width: `${(100 * elapsed()) / (elapsed() + left())}%` }}
            />
          </span>
        </Show>
      </span>
    </span>
  );
}
