// The side panel's two tabs: the squad on the shown turn and the round's
// log of events.
import { dashStatus, type Attack } from "./attacks";
import type { Turn } from "./contracts.gen";
import { causeText, type Death } from "./deaths";
import { $, el } from "./dom";
import type { State } from "./draw";
import { KINDS, type RoundEvent } from "./events";
import { evacuated } from "./exit";
import type { MouseGoal } from "./goals";
import { trailColour } from "./movement";
import { state } from "./store";

export const equipmentKeys = ["boots", "belt", "armor", "cap"] as const;
const itemNames = {
  coin: "Монеты",
  cheese: "Сыр",
  boots: "Сапоги",
  belt: "Пояс",
  armor: "Броня",
  cap: "Кепка",
};
const outcomes: Record<string, string> = {
  border: "Достигла границы карты",
  wall: "Упёрлась в стену",
  spawn: "Вход в стартовую зону закрыт",
  collision: "Путь перекрыла другая мышь",
  trap: "Сработала ловушка",
  teleport: "Попала в телепорт",
  invalid: "Команда отклонена",
  noCheese: "Не хватило сыра",
  dead: "Погибла",
  recalled: "Отозвана",
};

export const turnNoAt = (frame: number) =>
  (state.turns[frame]?.state as State | undefined)?.turnNo ?? frame + 1;
export const mouseTag = (id: string | undefined) =>
  id ? "№" + state.memory.mouseNo(id) : "";

// The round log: every event of the round, the ones still ahead of the
// shown turn dimmed. A click picks the event. The rows' classes and the
// scroll change only with the list or the shown turn, and reading the
// scroll forces a layout, so a call that changes neither stops early.
let feedShown: RoundEvent[] | undefined;
let feedIndex: number | undefined;
export function showFeed(
  events: RoundEvent[],
  index: number,
  pick: (e: RoundEvent) => void,
): void {
  const feed = $("feed");
  if (feedShown !== events) {
    feedShown = events;
    feedIndex = undefined;
    feed.replaceChildren(
      ...events.map((e) => {
        const row = el("li");
        row.style.setProperty("--c", KINDS[e.kind].colour);
        const who = el("b", "", mouseTag(e.mouse));
        if (e.mouse)
          who.style.color = trailColour(state.memory.mouseNo(e.mouse));
        row.append(
          el("span", "turn-no", String(turnNoAt(e.frame))),
          who,
          el("span", "", e.text),
        );
        row.onclick = () => pick(e);
        return row;
      }),
    );
    if (!events.length)
      feed.append(el("li", "empty-note", "Событий пока нет."));
  }
  if (feedIndex === index) return;
  feedIndex = index;
  let last: HTMLElement | undefined;
  events.forEach(({ frame }, i) => {
    const row = feed.children[i] as HTMLElement;
    row.classList.toggle("ahead", frame > index);
    row.classList.toggle("now", frame === index);
    if (frame <= index) last = row;
  });
  // Keep the newest event behind the shown turn in sight, within the list.
  if (last && !feed.matches(":hover")) {
    const top = last.offsetTop - feed.offsetTop;
    if (
      top < feed.scrollTop ||
      top + last.offsetHeight > feed.scrollTop + feed.clientHeight
    )
      feed.scrollTop = top - feed.clientHeight / 2;
  }
}

// What a mouse's last command came to, and whether that is bad news.
function resultOf(
  r: NonNullable<State["moves"]>[number],
  arena: State,
  loss: Death | undefined,
): { text: string; tone: string } {
  if (loss)
    return {
      text:
        loss.cause === "ball" || loss.cause === "hatch"
          ? causeText[loss.cause] + " · погибла"
          : causeText[loss.cause],
      tone: "incident",
    };
  if (evacuated(arena, r)) return { text: "Эвакуировалась", tone: "evacuated" };
  if (r.reason)
    return {
      text: outcomes[r.reason] ?? "Действие прервано",
      tone: "incident",
    };
  switch (r.action) {
    case "move":
      return {
        text:
          (r.steps ?? 0) > 0
            ? `Прошла клеток: ${r.steps}`
            : "Осталась на месте",
        tone: "",
      };
    case "dash":
      return { text: "Совершила рывок", tone: "" };
    case "heal":
      return { text: "Лечилась сыром", tone: "" };
    case "turn":
      return { text: "Повернулась", tone: "" };
    case "recall":
      return { text: "Отозвана", tone: "" };
    case "wait":
      return { text: "Ожидала", tone: "" };
    default:
      return { text: "Действие завершено", tone: "" };
  }
}

export function loadIcon(
  item: keyof typeof itemNames,
  count: number,
): HTMLElement {
  const load = el("span", "load");
  load.title = itemNames[item];
  const icon = document.createElementNS("http://www.w3.org/2000/svg", "svg");
  icon.setAttribute("aria-hidden", "true");
  const use = document.createElementNS(icon.namespaceURI, "use");
  use.setAttribute("href", "#item-" + item);
  icon.append(use);
  load.append(icon, String(count));
  return load;
}

