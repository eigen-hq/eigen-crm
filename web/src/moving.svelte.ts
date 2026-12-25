// A deal goes to another stage: by hand, by its menu, from any page that shows deals.
import { Doing, say, t, tell } from "@cell/app";
import { api, stages, type Deal } from "./api";

export class Moving {
  /** What a person is to say more about: what decided it, or the deal itself. */
  ask = $state.raw<Deal>();
  edit = $state.raw<Deal>();
  /** They stop: when, and why. */
  leave = $state.raw<Deal>();
  #doing = new Doing();

  to = (d: Deal, to: Deal["stage"]) =>
    d.stage === to
      ? undefined
      : this.#doing.do(async () => {
          await api.updateDeal({ id: d.id, stage: to });
          if (to === "lost") this.ask = d;
          else tell(to === "won" ? t(`${d.company} ist gewonnen. Glückwunsch.`, `${d.company} is won. Congratulations.`) : t(`${d.company} steht jetzt bei „${say(stages.find((s) => s.id === to)!.name)}“.`, `${d.company} now stands at “${say(stages.find((s) => s.id === to)!.name)}”.`), { undo: true });
        });

  ways = (d: Deal) => [
    ...stages.filter((s) => s.id !== d.stage).map((s) => ({ label: say(s.name), press: () => void this.to(d, s.id) })),
    "-" as const,
    ...(d.runs ? [{ label: t("Sie hören auf", "They stop"), press: () => (this.leave = d) }] : []),
    { label: t("Ändern", "Change"), press: () => (this.edit = d) },
  ];
}
