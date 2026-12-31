/** A language as Talk serves it (internal/language). */
export interface Language {
  code: string;
  name: string;
  registers: { id: string }[] | null;
  labels: Labels;
}

export interface Labels {
  start: string;
  intro: string;
  introAuto: string;
  introHost: string;
  introJoin: string;
  scan: string;
  continue: string;
  hold: string;
  opening: string;
  release: string;
  listening: string;
  waiting: string;
  replay: string;
  stop: string;
  end: string;
  settings: string;
  layout: string;
  halves: string;
  flip: string;
  phones: string;
  manual: string;
  auto: string;
  swap: string;
  own: string;
  talk: string;
  languages: string;
  showSpeed: string;
  done: string;
  showBig: string;
  saved: string;
  edit: string;
  add: string;
  delete: string;
  example: string;
  /** The saved phrases a new phone starts with: some to make one's own, and some anyone may use. */
  examples: string[];
  usual: string[];
  photo: string;
  names: string;
  addName: string;
  loading: Record<Load["model"] | "waiting" | "left", string>;
  speed: Record<
    | "title"
    | "total"
    | "heard"
    | "translated"
    | "spoken"
    | "connection"
    | "microphone"
    | "typical"
    | "slowest"
    | "phrases",
    string
  >;
  registers: Record<string, string>;
  notes: Record<Note, string>;
}

/** The model somebody waits for, and for how long in milliseconds (internal/web/session.go). */
export interface Load {
  model: "recognition" | "translation" | "speech";
  /** It has yet to start loading, as another model is using the card. */
  waiting?: boolean;
  elapsed?: number;
  /** About how much longer it will load, if that is known. */
  left?: number;
}

/** What a half may tell its reader under the text. */
export type Note =
  | "away"
  | "blank"
  | "busy"
  | "denied"
  | "ended"
  | "failed"
  | "gone"
  | "loading"
  | "microphone"
  | "numbers"
  | "offline"
  | "own"
  | "paused"
  | "photo"
  | "reconnecting"
  | "short"
  | "silent"
  | "unready"
  | "words";

/** What a turn asks of Talk (internal/web/session.go). */
export type Request =
  | {
      type: "talk";
      from: string;
      to: string;
      /** Whether the speaker may have been the other of the two. */
      either?: boolean;
      /** Stays the same when a phrase is sent again. */
      phrase: number;
      registers: Record<string, string>;
      /** Languages whose speakers agreed to have their voice copied. */
      own: string[];
      /** A saved phrase, in place of speech. */
      text?: string;
      /** The listed names, spelled in the two languages. */
      names: Record<string, string>[];
    }
  | { type: "speak"; from?: string; to: string; text: string };

export type Talk = Extract<Request, { type: "talk" }>;

/** `theirs` marks what the other phone's person said, which answers no turn of this phone. */
export type Reply = { turn: number; theirs?: boolean } & (
  | { type: "partner"; here: boolean }
  | { type: "ready" | "working" }
  /** Without a model once nothing is loading any more. */
  | ({ type: "loading" } & (Load | { model?: undefined }))
  | { type: "speaker"; from: string }
  | { type: "caption"; text: string; settled?: number }
  | {
      type: "translation";
      text: string;
      translation: string;
      doubt?: "numbers" | "words";
      heard?: number;
      translated?: number;
    }
  | { type: "speech"; rate: number; spoken?: number }
  | { type: "spoken" }
  | { type: "failed"; reason: "failed" | "silent" }
);

export async function languages(): Promise<Language[]> {
  const response = await fetch("api/languages");
  if (!response.ok) throw new Error(`Languages returned HTTP ${response.status}`);
  return response.json();
}

/** One line of a photographed menu or sign (internal/interpret/photo.go). */
export interface Line {
  original: string;
  price: string;
  translation: string;
  doubt?: "numbers" | "words";
}

/** The longest side Talk's model needs to read a menu, in pixels. */
const LONGEST = 1600;

/** Has Talk translate the text in a photo, which is shrunk here first. */
export async function translatePhoto(file: File, from: string, to: string, signal: AbortSignal) {
  const image = await createImageBitmap(file);
  const scale = Math.min(1, LONGEST / Math.max(image.width, image.height));
  const canvas = document.createElement("canvas");
  canvas.width = Math.round(image.width * scale);
  canvas.height = Math.round(image.height * scale);
  canvas.getContext("2d")!.drawImage(image, 0, 0, canvas.width, canvas.height);
  image.close();
  const body = await new Promise<Blob | null>((done) => canvas.toBlob(done, "image/jpeg", 0.8));
  return fetch(`api/photo?${new URLSearchParams({ from, to })}`, { method: "POST", body, signal });
}

/** Whether a sign-in in front of Talk now answers for it, as Cloudflare Access does once it expires. */
export async function signedOut() {
  const response = await fetch("api/ping", { redirect: "manual" }).catch(() => undefined);
  return response?.type === "opaqueredirect";
}
