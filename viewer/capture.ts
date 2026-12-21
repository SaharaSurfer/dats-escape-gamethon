// Films the README's clips (clips.ts) as animated WebP: the map canvas
// alone, without the page's controls.
//
//   bun capture.ts <out-folder> [clip name...]      all clips without a name
//
// Needs go, chromium and ffmpeg on PATH, and the rounds' files in
// ../recordings. On NixOS, from the repository's root:
//
//   nix shell nixpkgs#chromium nixpkgs#ffmpeg -c devenv shell -- \
//     bun viewer/capture.ts <out-folder>
//
// It starts its own recordings server and viewer, and stops them at the end.
// Env: BOT_PORT (8090) and VIEWER_PORT (5190), their ports; two runs at once
// need different ones. FRAMES=<folder> keeps every frame as a PNG there.
//
// The page runs on a clock that this script moves one frame at a time, so
// frames are evenly spaced however long each takes to draw, and a second
// run gives the same frames.
import {
  existsSync,
  mkdirSync,
  mkdtempSync,
  readdirSync,
  readFileSync,
  rmSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createServer } from "vite";
import { clips, type Clip } from "./clips";
import type { Turn } from "./src/contracts.gen";
import { groupRounds } from "./src/rounds";
import { medianGap } from "./src/timing";

const FPS = 25;
const QUALITY = 60;
// The repository takes no larger file.
const MAX_BYTES = 500_000;
// How long a clip rests on its first and its last turn.
const HOLD_MS = 400;

const root = join(import.meta.dir, "..");
const recordings = join(root, "recordings");
const botPort = Number(process.env.BOT_PORT ?? 8090);
const viewerPort = Number(process.env.VIEWER_PORT ?? 5190);

function fail(why: string): never {
  console.error(`capture: ${why}`);
  process.exit(1);
}

const [out, ...names] = process.argv.slice(2);
if (!out) fail("usage: bun capture.ts <out-folder> [clip name...]");
for (const n of names)
  if (!clips.some((c) => c.name === n))
    fail(
      `no clip "${n}" in clips.ts; it has ${clips.map((c) => c.name).join(", ")}`,
    );
const wanted = clips.filter((c) => !names.length || names.includes(c.name));

for (const program of ["go", "chromium", "ffmpeg"])
  if (!Bun.which(program)) fail(`${program} is not on PATH`);

// The length of a round's turn in ms, as the viewer's playback takes it.
async function turnMs(clip: Clip): Promise<number> {
  const files = rounds.find((r) => r.key === clip.round)?.files;
  if (!files)
    fail(`${clip.name}: no recording of ${clip.round} in ${recordings}`);
  const turns: Turn[] = [];
  for (const f of files)
    for (const line of (await Bun.file(join(recordings, f)).text()).split("\n"))
      if (line.startsWith('{"turn"')) turns.push(JSON.parse(line).turn);
  const ms = medianGap(turns);
  if (!ms) fail(`${clip.name}: ${clip.round} does not tell its turn length`);
  return ms;
}

const rounds = groupRounds(
  readdirSync(recordings)
    .filter((f) => f.endsWith(".jsonl") && !f.endsWith(".logs.jsonl"))
    .sort(),
);
const lengths = new Map<Clip, number>();
for (const c of wanted) lengths.set(c, await turnMs(c));

// Runs in the page before its own scripts. The clock is the real one until
// freeze(), so the page loads as usual; from then on time passes only in
// advance(), which runs the timers and the animation frame that fall due.
function installClock() {
  const real = {
    now: performance.now.bind(performance),
    date: Date.now,
    frame: window.requestAnimationFrame.bind(window),
    cancel: window.cancelAnimationFrame.bind(window),
    every: window.setInterval.bind(window),
    clear: window.clearInterval.bind(window),
  };
  let frozen = false;
  let t = 0;
  let ids = 1e9;
  let frames = new Map<number, FrameRequestCallback>();
  const timers = new Map<
    number,
    { due: number; ms: number; run: () => void }
  >();
  // Both start later than any real time the page has seen.
  performance.now = () => (frozen ? 1e8 + t : real.now());
  Date.now = () => (frozen ? 2e12 + t : real.date());
  window.requestAnimationFrame = (run) => {
    if (!frozen) return real.frame(run);
    frames.set(++ids, run);
    return ids;
  };
  window.cancelAnimationFrame = (id) => {
    if (!frames.delete(id)) real.cancel(id);
  };
  window.setInterval = ((run: () => void, ms: number) => {
    if (!frozen) return real.every(run, ms);
    timers.set(++ids, { due: t + ms, ms, run });
    return ids;
  }) as typeof window.setInterval;
  window.clearInterval = (id) => {
    if (!timers.delete(Number(id))) real.clear(Number(id));
  };
  Object.assign(window, {
    freeze: () => (frozen = true),
    advance: (ms: number) => {
      const end = t + ms;
      for (;;) {
        const next = [...timers.values()].sort((a, b) => a.due - b.due)[0];
        if (!next || next.due > end) break;
        t = next.due;
        next.due += next.ms;
        next.run();
      }
      t = end;
      const due = frames;
      frames = new Map();
      for (const run of due.values()) run(performance.now());
    },
  });
}

