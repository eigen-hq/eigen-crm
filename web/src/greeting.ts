import { t } from "@cell/app";
export function greeting(name: string) {
  const h = new Date().getHours();
  const [de, en] = h < 5 ? ["Gute Nacht", "Good night"] : h < 11 ? ["Guten Morgen", "Good morning"] : h < 18 ? ["Guten Tag", "Good afternoon"] : ["Guten Abend", "Good evening"];
  return name ? `${t(de, en)}, ${name}.` : `${t(de, en)}.`;
}
