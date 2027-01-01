// The README's clips, filmed by capture.ts.

export type Layer = "belief" | "lanes" | "safe" | "routes" | "goals" | "exit";

export interface Clip {
  // Also the file's name, without its extension.
  name: string;
  // The recording: <server>-<round id>, as its file names end.
  round: string;
  // The first and the last turn played, by the readout's numbers.
  turns: [number, number];
  // The cell at the centre.
  center: [number, number];
  // As the viewer's readout shows it: 1 is 8 pixels a cell.
  zoom: number;
  // What is drawn besides the map, the items and the mice: the viewer's
  // `layers` address parameter (src/main.ts) says what each one is.
  layers: Layer[];
  // In pixels, both even.
  size: [number, number];
  // Times real time.
  pace: number;
  caption: string;
}

export const clips: Clip[] = [
  {
    name: "ball-step-aside",
    round: "test-18986-53e0f8",
    turns: [286, 291],
    center: [579.5, 666],
    zoom: 4.2,
    layers: ["lanes"],
    size: [1012, 640],
    pace: 1.5,
    caption:
      "The ball comes back on schedule; seven mice step one cell aside and let it pass.",
  },
  {
    name: "fall-eat-walk-on",
    round: "test-19007-e4e7ba",
    turns: [765, 772],
    center: [392.5, 407],
    zoom: 4.2,
    layers: [],
    size: [1012, 360],
    pace: 1.5,
    caption:
      "A hatch takes half the health. The mouse eats at once, because the next one would kill it.",
  },
  {
    name: "leader-finds-hatch",
    round: "test-18956-e8c839",
    turns: [113, 118],
    center: [388.5, 105.5],
    zoom: 4.2,
    layers: [],
    size: [1012, 440],
    pace: 1.5,
    caption: "The leader finds the hatch; the others cross while it rests.",
  },
  {
    name: "forecast-open-passage",
    round: "test-18957-b969d5",
    turns: [444, 448],
    center: [245, 588.5],
    zoom: 3,
    layers: ["belief", "routes"],
    size: [1012, 560],
    pace: 1.5,
    caption:
      "Violet is a guess. The leader takes the gap the forecast calls open, and it is.",
  },
  {
    name: "teleport-follow",
    round: "test-19043-c562d4",
    turns: [203, 226],
    center: [587, 253],
    zoom: 2.8,
    layers: [],
    size: [1012, 400],
    pace: 4,
    caption:
      "Four mice take the same teleport, one after another. Each lands on a different cell, beyond the wall.",
  },
  {
    name: "first-squad-searches",
    round: "test-18986-53e0f8",
    turns: [1, 187],
    center: [535, 670],
    zoom: 0.4,
    layers: ["routes"],
    size: [800, 720],
    pace: 30,
    caption: "The first squad searches for 186 turns.",
  },
  {
    name: "second-squad-walks",
    round: "test-18986-53e0f8",
    turns: [261, 342],
    center: [535, 670],
    zoom: 0.4,
    layers: ["routes"],
    size: [800, 720],
    pace: 30,
    caption: "The second squad walks the known way in 81 turns.",
  },
  {
    name: "ball-wait-corridor",
    round: "test-18981-0c7c41",
    turns: [317, 322],
    center: [591.5, 533],
    zoom: 4,
    layers: ["lanes"],
    size: [1012, 440],
    pace: 1.5,
    caption:
      "The ball's timetable is known: the mice stop beside its lane, let it roll past and cross behind it.",
  },
  {
    name: "hatch-file-corner",
    round: "test-19014-05a0f2",
    turns: [148, 151],
    center: [388, 707],
    zoom: 4.2,
    layers: [],
    size: [1012, 560],
    pace: 1.5,
    caption:
      "The hatch has fired once. The bot remembers it, and the file steps round it.",
  },
  {
    name: "seven-walk-out",
    round: "test-18967-df5729",
    turns: [420, 427],
    center: [412, 402.5],
    zoom: 3.6,
    layers: ["exit"],
    size: [1012, 640],
    pace: 1.5,
    caption:
      "As soon as the way to the exit is known, every mouse stops following and walks out.",
  },
];
