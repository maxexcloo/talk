import { flush } from "solid-js";
import { afterEach, expect, test, vi } from "vitest";

import type { Language } from "./api.ts";
import { createConversation } from "./conversation.ts";
import { change } from "./settings.ts";

vi.mock("./audio/audio.ts", () => ({
  Audio: { open: async () => ({ close() {}, finish: async () => {} }) },
  MicrophoneError: class extends Error {},
}));

afterEach(() => {
  change({ layout: "halves" });
  vi.unstubAllGlobals();
});

test("every conversation joins the room its link names", async () => {
  const joined: (string | null)[] = [];
  vi.stubGlobal("document", { addEventListener() {} });
  vi.stubGlobal("location", { href: "https://talk.example/" });
  vi.stubGlobal(
    "WebSocket",
    class extends EventTarget {
      constructor(url: URL) {
        super();
        joined.push(url.searchParams.get("room"));
      }
      close() {}
    },
  );
  change({ layout: "phones" });
  flush();
  const [near, far] = ["en", "ko"].map((code) => ({ code }) as Language);
  const phone = (room?: string) => {
    const conversation = createConversation({ near: near!, far: far!, room });
    return async () => {
      await conversation.start();
      flush();
      const linked = new URL(conversation.link()).hash.slice(1).split("/")[0];
      conversation.end();
      flush();
      return linked;
    };
  };
  const host = phone();
  const linked = [await host(), await host(), await phone("secret")()];
  expect(joined).toEqual(linked);
  expect(joined[2]).toBe("secret");
  expect(new Set(joined).size).toBe(3);
});
