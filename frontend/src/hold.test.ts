import { flush } from "solid-js";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { Language } from "./api.ts";
import type { Conversation } from "./conversation.ts";

vi.mock("./audio/capture.worklet.ts?worker&url", () => ({ default: "capture.js" }));

/** A microphone track, as the browser hands one out. */
class Track extends EventTarget {
  stopped = false;
  stop() {
    this.stopped = true;
  }
}

/** The capture node of the microphone opened last, whose worklet is the test. */
class Capture {
  static last: Capture;
  recording = false;
  port = {
    onmessage: undefined as ((event: { data: unknown }) => void) | undefined,
    postMessage: (data: string) => {
      this.recording = data === "start";
      if (data === "stop") this.port.onmessage?.({ data: "stopped" });
    },
  };
  constructor() {
    Capture.last = this;
  }
  /** The microphone gives a frame of sound. */
  hear() {
    if (this.recording) this.port.onmessage!({ data: new ArrayBuffer(1280) });
  }
}

class Context extends EventTarget {
  state = "running";
  sampleRate = 48000;
  currentTime = 0;
  audioWorklet = { addModule: async () => {} };
  createMediaStreamSource = () => ({ connect() {}, disconnect() {} });
  async resume() {}
  async close() {}
}

class Socket extends EventTarget {
  static OPEN = 1;
  static last: Socket;
  readyState = 1;
  sent: unknown[] = [];
  constructor() {
    super();
    Socket.last = this;
  }
  send(data: string | ArrayBuffer) {
    this.sent.push(typeof data === "string" ? JSON.parse(data).type : "sound");
  }
  close() {}
}

const [near, far] = ["en", "ko"].map((code) => ({ code }) as Language);
let tracks: Track[];
let conversation: Conversation;

beforeEach(async () => {
  vi.useFakeTimers();
  // Another test's stand-in for the microphone must not be this one's.
  vi.resetModules();
  vi.doUnmock("./audio/audio.ts");
  tracks = [];
  vi.stubGlobal("document", { addEventListener() {} });
  vi.stubGlobal("location", { href: "https://talk.example/" });
  vi.stubGlobal("AudioContext", Context);
  vi.stubGlobal("AudioWorkletNode", Capture);
  vi.stubGlobal("WebSocket", Socket);
  vi.stubGlobal("navigator", {
    mediaDevices: {
      async getUserMedia() {
        const track = new Track();
        tracks.push(track);
        return { getAudioTracks: () => [track], getTracks: () => [track] };
      },
    },
  });
  const { createConversation } = await import("./conversation.ts");
  conversation = createConversation({ near: near!, far: far! });
  await conversation.start();
  flush();
});

afterEach(() => {
  conversation.end();
  vi.useRealTimers();
  vi.unstubAllGlobals();
});

/** Holds the near side for a while, with or without the microphone giving sound, and lets go. */
async function hold(ms: number, sound: boolean, cancelled = false) {
  conversation.press(near!);
  await vi.advanceTimersByTimeAsync(0);
  if (sound) Capture.last.hear();
  await vi.advanceTimersByTimeAsync(ms);
  if (sound) Capture.last.hear();
  flush();
  const amber = conversation.recording();
  await conversation.release(cancelled);
  await vi.advanceTimersByTimeAsync(0);
  flush();
  return amber;
}

test("a short press asks to keep holding and keeps the microphone", async () => {
  expect(await hold(100, false)).toBe(false);
  expect(conversation.note()).toEqual({ is: "short", on: "en" });
  expect(await hold(100, true)).toBe(true);
  expect(conversation.note()).toEqual({ is: "short", on: "en" });
  expect(tracks.map((track) => track.stopped)).toEqual([false]);
  expect(Socket.last.sent).toEqual([]);
});

test("a long hold that hears nothing closes the microphone, and the next opens a new one", async () => {
  expect(await hold(2000, false)).toBe(false);
  expect(conversation.note()).toEqual({ is: "unready", on: "en" });
  expect(tracks.map((track) => track.stopped)).toEqual([true]);
  expect(Socket.last.sent).toEqual([]);

  expect(await hold(2000, true)).toBe(true);
  expect(tracks).toHaveLength(2);
  expect(conversation.note()).toBeUndefined();
  expect(conversation.waiting()).toBe(true);
  expect(Socket.last.sent).toEqual(["talk", "sound", "sound", "done"]);
});

test("a hold that is heard is sent", async () => {
  expect(await hold(2000, true)).toBe(true);
  expect(conversation.note()).toBeUndefined();
  expect(conversation.waiting()).toBe(true);
  expect(Socket.last.sent).toEqual(["talk", "sound", "sound", "done"]);
  expect(tracks).toHaveLength(1);
});

test("a hold the phone took away does not say it was let go too soon", async () => {
  expect(await hold(2000, true, true)).toBe(true);
  expect(conversation.note()).toEqual({ is: "failed", on: "en" });
  expect(conversation.waiting()).toBe(false);
  expect(Socket.last.sent).toEqual(["talk", "sound", "sound", "cancel"]);
  expect(tracks.map((track) => track.stopped)).toEqual([false]);
});
