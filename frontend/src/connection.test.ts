import { beforeEach, expect, test, vi } from "vitest";

import type { Reply, Request } from "./api.ts";
import { Connection } from "./connection.ts";

/** A socket whose other end is the test. */
class Socket extends EventTarget {
  static all: Socket[] = [];
  readyState = 0;
  binaryType = "";
  sent: unknown[] = [];
  constructor() {
    super();
    Socket.all.push(this);
  }
  send(data: string | ArrayBuffer) {
    this.sent.push(typeof data === "string" ? JSON.parse(data) : "sound");
  }
  close(code = 1000) {
    if (this.readyState === 3) return;
    this.readyState = 3;
    this.dispatchEvent(Object.assign(new Event("close"), { code }));
  }
  open() {
    this.readyState = 1;
    this.dispatchEvent(new Event("open"));
  }
  reply(reply: Reply | ArrayBuffer) {
    const data = reply instanceof ArrayBuffer ? reply : JSON.stringify(reply);
    this.dispatchEvent(Object.assign(new Event("message"), { data }));
  }
}

const talk: Request = {
  type: "talk",
  from: "en",
  to: "ko",
  phrase: 1,
  registers: { ko: "polite" },
  own: [],
  names: [],
};
const listener = {
  reply: vi.fn(),
  sound: vi.fn(),
  connected: vi.fn(),
  refused: vi.fn(),
  lost: vi.fn(),
  ended: vi.fn(),
};
const latest = () => Socket.all.at(-1)!;

beforeEach(() => {
  vi.useFakeTimers();
  vi.clearAllMocks();
  Socket.all = [];
  vi.stubGlobal("WebSocket", { OPEN: 1 });
});
const connect = () => new Connection(() => new Socket() as unknown as WebSocket, listener);

test("a turn cut off by a dropped connection is sent again whole", () => {
  const connection = connect();
  latest().open();
  connection.begin(talk);
  connection.audio(new ArrayBuffer(2));
  latest().close(1006);
  connection.audio(new ArrayBuffer(2));
  connection.finish();
  vi.advanceTimersByTime(300);
  latest().open();
  expect(Socket.all).toHaveLength(2);
  expect(latest().sent).toEqual([
    { ...talk, turn: 1 },
    "sound",
    "sound",
    { type: "done", turn: 1 },
  ]);
});

test("a connection that goes quiet when a reply is due is replaced", () => {
  const connection = connect();
  latest().open();
  connection.begin(talk);
  latest().reply({ type: "ready", turn: 1 });
  vi.advanceTimersByTime(20_000);
  expect(Socket.all).toHaveLength(1);
  connection.finish();
  vi.advanceTimersByTime(7000);
  expect(Socket.all).toHaveLength(2);
});

test("a drop after the translation only says it again", () => {
  const connection = connect();
  latest().open();
  connection.begin(talk);
  connection.finish();
  latest().reply({ type: "translation", turn: 1, text: "Hi", translation: "안녕" });
  latest().reply({ type: "speech", turn: 1, rate: 44100 });
  latest().reply(new ArrayBuffer(2));
  expect(listener.sound).toHaveBeenCalledTimes(1);
  latest().close(1006);
  vi.advanceTimersByTime(300);
  latest().open();
  expect(latest().sent).toEqual([{ type: "speak", to: "ko", text: "안녕", turn: 1 }]);
});

test("a turn that can't get through is given up", () => {
  const connection = connect();
  connection.begin(talk);
  connection.finish();
  for (let i = 0; i < 40; i++) {
    latest().close(1006);
    vi.advanceTimersByTime(1000);
  }
  expect(listener.lost).toHaveBeenCalledTimes(1);
});

test("sound from the turn before is not played", () => {
  const connection = connect();
  latest().open();
  connection.begin(talk);
  latest().reply({ type: "speech", turn: 1, rate: 44100 });
  connection.begin(talk);
  latest().reply(new ArrayBuffer(2));
  expect(listener.sound).not.toHaveBeenCalled();
});

test("an idle close ends the conversation without reconnecting", () => {
  connect();
  latest().open();
  latest().close(4000);
  vi.advanceTimersByTime(10_000);
  expect(listener.ended).toHaveBeenCalledWith("ended");
  expect(Socket.all).toHaveLength(1);
});

test("somebody who takes their voice back is not copied from a phrase sent again", () => {
  const connection = connect();
  latest().open();
  connection.begin({ ...talk, own: ["en", "ko"] });
  connection.disown("en");
  expect(latest().sent.at(-1)).toEqual({ type: "disown", from: "en" });
  latest().close(1006);
  vi.advanceTimersByTime(250);
  latest().open();
  expect(latest().sent[0]).toMatchObject({ type: "talk", own: ["ko"] });
});

test("what is loading is told whether or not anyone has spoken", () => {
  connect();
  latest().open();
  const loading: Reply = { type: "loading", turn: 0, model: "speech", elapsed: 1000, left: 4000 };
  latest().reply(loading);
  expect(listener.reply).toHaveBeenCalledWith(loading);
});
