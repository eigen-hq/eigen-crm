// What one can say to the line, in words that fit the page one is on.
import { t } from "@cell/app";
import { mine } from "./mine.svelte";

/** The Monday and Friday of a week some weeks away, and the Thursday before: an example that is always still to come. */
function shut(): [string, string, string] {
  const monday = new Date();
  monday.setDate(monday.getDate() + 28 - ((monday.getDay() + 6) % 7));
  const say = (add: number) => new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + add).toLocaleDateString(t("de-DE", "en-GB"), { day: "numeric", month: "long" });
  return [say(0), say(4), say(-4)];
}
const closed = () => ((s) => t(`Schreib allen Kunden, dass wir vom ${s[0]} bis ${s[1]} zu haben, Bestellungen bitte bis zum ${s[2]}`, `Write to all customers that we are closed from ${s[0]} to ${s[1]}, please order by ${s[2]}`))(shut());

export function ideas(path: string): string[] {
  // The first day: only what works without anybody in here.
  if (mine.empty && path !== "/find") return [t("Café Nordlicht in Kiel kauft jetzt bei uns", "Café Nordlicht in Kiel now buys from us"), t("Visitenkarte hierher ziehen, ich trage sie ein", "Drop a business card here and I will add it"), t("Wer schaut hier alles hinein?", "Who can see what is in here?")];
  if (path === "/deals") return [t("Wie stehen wir?", "How do we stand?"), t("Im ersten Quartal wollen wir 60.000 € neu gewinnen", "In the first quarter we want to win €60,000 of new business"), t("Was hängt gerade fest?", "What is stuck right now?"), t("Jan hat gerade zugesagt", "Jan just said yes")];
  if (path === "/deals/past") return [t("Warum haben wir zuletzt verloren?", "Why did we lose lately?"), t("Woher kommen unsere besten Kunden?", "Where do our best customers come from?"), t("Astra hat bis Ende März verlängert", "Astra has extended until the end of March")];
  if (path === "/companies") return [t("Wer hat lange nichts von uns gehört?", "Who has not heard from us in a while?"), closed(), t("Ich bin bis Freitag weg, Ben übernimmt", "I am away until Friday, Ben takes over"), t("Visitenkarte hierher ziehen, ich trage sie ein", "Drop a business card here, I will add it")];
  if (/^\/companies\//.test(path)) return [t("Ich habe gerade mit ihnen telefoniert, sie wollen …", "I just spoke with them, they want …"), t("Was haben wir ihnen zuletzt angeboten?", "What did we offer them last?"), t("Schreib ihnen, dass wir Montag kommen", "Write them that we come on Monday")];
  if (path === "/promises") return [t("Was ist diese Woche fällig?", "What is due this week?"), t("Das Angebot ist schon raus", "The offer is out already"), t("Ich habe Nadine versprochen, …", "I promised Nadine to …")];
  if (path.startsWith("/many")) return [closed(), t("Schreib allen Kunden, dass Anna ab Februar ihre Ansprechpartnerin ist", "Write to all customers that Anna is their contact from February")];
  if (path === "/questions") return [t("Wer nutzt heute schon etwas Ähnliches?", "Who uses something like it today?"), t("Wer hat nach einem Rabatt gefragt?", "Who asked for a discount?")];
  if (path === "/find") return [t("Such mir Hotels in Kiel mit eigenem Café", "Find me hotels in Kiel with their own café"), t("Wer ist unseren besten Kunden ähnlich?", "Who is like our best customers?")];
  if (path.startsWith("/settings")) return [t("Wer hat noch die alte Preisliste?", "Who still has the old price list?"), t("Schreib kürzer und ohne Floskeln", "Write shorter and without phrases"), t("Wer schaut hier alles hinein?", "Who can look in here?")];
  return [t("Wer wartet gerade auf uns?", "Who is waiting for us right now?"), closed(), t("Ich habe gerade mit Jan telefoniert, er will …", "I just spoke with Jan, he wants …"), t("Was muss ich vor dem nächsten Termin wissen?", "What do I need to know before the next meeting?"), t("Schreib Nadine, dass wir Montag kommen", "Write Nadine that we come on Monday")];
}
