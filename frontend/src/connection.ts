import type { Reply, Request } from "./api.ts";

/** Close codes from Talk (internal/web/session.go); any other close reconnects. */
const IDLE = 4000;
const INVALID = 4001;
const BUSY = 4002;
const GONE = 4003;
/** What the app closes with when its person ends the conversation, rather than leaves it a while. */
const ENDED = 4004;
/** How long Talk may stay quiet when it owes a reply before the connection counts as dead. */
const SILENCE_MS = 6000;
/** How long a turn waits for a dropped connection before it is given up. */
const GIVE_UP_MS = 15_000;

interface Turn {
  id: number;
  request: Request;
  frames: ArrayBuffer[];
  finished: boolean;
}

interface Listener {
  reply(reply: Reply): void;
  sound(data: ArrayBuffer): void;
  connected(connected: boolean): void;
  /** A connection closed without ever opening, as when a sign-in in front of Talk has expired. */
  refused(): void;
  /** The turn could not be delivered. */
  lost(): void;
  /** Talk ended the conversation: nobody spoke, or too many others are talking. */
  ended(because: "ended" | "busy" | "failed" | "gone"): void;
}

/**
 * One conversation's WebSocket. Mobile data drops without a word, so the turn under way is kept in
 * memory until it is answered and sent again, whole, over a new connection.
 */
export class Connection {
  #open: () => WebSocket;
  #listener: Listener;
  #socket?: WebSocket;
  #turn?: Turn;
  #last = 0;
  #sounding = false;
  /** The sound coming is the other phone's person. */
  #theirs = false;
  #attempts = 0;
  #closed = false;
  #retry?: ReturnType<typeof setTimeout>;
  #silence?: ReturnType<typeof setTimeout>;
  #giveUp?: ReturnType<typeof setTimeout>;

  constructor(open: () => WebSocket, listener: Listener) {
    this.#open = open;
    this.#listener = listener;
    this.#connect();
  }

  /** Starts a turn, ending the one before. */
  begin(request: Request) {
    this.#settle();
    this.#turn = { id: ++this.#last, request, frames: [], finished: request.type === "speak" };
    if (this.#live()) this.#deliver();
    else this.#reconnectNow();
  }

  audio(frame: ArrayBuffer) {
    this.#turn?.frames.push(frame);
    if (this.#live()) this.#socket!.send(frame);
  }

  finish() {
    if (!this.#turn) return;
    this.#turn.finished = true;
    if (this.#live()) this.#send({ type: "done", turn: this.#turn.id });
    this.#expect();
  }

  cancel() {
    if (this.#turn && this.#live()) this.#send({ type: "cancel", turn: this.#turn.id });
    this.#settle();
    // Whatever the old turn still sends is not the current one's.
    this.#last++;
  }

  /** Has Talk drop somebody's voice, and what it was to be copied from. */
  disown(from: string) {
    const request = this.#turn?.request;
    if (request?.type === "talk")
      this.#turn!.request = { ...request, own: request.own.filter((code) => code !== from) };
    if (this.#live()) this.#send({ type: "disown", from });
  }

  close(ended = false) {
    this.#closed = true;
    this.#settle();
    clearTimeout(this.#retry);
    this.#socket?.close(ended ? ENDED : undefined);
  }

  #live() {
    return this.#socket?.readyState === WebSocket.OPEN;
  }

  #send(message: object) {
    this.#socket!.send(JSON.stringify(message));
  }

  #settle() {
    this.#turn = undefined;
    this.#sounding = false;
    clearTimeout(this.#silence);
    clearTimeout(this.#giveUp);
    this.#giveUp = undefined;
  }

  #deliver() {
    const turn = this.#turn!;
    this.#send({ ...turn.request, turn: turn.id });
    for (const frame of turn.frames) this.#socket!.send(frame);
    if (turn.finished && turn.request.type === "talk") this.#send({ type: "done", turn: turn.id });
    this.#expect();
  }

  /** Expects word from Talk soon. */
  #expect() {
    clearTimeout(this.#silence);
    this.#silence = setTimeout(() => this.#dropped(), SILENCE_MS);
  }

  #connect() {
    const socket = this.#open();
    this.#socket = socket;
    socket.binaryType = "arraybuffer";
    let opened = false;
    socket.addEventListener("open", () => {
      if (socket !== this.#socket) return;
      opened = true;
      this.#attempts = 0;
      clearTimeout(this.#giveUp);
      this.#giveUp = undefined;
      this.#listener.connected(true);
      if (this.#turn) this.#deliver();
    });
    socket.addEventListener("message", ({ data }) => {
      if (socket === this.#socket) this.#receive(data);
    });
    socket.addEventListener("close", ({ code }) => {
      if (socket !== this.#socket) return;
      if (!opened && !this.#closed) this.#listener.refused();
      if (this.#closed || ![IDLE, INVALID, BUSY, GONE].includes(code)) return this.#dropped();
      this.close();
      this.#listener.ended(
        code === IDLE ? "ended" : code === BUSY ? "busy" : code === GONE ? "gone" : "failed",
      );
    });
  }

  #receive(data: ArrayBuffer | string) {
    if (typeof data !== "string") {
      if (this.#theirs) return this.#listener.sound(data);
      if (!this.#sounding) return;
      this.#expect();
      this.#listener.sound(data);
      return;
    }
    const reply: Reply = JSON.parse(data);
    if (reply.type === "speech" || reply.type === "spoken")
      this.#theirs = reply.type === "speech" && !!reply.theirs;
    if (reply.theirs || reply.type === "partner" || reply.type === "loading")
      return this.#listener.reply(reply);
    if (reply.turn !== this.#last || !this.#turn) {
      this.#sounding = false;
      return;
    }
    // While someone is still talking Talk may have nothing to say.
    clearTimeout(this.#silence);
    if (this.#turn.finished) this.#expect();
    switch (reply.type) {
      case "speaker": {
        // Now that it is known who is talking, a dropped connection need not find out again.
        const { request } = this.#turn;
        if (request.type === "talk" && request.from !== reply.from)
          this.#turn.request = { ...request, from: reply.from, to: request.from };
        break;
      }
      case "translation": {
        // From here a dropped connection only has to say it again.
        const { request } = this.#turn;
        this.#turn.request = { type: "speak", to: request.to, text: reply.translation };
        this.#turn.frames = [];
        break;
      }
      case "speech":
        this.#sounding = true;
        break;
      case "spoken":
      case "failed":
        this.#settle();
        break;
    }
    this.#listener.reply(reply);
  }

  #dropped() {
    const socket = this.#socket;
    this.#socket = undefined;
    this.#sounding = this.#theirs = false;
    clearTimeout(this.#silence);
    socket?.close();
    if (this.#closed) return;
    this.#listener.connected(false);
    if (this.#turn)
      this.#giveUp ??= setTimeout(() => {
        this.#settle();
        this.#listener.lost();
      }, GIVE_UP_MS);
    clearTimeout(this.#retry);
    this.#retry = setTimeout(() => this.#connect(), Math.min(250 * 2 ** this.#attempts++, 4000));
  }

  /** Someone is waiting, so skips what is left of the wait between attempts. */
  #reconnectNow() {
    if (this.#socket) {
      this.#expect();
      return;
    }
    this.#attempts = 0;
    this.#dropped();
  }
}
