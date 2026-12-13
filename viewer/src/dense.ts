// The dense numbers of a round (postmortem/README.md, section 1): the bot
// computes them in Go (model/dense) and serves them at /dense/<key>; this
// file only lays them out, one column per trip and one for the round.
import type { Header } from "./contracts.gen";
import type { Round, Trip } from "./dense.gen";

// The key the bot names a round's team log and dense numbers by.
export function roundKey(h: Header): string {
  return h.server + "-" + h.round.replace(/[\/\\: ]/g, "_");
}

const causes: Record<string, string> = {
  hatch: "люк",
  ball: "шар",
  enemy: "враг",
  spawn: "спавн",
  trap: "люк или шар",
  unknown: "неизвестно",
};

type Cell = string | number | undefined;
interface Row {
  label: string;
  title?: string;
  trip: (t: Trip) => Cell | [Cell, string];
  round?: Cell;
}

const dash = (v: Cell) => (v === undefined ? "—" : String(v));
const per100 = (v: number | undefined) =>
  v === undefined ? undefined : Math.round(v * 1000) / 10;

function rows(r: Round): Row[] {
  const order = Object.keys(causes);
  const present = (m: Record<string, number>) =>
    order.filter((c) => c in m && m[c] > 0);
  return [
    { label: "Начало, ход", trip: (t) => t.start },
    { label: "Мышей", trip: (t) => t.mice },
    {
      label: "Кольцо 1, ходов",
      title: "Ходов от появления до первой мыши внутри внешнего кольца",
      trip: (t) => t.ring1,
    },
    {
      label: "Кольцо 2, ходов",
      title: "Ходов от появления до первой мыши внутри внутреннего кольца",
      trip: (t) => t.ring2,
    },
    {
      label: "Выход, ходов",
      title: "Ходов от появления до первой эвакуации",
      trip: (t) => t.exit,
    },
    {
      label: "Ближе всех к центру",
      title: "Наименьшее расстояние до центра; в подсказке — по мышам",
      trip: (t) => [
        t.bestAll,
        Object.values(t.best)
          .sort((a, b) => a - b)
          .join(" · "),
      ],
    },
    {
      label: "Возврат на глубину, ходов",
      title: "Ходов до глубины, которой достиг прошлый отряд",
      trip: (t) => t.back,
    },
    {
      label: "Новых клеток",
      trip: (t) => t.newCells,
      round: r.newCells,
    },
    ...present(r.hpLost).map((c) => ({
      label: `HP на 100 клеток: ${causes[c]}`,
      title: "Потерянное здоровье на 100 новых клеток",
      trip: (t: Trip) => per100(t.hpPerCell[c]),
      round: per100(r.hpPerCell[c]),
    })),
    {
      label: "Монет за кольцом 2",
      title: "Сумма наибольшего числа монет каждой мыши внутри кольца 2",
      trip: (t) => t.coinsPast2,
    },
    ...present(r.deaths).map((c) => ({
      label: `Гибели: ${causes[c]}`,
      title: "В подсказке — ходы гибелей",
      trip: (t: Trip): [Cell, string] => {
        const turns = t.deaths.filter((d) => d.cause === c).map((d) => d.turn);
        return [turns.length, turns.length ? "ходы " + turns.join(", ") : ""];
      },
      round: r.deaths[c],
    })),
    {
      label: "Эвакуировано (монет)",
      trip: (t) => `${t.evacuated} (${t.coinsOut})`,
      round: `${r.evacuated} (${r.coinsOut})`,
    },
    { label: "Отозвано", trip: (t) => t.recalled },
    { label: "Убийства", trip: (t) => t.kills, round: r.kills },
    {
      label: "У спавна: убийства / гибели",
      title: "В полосе спавна: 26 клеток от края карты",
      trip: (t) => `${t.spawnKills} / ${t.spawnDeaths}`,
      round: `${r.spawnKills} / ${r.spawnDeaths}`,
    },
  ];
}

export function denseTable(r: Round): HTMLTableElement {
  const table = document.createElement("table");
  table.className = "dense";
  const head = table.createTHead().insertRow();
  for (const text of [
    "",
    ...r.trips.map((_, i) => `Отряд ${i + 1}`),
    "Раунд",
  ]) {
    const th = document.createElement("th");
    th.scope = "col";
    th.textContent = text;
    head.append(th);
  }
  const body = table.createTBody();
  for (const row of rows(r)) {
    const tr = body.insertRow();
    const th = document.createElement("th");
    th.scope = "row";
    th.textContent = row.label;
    if (row.title) th.title = row.title;
    tr.append(th);
    for (const t of r.trips) {
      const v = row.trip(t);
      const td = tr.insertCell();
      if (Array.isArray(v)) {
        td.textContent = dash(v[0]);
        if (v[1]) td.title = v[1];
      } else td.textContent = dash(v);
    }
    tr.insertCell().textContent = dash(row.round);
  }
  return table;
}

export function denseSummary(r: Round): string {
  return (
    (r.score === undefined
      ? "Журнала команды нет, очков не знаем"
      : `Очки по журналу: ${r.score}`) + ` · ходов в записи: ${r.turns}`
  );
}
