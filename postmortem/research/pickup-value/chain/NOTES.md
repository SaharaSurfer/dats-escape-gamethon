# Value chain notes (main agent)

All numbers from the panel in ../out/ (built by ../panel/main.go over the 62 logged rounds; 189,925 mouse-turns, 1,438 mouse-lives, 951 deaths, 8,398 events).
Commands: `awk -f tables.awk` (outputs `<group>.tsv`), `awk -f cross.awk` (crossings.tsv, cross_agg.tsv), inline awk in the session log.

## Outcome at first ring crossing (life-weighted; crossings.tsv / cross_agg.tsv)

thr = first time dist <= thr. P(evac) = mouse eventually evacuates. P(reachNext) = reaches next band.

| crossing | n | P(evac) | E[coins deliv] | P(reach next) | P(dies) |
| d<=300 (mid) | 471 | 0.030 | 0.19 | 0.363 | 0.690 |
| d<=205 (ring 2) | 171 | 0.082 | 0.51 | 0.316 | 0.573 |
| d<=100 | 54 | 0.259 | 1.63 | 0.593 | 0.444 |
| d<=30 | 32 | 0.438 | 2.75 | — | 0.344 |

At ring 2 (thr205): hp100 15.9% (n 88), hp 51–99 0/13, hp<=50 0/70. cheese 0: 1/112; 1: 4/27; 2+: 9/32. squad 1–2: 0/26; 3–4: 10/80; 5–7: 4/65. turn <300: 9/64 (14%); 300–599: 3/51 (6%); 600+: 1/56 (2%).
At thr300: hp100 14/259 (5.4%), hp<100 0/212. cheese 0: 4/380 (1.1%), 1: 7/73 (9.6%), 2+: 3/18.

## Decay with turn (lambda)

P(evac) at fixed band for hp100 & cheese>=1 mouse-turns (session output "decay check"):

- 205–300: .240 (t<150), .201, .085, .092, .003 (t600+) -> half-life ~120 turns, lambda ~0.55%/turn
- 100–205: .285, .290, .195, .111 -> half-life ~300, lambda ~0.25%/turn
- 30–100: .497, .429, .275, .107 -> half-life ~200, lambda ~0.35%/turn
  Life-weighted: P(evac | first ring-2 crossing turn): 150–299 30% (n30), 300–449 11% (18), 450–599 9% (22), 600+ 2.6% (38) -> half-life ~130.
  Ring 2 -> exit took 91–601 turns, median ~290 (14 evacuees, crossings.tsv). d<=100 -> exit: 24–240, median ~110.
  Pooled lambda ~= 0.4%/turn (0.25–0.55). Confounded upward: slow mice are also worse mice. Hard cliff: no trip starting after 450 evacuated; no ring-2 crossing after turn 628 evacuated.

## Coins

- 727 ground-coin pickups + 988 coins from bags; 910 coins were in pockets at death. Coins recycle (988 recovered vs 910 lost).
- Evacuees' 60 logged coin pickups by band: >300: 17, 205–300: 17, 100–205: 16, <100: 9.
- 12 of 14 evacuees were at capacity at the exit (7 with belt, 5 without); 18569's two 4-coin evacuees left early with coins within 10 cells on 6 and 20 turns.
- Of the 10 evacuees who were full inside ring 2, each spent 5–33 turns with pocket full and an unclaimed coin within 10 cells -> coins inside ring 2 were not the binding constraint; capacity was. Inside ring 2 overall, 1,423 of 11,928 full-pocket mouse-turns had a coin within 10 cells (12%).
- => An early coin mostly displaces a later one. P(displaced) for a mouse that evacuates: ~0.7–0.9 if picked up outside ring 2 (guess from the above); ~0 for coins 5–7 picked inside d<=200.
- P(evac | coin pickup): by band x turn in coin_pickups.tsv: e.g. 300–391 t<150: 14/183 (7.7%); 205–300 t<150: 9/67 (13%); 100–205 t150–449: 16/52 (31%); any band t>=450 outside ring 2: 0/104.