async function answers(url: string): Promise<boolean> {
  return fetch(url).then(
    () => true,
    () => false,
  );
}

// Opens a headless Chromium and returns how to send it a command.
async function openBrowser(profile: string) {
  // It picks a free port and writes it into its profile.
  const portFile = join(profile, "DevToolsActivePort");
  let port = "";
  for (let i = 0; !port; i++) {
    if (i === 100) throw new Error("chromium did not start");
    await Bun.sleep(100);
    if (existsSync(portFile))
      port = readFileSync(portFile, "utf8").split("\n")[0];
  }
  const targets: { type: string; webSocketDebuggerUrl: string }[] = await (
    await fetch(`http://127.0.0.1:${port}/json`)
  ).json();
  const ws = new WebSocket(
    targets.find((t) => t.type === "page")!.webSocketDebuggerUrl,
  );
  await new Promise((r) => (ws.onopen = r));
  let id = 0;
  const waiting = new Map<number, (v: any) => void>();
  ws.onmessage = (m) => {
    const d = JSON.parse(String(m.data));
    waiting.get(d.id)?.(d.result);
    waiting.delete(d.id);
  };
  return (method: string, params: object = {}) =>
    new Promise<any>((res) => {
      waiting.set(++id, res);
      ws.send(JSON.stringify({ id, method, params }));
    });
}

// Plays a clip's turns and writes them as numbered PNG frames.
async function film(
  send: Awaited<ReturnType<typeof openBrowser>>,
  clip: Clip,
  frames: string,
): Promise<number> {
  const js = async (expression: string) => {
    const r = await send("Runtime.evaluate", {
      expression,
      returnByValue: true,
    });
    if (r.exceptionDetails)
      throw new Error(r.exceptionDetails.exception?.description);
    return r.result.value;
  };
  const resize = (w: number, h: number) =>
    send("Emulation.setDeviceMetricsOverride", {
      width: w,
      height: h,
      deviceScaleFactor: 1,
      mobile: false,
    });
  const size = () =>
    js(`(() => { const c = document.getElementById("map");
      return [c.width, c.height]; })()`);
  const turn = async () =>
    Number(
      /^turn (\d+)/.exec(
        await js(`document.getElementById("turn")?.textContent ?? ""`),
      )?.[1],
    );

  const [from, to] = clip.turns;
  const ms = lengths.get(clip)! / clip.pace;
  const page = [1400, 900];
  await resize(page[0], page[1]);
  const q = new URLSearchParams({
    server: `localhost:${botPort}`,
    round: clip.round,
    turn: String(from),
    zoom: String(clip.zoom),
    center: String(clip.center),
    layers: clip.layers.join(),
    speed: String(clip.pace),
  });
  await send("Page.navigate", { url: `http://localhost:${viewerPort}/?${q}` });
  for (let i = 0; (await turn()) !== from; i++) {
    if (i === 300) throw new Error(`turn ${from} did not load`);
    await Bun.sleep(200);
  }
  // The round's event log arrives after the recording.
  await Bun.sleep(1500);

  // The panels around the map take their share of the window, some of it
  // depending on the window's size: correct it until the map fits.
  for (let i = 0; String(await size()) !== String(clip.size); i++) {
    if (i === 20)
      throw new Error(`no window gives a ${clip.size.join("x")} map`);
    const [w, h] = await size();
    page[0] += clip.size[0] - w;
    page[1] += clip.size[1] - h;
    await resize(page[0], page[1]);
    await Bun.sleep(200);
  }

  let n = 0;
  const shoot = async (ms: number) => {
    for (const end = n + Math.round((ms * FPS) / 1000); n < end; n++) {
      const url: string = await js(
        `advance(${1000 / FPS}); document.getElementById("map").toDataURL()`,
      );
      await Bun.write(
        join(frames, `${String(n).padStart(4, "0")}.png`),
        Buffer.from(url.slice(url.indexOf(",") + 1), "base64"),
      );
    }
  };
  const play = () => js(`document.getElementById("play").click()`);
  await js(`freeze(); dispatchEvent(new Event("resize"))`);
  // The first step comes a turn after play: rest here, then play, or play
  // and skip what is left of a turn longer than the rest.
  await shoot(Math.max(0, HOLD_MS - ms));
  await play();
  await js(`advance(${Math.max(0, ms - HOLD_MS)})`);
  while ((await turn()) < to) await shoot(1000 / FPS);
  // The last turn is still under way when playback stops.
  await play();
  await shoot(ms * 1.15 + HOLD_MS);
  return n;
}

