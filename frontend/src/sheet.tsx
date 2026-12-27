import type { JSX } from "@solidjs/web";

/** A small sheet over the screen, closed by its button, Escape or a tap outside. */
export function Sheet(props: {
  ref: (el: HTMLDialogElement) => void;
  title: string;
  done: string;
  onClose?: () => void;
  children: JSX.Element;
}) {
  return (
    <dialog
      ref={props.ref}
      class="m-auto w-[min(22rem,calc(100%-2rem))] rounded-3xl bg-background p-6 dark:bg-surface text-foreground backdrop:bg-black/50"
      onClose={() => props.onClose?.()}
      onClick={(e) => e.target === e.currentTarget && e.currentTarget.close()}
    >
      <form method="dialog" class="flex flex-col gap-5">
        {/* Takes the focus, or the first control would open outlined. */}
        <h2 autofocus tabindex={-1} class="text-xl font-semibold outline-hidden">
          {props.title}
        </h2>
        {props.children}
        <button
          type="submit"
          class="min-h-11 rounded-xl bg-foreground px-4 text-base font-semibold text-background focus-visible:focus-ring"
        >
          {props.done}
        </button>
      </form>
    </dialog>
  );
}
