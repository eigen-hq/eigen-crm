// What one can say to the line, in words that fit the page one is on.
import { t } from "@cell/app";

export function ideas(path: string): string[] {
  if (path === "/deals") return [t("Wie stehen wir?", "How do we stand?"), t("Warum haben wir zuletzt verloren?", "Why did we lose lately?"), t("Was hängt gerade fest?", "What is stuck right now?"), t("Jan hat gerade zugesagt", "Jan just said yes")];
  if (path === "/companies") return [t("Wer hat lange nichts von uns gehört?", "Who has not heard from us in a while?"), t("Ich bin bis Freitag weg, Ben übernimmt", "I am away until Friday, Ben takes over"), t("Visitenkarte hierher ziehen, ich trage sie ein", "Drop a business card here, I will add it")];
  if (/^\/companies\//.test(path)) return [t("Ich habe gerade mit ihnen telefoniert, sie wollen …", "I just spoke with them, they want …"), t("Was haben wir ihnen zuletzt angeboten?", "What did we offer them last?"), t("Schreib ihnen, dass wir Montag kommen", "Write them that we come on Monday")];
  if (path === "/promises") return [t("Was ist diese Woche fällig?", "What is due this week?"), t("Das Angebot ist schon raus", "The offer is out already"), t("Ich habe Nadine versprochen, …", "I promised Nadine to …")];
  if (path === "/questions") return [t("Wer nutzt heute schon etwas Ähnliches?", "Who uses something like it today?"), t("Wer hat nach einem Rabatt gefragt?", "Who asked for a discount?")];
  if (path === "/find") return [t("Such mir Hotels in Kiel mit eigenem Café", "Find me hotels in Kiel with their own café"), t("Wer ist unseren besten Kunden ähnlich?", "Who is like our best customers?")];
  if (path.startsWith("/settings")) return [t("Wer hat noch die alte Preisliste?", "Who still has the old price list?"), t("Schreib kürzer und ohne Floskeln", "Write shorter and without phrases"), t("Wer schaut hier alles hinein?", "Who can look in here?")];
  return [t("Wer wartet gerade auf uns?", "Who is waiting for us right now?"), t("Ich habe gerade mit Jan telefoniert, er will …", "I just spoke with Jan, he wants …"), t("Was muss ich vor dem nächsten Termin wissen?", "What do I need to know before the next meeting?"), t("Schreib Nadine, dass wir Montag kommen", "Write Nadine that we come on Monday")];
}
