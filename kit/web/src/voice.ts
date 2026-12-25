// Speaking into the line: the browser records, the cell's own speech model
// writes it down. The recording is not kept. Without a network it goes along
// as a file, and is written down when it arrives (kit/app/later.go); so does
// one the model had no room for.
import { asFault, Fault, hear } from "./api.ts";
import { here } from "./me.svelte.ts";
import { tell } from "./say.svelte.ts";
import { talk } from "./talk.svelte.ts";
import { t } from "./words.ts";

/** Whether a file is such a recording, by its name. */
export const spoken = (name: string) => /^(Aufnahme|Recording)\.\w+$/.test(name);

export const canSpeak = "mediaDevices" in navigator && "MediaRecorder" in globalThis;
const why = (name: string) =>
  name === "NotAllowedError"
    ? t("Dein Browser lässt mich nicht an das Mikrofon. | | Erlaube es neben der Adresse der Seite.", "Your browser does not let me use the microphone. | | Allow it next to the page's address.")
    : name === "NotFoundError"
      ? t("Ich finde kein Mikrofon. | | Schließ eines an oder schreib es mir.", "I find no microphone. | | Connect one, or write to me.")
      : t("Das Mikrofon ging nicht an. | | Schließ andere Programme, die es nutzen, oder schreib es mir.", "The microphone did not start. | | Close other programs that use it, or write to me.");

export type Listening = { level(): number; stop(): Promise<string>; cancel(): void };

/** The example has nothing that listens: the app gives it a sentence for each kind of thing one may be at, and nothing is recorded. */
function example(said: string): Listening {
  const from = performance.now();
  return {
    level: () => Math.abs(Math.sin((performance.now() - from) / 90) * Math.sin((performance.now() - from) / 410)) * 0.8,
    async stop() {
      await new Promise((r) => setTimeout(r, 600));
      tell(t("Das ist ein vorbereiteter Satz: Im Beispiel höre ich nicht wirklich zu.", "This is a prepared sentence: in the example I am not really listening."));
      return said;
    },
    cancel() {},
  };
}

/** Listens until stop, which answers what was said. about: the kind of thing it belongs to, when that is not what the page shows. */
export async function listen(about = talk.ref.split("/")[0]!): Promise<Listening> {
  const said: Record<string, string> | undefined = here.me?.more.said;
  if (said) return example(said[about] ?? said[""] ?? "");
  const stream = await navigator.mediaDevices.getUserMedia({ audio: { echoCancellation: true, noiseSuppression: true } }).catch((e: unknown) => {
    const [error = "", detail = "", next = ""] = why(e instanceof DOMException ? e.name : "").split(" | ");
    throw new Fault({ error, detail, next, code: "input" });
  });
  const audio = new AudioContext(), see = audio.createAnalyser(), rec = new MediaRecorder(stream), parts: Blob[] = [];
  see.fftSize = 512;
  audio.createMediaStreamSource(stream).connect(see);
  const buf = new Uint8Array(see.fftSize);
  rec.ondataavailable = (e) => e.data.size && parts.push(e.data);
  const over = new Promise<void>((r) => (rec.onstop = () => r()));
  rec.start(250);
  const end = () => {
    if (rec.state !== "inactive") rec.stop();
    stream.getTracks().forEach((x) => x.stop());
    void audio.close();
  };
  const limit = setTimeout(end, 5 * 60_000);
  return {
    level() {
      see.getByteTimeDomainData(buf);
      return Math.min(1, Math.sqrt(buf.reduce((a, x) => a + ((x - 128) / 128) ** 2, 0) / buf.length) * 5);
    },
    async stop() {
      clearTimeout(limit);
      end();
      await over;
      const sound = new Blob(parts, { type: rec.mimeType || "audio/webm" });
      return hear(sound).catch(async (e: unknown) => {
        const { message, code, detail, raw } = asFault(e);
        if (code !== "away" && code !== "speech-away") throw e;
        await talk.take([new File([sound], `${t("Aufnahme", "Recording")}.${sound.type.includes("mp4") ? "m4a" : "webm"}`, { type: sound.type })]);
        if (code === "away") return "";
        throw new Fault({ error: message, code, detail, raw, next: t("Tipp es kurz ein. Oder schick die Aufnahme aus der Zeile ab, dann höre ich sie an, sobald es wieder geht.", "Type it in a few words. Or send the recording from the line, and I will listen to it as soon as I can again.") });
      });
    },
    cancel() {
      clearTimeout(limit);
      end();
    },
  };
}