const temp = mkdtempSync(join(tmpdir(), "capture-"));
const stop: (() => unknown)[] = [];
try {
  for (const [port, name] of [
    [botPort, "BOT_PORT"],
    [viewerPort, "VIEWER_PORT"],
  ])
    if (await answers(`http://localhost:${port}/`))
      throw new Error(`port ${port} is taken; set ${name} to another`);

  const bin = join(temp, "bot");
  const build = Bun.spawnSync(["go", "build", "-o", bin, "./bot"], {
    cwd: root,
    stderr: "inherit",
  });
  if (!build.success) throw new Error("the recordings server did not build");
  const bot = Bun.spawn([bin, "-play=false", "-addr", `:${botPort}`], {
    cwd: root,
    stdout: "ignore",
    stderr: "ignore",
  });
  stop.push(() => bot.kill());
  while (!(await answers(`http://localhost:${botPort}/presets`))) {
    if (bot.exitCode !== null)
      throw new Error("the recordings server stopped at its start");
    await Bun.sleep(200);
  }

  // No reloads: an edit in src/ must not disturb a clip under way.
  const viewer = await createServer({
    root: import.meta.dir,
    logLevel: "error",
    server: { port: viewerPort, strictPort: true, hmr: false, watch: null },
  });
  stop.push(() => viewer.close());
  await viewer.listen();

  const profile = join(temp, "profile");
  const chrome = Bun.spawn(
    [
      "chromium",
      "--headless=new",
      "--no-sandbox",
      "--disable-gpu",
      "--remote-debugging-port=0",
      `--user-data-dir=${profile}`,
      "about:blank",
    ],
    { stdout: "ignore", stderr: "ignore" },
  );
  stop.push(async () => {
    chrome.kill();
    await chrome.exited;
  });
  const send = await openBrowser(profile);
  await send("Page.enable");
  await send("Page.addScriptToEvaluateOnNewDocument", {
    source: `(${installClock})()`,
  });

  mkdirSync(out, { recursive: true });
  for (const clip of wanted) {
    const frames = join(process.env.FRAMES ?? temp, clip.name);
    rmSync(frames, { recursive: true, force: true });
    mkdirSync(frames, { recursive: true });
    const n = await film(send, clip, frames);
    const file = join(out, `${clip.name}.webp`);
    // prettier-ignore
    const encode = Bun.spawnSync([
      "ffmpeg", "-v", "error", "-y",
      "-framerate", String(FPS), "-i", join(frames, "%04d.png"),
      "-c:v", "libwebp_anim", "-quality", String(QUALITY),
      "-compression_level", "6", "-loop", "0", file,
    ], { stderr: "inherit" });
    if (!encode.success) throw new Error(`ffmpeg failed on ${clip.name}`);
    const bytes = Bun.file(file).size;
    console.log(`${file}  ${bytes} bytes  ${(n / FPS).toFixed(1)} s`);
    if (bytes >= MAX_BYTES) {
      console.error(`capture: ${clip.name} is over ${MAX_BYTES} bytes`);
      process.exitCode = 1;
    }
  }
} catch (e) {
  console.error(`capture: ${e instanceof Error ? e.message : e}`);
  process.exitCode = 1;
} finally {
  for (const s of stop.reverse()) await s();
  rmSync(temp, { recursive: true, force: true });
}
process.exit();
