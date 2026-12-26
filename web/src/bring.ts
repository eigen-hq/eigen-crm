// A list of customers in one go: the window for the file opens where somebody asks for it, and the next thing
// they see is what comes of it. Without a file at hand, the page of the list says how to get one.
import { go, t, tell } from "@cell/app";

/** Everything Take.svelte reads. */
export const lists = ".xlsx,.xls,.ods,.csv,.tsv,.txt,.vcf,.pdf,image/*";

let picked: File[] = [];
/** The files somebody just picked, once. */
export const taken = () => picked.splice(0);

export function bringList() {
  const from = Object.assign(document.createElement("input"), { type: "file", accept: lists, multiple: true });
  from.onchange = () => {
    picked = [...(from.files ?? [])];
    if (picked.length) void go("/list");
  };
  from.oncancel = () => tell(t("Keine Datei zur Hand?", "No file to hand?"), { button: { label: t("So kommst du an die Liste", "How to get the list"), press: () => void go("/list") } });
  from.click();
}