// The squad tab: a card per mouse on the map, then one per mouse that
// left it this turn (evacuated or lost). A click on a mouse's card makes
// the camera follow it, a second one lets it go; a click on the card of
// one that left looks at where it did. Every card is three lines high whatever it says, so the list does
// not jump between turns: load, goal, result, each cut to one line with
// the whole text in its tooltip.
export function showSquad(
  t: Turn,
  arena: State,
  index: number,
  deaths: Death[],
  goals: MouseGoal[],
  attacks: Attack[],
  followed: string | undefined,
  follow: (id: string | undefined) => void,
  look: (pos: number[] | undefined) => void,
): void {
  const results = arena.moves ?? [];
  const note = (t.debug as { note?: unknown } | null)?.note;
  const noteLines = typeof note === "string" ? note.split("\n") : [];
  const mice = [...(arena.mice ?? [])].sort(
    (a, b) =>
      Number(state.memory.mouseNo(a.id)) - Number(state.memory.mouseNo(b.id)),
  );
  const cards: HTMLElement[] = mice.map((m) => {
    const no = state.memory.mouseNo(m.id);
    const card = el("button", "mouse");
    card.type = "button";
    card.setAttribute("aria-pressed", String(m.id === followed));
    card.style.setProperty("--c", trailColour(no));
    // The planner's own line about the mouse: the goal line is its digest.
    card.title =
      noteLines.find((l) => l.startsWith(m.id + ": ")) ??
      `Камера следит за мышью №${no} (${no})`;
    card.onclick = () => follow(m.id);
    const vitals = el("span", "vitals");
    const hp = m.hp ?? 0;
    const bar = el("span", hp > 50 ? "hp" : hp > 25 ? "hp mid" : "hp low");
    const fill = el("i");
    fill.style.width = `${Math.max(0, Math.min(100, hp))}%`;
    bar.append(fill);
    vitals.append(bar, m.hp === undefined ? "—" : String(m.hp));
    if (m.pocket?.coins) vitals.append(loadIcon("coin", m.pocket.coins));
    if (m.pocket?.cheese) vitals.append(loadIcon("cheese", m.pocket.cheese));
    for (const key of equipmentKeys)
      if (m.equipment?.[key]) vitals.append(loadIcon(key, m.equipment[key]));
    card.append(el("span", "no", no), vitals);

    const goal = goals.find((g) => g.id === m.id);
    const line = el("span", "goal", goal ? "→ " + goal.label : "");
    if (goal) {
      const cell = (p: number[]) => `[${p.join(", ")}]`;
      line.append(
        el(
          "small",
          "",
          (goal.target ? " " + cell(goal.target) : "") +
            (goal.cost === undefined ? "" : ` · до границы ${goal.cost} шаг.`) +
            (goal.via ? " · ход до " + cell(goal.via) : ""),
        ),
      );
      line.title = line.textContent!;
    }
    const attack = attacks.find((a) => a.mouse === m.id);
    const r = results.find((r) => r.mouseId === m.id);
    const result = r && resultOf(r, arena, undefined);
    const said = [
      attack &&
        `Атака на врага [${attack.to.join(", ")}] · ${dashStatus(t, state.turns[index + 1], attack.mouse)}`,
      result?.text,
    ]
      .filter(Boolean)
      .join(" · ");
    const outcome = el(
      "span",
      "result " + (attack ? "attack" : (result?.tone ?? "")),
      said,
    );
    outcome.title = said;
    card.append(line, outcome);
    return card;
  });
  for (const r of results) {
    if (!r.mouseId || mice.some((m) => m.id === r.mouseId)) continue;
    const no = state.memory.mouseNo(r.mouseId);
    const card = el("button", "mouse gone");
    card.type = "button";
    card.style.setProperty("--c", trailColour(no));
    card.onclick = () => look(r.position);
    const loss = deaths.find((d) => d.frame === index && d.id === r.mouseId);
    const { text, tone } = resultOf(r, arena, loss);
    const detail = el("span", "result", loss?.detail ?? "");
    detail.title = loss?.detail ?? "";
    card.append(
      el("span", "no", no),
      el("span", "result " + tone, text),
      detail,
    );
    cards.push(card);
  }
  if (!cards.length)
    cards.push(el("p", "empty-note", "На карте нет мышей отряда."));
  $("mice").replaceChildren(...cards);
  const reply = t.reply as { code?: number; errors?: unknown[] } | null;
  $("panel-note").hidden = !(reply?.code || reply?.errors?.length);
  $("panel-note").textContent = "Сервер отклонил команды на следующий ход.";
}

// The shown turn's command and the server's reply, under the round log,
// with the results that broke the bot's forecast of them.
export function showCommand(t: Turn): void {
  $("mismatch-list").replaceChildren(
    ...(t.mismatches ?? []).map((m) =>
      el("li", "", `${m.rule} · ${mouseTag(m.mouseId)}`),
    ),
  );
  $("command-json").textContent = JSON.stringify(
    { moves: t.moves, reply: t.reply },
    null,
    1,
  );
}
