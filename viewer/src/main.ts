import type { Header, Line, Turn, Control } from "./contracts.gen";
import { draw, score } from "./draw";
import { lines as sampleLines } from "./sample";

// Live bots run on the bot machine: test bot on 8081, final bot on 8082.
const host = import.meta.env.VITE_BOT_HOST || location.hostname;
const ports: Record<string, number> = { test: 8081, final: 8082 };
const me =
  localStorage.getItem("name") ||
  (prompt("Your name, shown when you switch presets") ?? "someone");
localStorage.setItem("name", me);

const $ = <T extends HTMLElement>(id: string) =>
  document.getElementById(id) as T;
const botSel = $<HTMLSelectElement>("bot");
const roundSel = $<HTMLSelectElement>("rounds");
const slider = $<HTMLInputElement>("slider");
const canvas = $<HTMLCanvasElement>("map");

let header: Header | undefined;
let turns: Turn[] = [];
let following = true;
let ws: WebSocket | undefined;

const base = () => `http://${host}:${ports[botSel.value]}`;

function show(): void {
  slider.max = String(Math.max(turns.length - 1, 0));
  if (following) slider.value = slider.max;
  const t = turns[Number(slider.value)];
  $("turn").textContent = `${slider.value} / ${turns.length}`;
  if (!t) return;
  draw(canvas, t.state);
  $("info").textContent = [
    `server ${header?.server}  round ${header?.round}`,
    `revision ${header?.revision}`,
    `score ${score(t.state)}`,
    `preset ${t.preset} (set by ${t.presetBy})`,
    `fetch ${t.fetchMs} ms  plan ${t.planMs} ms  send ${t.sendMs} ms`,
    `reply ${JSON.stringify(t.reply)}`,
  ].join("\n");
  const d = t.debug as { note?: string } | null;
  $("debug").textContent = d?.note ?? "";
  for (const b of document.querySelectorAll<HTMLButtonElement>(
    "#presets button",
  )) {
    b.classList.toggle("active", b.textContent === t.preset);
  }
}

function take(line: Line): void {
  if (line.header) {
    header = line.header;
    turns = [];
  }
  if (line.turn) turns.push(line.turn);
}

function connect(): void {
  ws?.close();
  const sock = new WebSocket(`ws://${host}:${ports[botSel.value]}/ws`);
  ws = sock;
  sock.onopen = () => ($("status").textContent = "connected");
  sock.onclose = () => {
    if (ws !== sock) return;
    $("status").textContent = "disconnected, retrying";
    setTimeout(connect, 2000);
  };
  sock.onmessage = (e) => {
    if (roundSel.value) return;
    take(JSON.parse(e.data));
    show();
  };
}

function setPreset(name: string): void {
  if (
    botSel.value === "final" &&
    !confirm(`Switch the FINAL bot to "${name}"?`)
  ) {
    return;
  }
  const msg: Control = { setPreset: { name, by: me } };
  ws?.send(JSON.stringify(msg));
}

async function loadBot(): Promise<void> {
  document.body.classList.toggle("final", botSel.value === "final");
  following = true;
  roundSel.length = 1;
  roundSel.add(new Option("sample (offline)", "sample"));
  // Clearing belongs to the mode switch, not to connect(): the socket's
  // retry loop calls connect() every two seconds and must keep whatever
  // the user is watching, offline frames included.
  header = undefined;
  turns = [];
  connect();
  const names: string[] = await (await fetch(`${base()}/presets`)).json();
  $("presets").replaceChildren(
    ...names.map((n) => {
      const b = document.createElement("button");
      b.textContent = n;
      b.onclick = () => setPreset(n);
      return b;
    }),
  );
  const files: string[] = await (await fetch(`${base()}/recordings`)).json();
  for (const f of files.reverse()) roundSel.add(new Option(f, f));
}

roundSel.onchange = async () => {
  header = undefined;
  turns = [];
  if (roundSel.value === "sample") {
    for (const l of sampleLines) take(l);
    following = false;
    slider.value = "0";
  } else if (roundSel.value) {
    const text = await (
      await fetch(`${base()}/recordings/${roundSel.value}`)
    ).text();
    for (const l of text.split("\n")) if (l) take(JSON.parse(l));
    following = false;
    slider.value = "0";
  } else {
    following = true;
    connect();
  }
  show();
};
slider.oninput = () => {
  following = false;
  show();
};
$("live").onclick = () => {
  following = true;
  show();
};
botSel.onchange = () => void loadBot();
void loadBot();
