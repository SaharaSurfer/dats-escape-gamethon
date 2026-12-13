// Run from the repository root with the host's NVIDIA toolkit installed.
// bun model/mazegen/cuda/build.mjs /tmp/maze-gpu
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { execFileSync } from "node:child_process";

const root = process.cwd();
const src = import.meta.dir;
const output = process.argv[2];
if (!output) throw new Error("expected output executable path");
const out = path.resolve(output);
const tmp = fs.mkdtempSync(path.join(os.tmpdir(), "maze-overlay-"));
const planner = path.join(root, "bot/planner/planner.go");
try {
  const signature = "func newField(g grid, goal cell, reach int) field {";
  const code = fs.readFileSync(planner, "utf8");
  if (code.split(signature).length !== 2)
    throw new Error("GPU overlay needs the current newField signature");
  const mod = path.join(tmp, "planner.go");
  fs.writeFileSync(
    mod,
    code.replace(signature, signature.replace("newField", "cpuField")),
  );
  const overlay = path.join(tmp, "overlay.json");
  fs.writeFileSync(
    overlay,
    JSON.stringify({
      Replace: {
        [planner]: mod,
        [path.join(root, "bot/planner/maze_gpu_overlay.go")]: path.join(
          src,
          "field.go.in",
        ),
      },
    }),
  );
  // Keep the host compiler and linker from the same toolkit environment.
  const nvcc = process.env.NVCC || "/usr/bin/nvcc";
  const host = process.env.CUDAHOSTCXX || "/usr/bin/g++-12";
  for (const [source, suffix, optimization] of [
    ["field.cu", ".field", "-O3"],
    ["../native/round.cu", ".arena", "-O2"],
  ]) {
    execFileSync(
      nvcc,
      [
        "-ccbin",
        host,
        optimization,
        "-std=c++17",
        "-gencode",
        "arch=compute_80,code=compute_80",
        path.join(src, source),
        "-o",
        out + suffix,
      ],
      {
        stdio: "inherit",
        env: {
          ...process.env,
          PATH: path.dirname(host) + ":/usr/bin:/bin:" + process.env.PATH,
        },
      },
    );
  }
  if (process.argv.includes("--verify")) {
    execFileSync(
      "go",
      [
        "test",
        "-count=1",
        "-overlay",
        overlay,
        "./bot/planner",
        "./model/mazegen",
      ],
      {
        stdio: "inherit",
        env: {
          ...process.env,
          MAZE_GPU_VERIFY: "1",
          MAZE_VERIFY_ARENA: out + ".arena",
          MAZE_GPU_FIELD: out + ".field",
        },
      },
    );
  }
  execFileSync(
    "go",
    ["build", "-overlay", overlay, "-o", out, "./model/mazegen"],
    { stdio: "inherit" },
  );
} finally {
  fs.rmSync(tmp, { recursive: true, force: true });
}
