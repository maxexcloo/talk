import "./theme/index.css";
import { render } from "@solidjs/web";

import { languages } from "./api.ts";
import { App } from "./app.tsx";

// iOS ignores `user-scalable=no`, and two people's hands would zoom the page. A long press is always
// someone talking, never a selection or a menu, except where something is typed.
for (const type of ["contextmenu", "gesturechange", "gesturestart", "selectstart"])
  document.addEventListener(type, (e) => {
    if (!(e.target instanceof HTMLTextAreaElement || e.target instanceof HTMLInputElement))
      e.preventDefault();
  });

const all = await languages();
// A guest's link holds the room, their language and the other person's.
const [room, ...codes] = location.pathname.endsWith("/guest/")
  ? location.hash.slice(1).split("/")
  : [];
const root = document.getElementById("root")!;
root.className = "h-full";
render(
  () => (
    <App languages={all} guest={room ? { room, near: codes[0]!, far: codes[1]! } : undefined} />
  ),
  root,
);
