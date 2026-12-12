// cd: hurt cheese-less mice walking to cheese; deaths on the way; safe (walked) routes.
// go run . <recordings> <outdir>
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"ph/seg"
	"ra/rec"
)

type C = rec.Cell

var noteRe = regexp.MustCompile(`^([0-9a-f-]{36}): (\S+) \[(\d+),(\d+)\]`)

// notes[round][turn][mouse] = verb, cell
type tgt struct {
	verb string
	c    C
}

func loadNotes(dir string) map[string]map[int]map[string]tgt {
	out := map[string]map[int]map[string]tgt{}
	files, _ := filepath.Glob(filepath.Join(dir, "*.jsonl"))
	sort.Strings(files)
	rr := regexp.MustCompile(`(\d{5}-[0-9a-f]{6})\.jsonl$`)
	for _, f := range files {
		if strings.HasSuffix(f, ".logs.jsonl") {
			continue
		}
		m := rr.FindStringSubmatch(f)
		if m == nil {
			continue
		}
		rid := m[1]
		if out[rid] == nil {
			out[rid] = map[int]map[string]tgt{}
		}
		fh, _ := os.Open(f)
		sc := bufio.NewScanner(fh)
		sc.Buffer(make([]byte, 1<<20), 64<<20)
		for sc.Scan() {
			var l struct {
				Turn *struct {
					State struct {
						TurnNo int `json:"turnNo"`
					} `json:"state"`
					Debug struct {
						Note string `json:"note"`
					} `json:"debug"`
				} `json:"turn"`
			}
			if json.Unmarshal(sc.Bytes(), &l) != nil || l.Turn == nil {
				continue
			}
			t := l.Turn.State.TurnNo
			if _, ok := out[rid][t]; ok {
				continue
			}
			mm := map[string]tgt{}
			for _, ln := range strings.Split(l.Turn.Debug.Note, "\n") {
				if s := noteRe.FindStringSubmatch(ln); s != nil {
					x, _ := strconv.Atoi(s[3])
					y, _ := strconv.Atoi(s[4])
					mm[s[1]] = tgt{s[2], C{x, y}}
				}
			}
			if l.Turn.Debug.Note != "" {
				out[rid][t] = mm
			} else {
				out[rid][t] = nil // frame without note
			}
		}
		fh.Close()
	}
	return out
}

type grid struct {
	n     int
	floor []int32 // first turn seen as floor (0 never)
	walk  []int32 // first turn walked by our mice (0 never)
	stamp []int32
	dist  []int32
	cur   int32
}

func (g *grid) idx(c C) int {
	if c[0] < 0 || c[1] < 0 || c[0] >= g.n || c[1] >= g.n {
		return -1
	}
	return c[1]*g.n + c[0]
}

// bfs from src over cells where ok(i); returns dist lookup valid until next bfs.
func (g *grid) bfs(src C, maxd int32, ok func(i int) bool) {
	g.cur++
	s := g.idx(src)
	if s < 0 {
		return
	}
	q := []int{s}
	g.stamp[s] = g.cur
	g.dist[s] = 0
	for len(q) > 0 {
		v := q[0]
		q = q[1:]
		d := g.dist[v]
		if d >= maxd {
			continue
		}
		x, y := v%g.n, v/g.n
		for _, nb := range [4][2]int{{x + 1, y}, {x - 1, y}, {x, y + 1}, {x, y - 1}} {
			if nb[0] < 0 || nb[1] < 0 || nb[0] >= g.n || nb[1] >= g.n {
				continue
			}
			w := nb[1]*g.n + nb[0]
			if g.stamp[w] == g.cur || !ok(w) {
				continue
			}
			g.stamp[w] = g.cur
			g.dist[w] = d + 1
			q = append(q, w)
		}
	}
}

func (g *grid) d(c C) int {
	i := g.idx(c)
	if i < 0 || g.stamp[i] != g.cur {
		return -1
	}
	return int(g.dist[i])
}

type trans struct {
	turn     int // pre frame turn
	hp, chz  int
	pos, nxt C
	outcome  string // alive picked dead:<cause> gone
	planner  bool   // note target cheese at pre frame
	ptgt     C
	streak   int // max consecutive toward-moves to one cheese (incl this move), cheese within 20 at each pre
	bestC    C
	dPre     int
	dNext    int
	allWalk  bool // all cells traversed in this move were walked before
	nTrav    int
	manhStk  int // same with Manhattan distance
}

type mstate struct {
	streak  map[C]int
	mstreak map[C]int
}

func cheb(a, b C) int {
	dx, dy := a[0]-b[0], a[1]-b[1]
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	if dx > dy {
		return dx
	}
	return dy
}
func manh(a, b C) int {
	dx, dy := a[0]-b[0], a[1]-b[1]
	if dx < 0 {
		dx = -dx
	}
	if dy < 0 {
		dy = -dy
	}
	return dx + dy
}

func main() {
	notes := loadNotes(os.Args[1])
	rounds, err := rec.LoadAll(os.Args[1], nil)
	if err != nil {
		panic(err)
	}
	out := os.Args[2]
	tw := mk(filepath.Join(out, "trans.tsv"))
	dw := mk(filepath.Join(out, "deaths.tsv"))
	defer tw.Flush()
	defer dw.Flush()
	fmt.Fprintln(tw, "round\ttrip\tmouse\tlife\tturn\thp\tcheese\tx\ty\tnx\tny\toutcome\tplanner\tstreak\tmstreak\tbestX\tbestY\tdPre\tdNext\tallWalk\tnTrav\tband\thasNote")
	fmt.Fprintln(dw, "round\ttrip\tmouse\tturn\tcause\thp\tcheese\tx\ty\tkx\tky\tband\tplanner\tplannerPrev\tstreak\tmstreak\tcx\tcy\tcheeseSrc\tdPre\tremain\tsafeLen\tsafeExtra\tkillCell\tkillSeenAge\tpathCellsUnwalked\tmateFull10\tmateFullDist\tmateHP100_10\thasNote\trecFile")
	for _, r := range rec.Sorted(rounds) {
		if len(r.Logs) == 0 {
			continue
		}
		nt := notes[r.ID]
		trips := seg.Trips(r)
		n := r.Size + 2
		g := &grid{n: n, floor: make([]int32, n*n), walk: make([]int32, n*n), stamp: make([]int32, n*n), dist: make([]int32, n*n)}
		cheese := map[C]bool{}
		ms := map[string]*mstate{}
		lifeNo := map[string]int{}
		cx, cy := float64(r.Centre()[0]), float64(r.Centre()[1])
		band := func(c C) string {
			dx, dy := float64(c[0])-cx, float64(c[1])-cy
			d := dx*dx + dy*dy
			switch {
			case d > 300*300:
				return ">300"
			case d > 205*205:
				return "205-300"
			case d > 100*100:
				return "100-205"
			}
			return "<100"
		}
		markFloor := func(c C, t int) {
			if i := g.idx(c); i >= 0 && g.floor[i] == 0 {
				g.floor[i] = int32(t)
			}
		}
		markWalk := func(c C, t int) {
			markFloor(c, t)
			if i := g.idx(c); i >= 0 && g.walk[i] == 0 {
				g.walk[i] = int32(t)
			}
		}
		for i, fr := range r.Frames {
			T := fr.TurnNo
			var pf *rec.Frame
			if i > 0 && r.Frames[i-1].TurnNo == T-1 && trips[i-1] != 0 && trips[i-1] == trips[i] {
				pf = r.Frames[i-1]
			}
			// deaths in this frame's logs (processing of turn T-1)
			type dth struct {
				cause string
				c     C
				has   bool
			}
			deaths := map[string]dth{}
			for _, l := range fr.Logs {
				id := l.MouseID()
				if id == "" {
					continue
				}
				switch {
				case l.Has("fell into a hatch") && l.Has("died"):
					deaths[id] = dth{"hatch", l.Cells()[0], true}
				case l.Has("crushed by a rolling ball"):
					cs := l.Cells()
					d := dth{"ball", C{}, false}
					if len(cs) > 0 {
						d.c, d.has = cs[0], true
					}
					deaths[id] = d
				case l.Has("was killed by a hit"):
					deaths[id] = dth{"hit", C{}, false}
				case l.Has("died from overstaying"):
					deaths[id] = dth{"stay", C{}, false}
				}
			}
			if pf != nil {
				now := map[string]rec.Mouse{}
				for _, m := range fr.State.Mice {
					now[m.ID] = m
				}
				res := map[string]rec.MoveResult{}
				for _, mv := range fr.State.Moves {
					res[mv.MouseID] = mv
				}
				cmd := map[string][]C{}
				for _, cm := range pf.Command.Mice {
					cmd[cm.ID] = cm.Path
				}
				var pnote map[string]tgt
				hasNote := false
				if nt != nil {
					pnote = nt[pf.TurnNo]
					hasNote = pnote != nil
				}
				for _, m := range pf.State.Mice {
					s := ms[m.ID]
					if s == nil {
						s = &mstate{map[C]int{}, map[C]int{}}
						ms[m.ID] = s
					}
					hurt := m.HP <= 75 && m.Pocket.Cheese == 0
					nm, alive := now[m.ID]
					d, died := deaths[m.ID]
					var nxt C
					outcome := ""
					switch {
					case alive:
						nxt = nm.Position
						outcome = "alive"
						if nm.Pocket.Cheese > m.Pocket.Cheese || nm.HP > m.HP {
							outcome = "picked"
						}
					case died:
						outcome = "dead:" + d.cause
						if d.has {
							nxt = d.c
						} else if mv, ok := res[m.ID]; ok {
							nxt = mv.Position
						} else {
							nxt = m.Position
						}
					default:
						outcome = "gone"
					}
					if !hurt || outcome == "gone" {
						s.streak = map[C]int{}
						s.mstreak = map[C]int{}
						continue
					}
					// traversed cells of this move
					var trav []C
					if p, ok := cmd[m.ID]; ok {
						st := len(p)
						if mv, ok := res[m.ID]; ok && mv.Steps < st {
							st = mv.Steps
						}
						for j := 0; j < st && j < len(p); j++ {
							trav = append(trav, p[j])
							if died && d.has && p[j] == d.c {
								break
							}
						}
					}
					if died && d.has && (len(trav) == 0 || trav[len(trav)-1] != d.c) {
						trav = append(trav, d.c)
					}
					allWalk := true
					unwalked := 0
					for _, c := range trav {
						if ii := g.idx(c); ii < 0 || g.walk[ii] <= 0 {
							allWalk = false
							unwalked++
						}
					}
					// BFS over known floor (+ nxt) from pre position and from nxt
					ni := g.idx(nxt)
					okFloor := func(ii int) bool { return g.floor[ii] != 0 || ii == ni }
					g.bfs(m.Position, 40, okFloor)
					dpre := map[C]int{}
					for c := range cheese {
						if cheb(c, m.Position) <= 40 {
							if dd := g.d(c); dd >= 0 && dd <= 20 {
								dpre[c] = dd
							}
						}
					}
					g.bfs(nxt, 45, okFloor)
					ns, nms := map[C]int{}, map[C]int{}
					best, bestC, bestD, bestDN := 0, C{}, 999, -1
					mbest := 0
					for c, dp := range dpre {
						dn := g.d(c)
						if dn >= 0 && dn < dp {
							ns[c] = s.streak[c] + 1
							if ns[c] > best || ns[c] == best && dp < bestD {
								best, bestC, bestD, bestDN = ns[c], c, dp, dn
							}
						}
						if manh(c, nxt) < manh(c, m.Position) {
							nms[c] = s.mstreak[c] + 1
							if nms[c] > mbest {
								mbest = nms[c]
							}
						}
					}
					s.streak, s.mstreak = ns, nms
					planner := false
					var ptgt C
					if t, ok := pnote[m.ID]; ok && t.verb == "cheese" {
						planner, ptgt = true, t.c
					}
					life := lifeNo[strconv.Itoa(trips[i])+m.ID]
					fmt.Fprintf(tw, "%s\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t%v\t%d\t%d\t%d\t%d\t%d\t%d\t%v\t%d\t%s\t%v\n",
						r.ID, trips[i], m.ID, life, pf.TurnNo, m.HP, m.Pocket.Cheese, m.Position[0], m.Position[1], nxt[0], nxt[1], outcome, planner, best, mbest, bestC[0], bestC[1], bestD, bestDN, allWalk, len(trav), band(m.Position), hasNote)
					if !died {
						continue
					}
					// death detail
					plPrev := 0
					for k := 1; k <= 3; k++ {
						if nn := nt[pf.TurnNo-k]; nn != nil {
							if t, ok := nn[m.ID]; ok && t.verb == "cheese" {
								plPrev++
							}
						}
					}
					tc, src := bestC, "streak"
					if planner {
						tc, src = ptgt, "planner"
					} else if best == 0 {
						// nearest remembered cheese within 20
						bd := 999
						for c, dp := range dpre {
							if dp < bd {
								bd, tc = dp, c
							}
						}
						src = "nearest"
						if bd == 999 {
							src = "none"
						}
					}
					dPreC, remain, safeLen := -1, -1, -1
					if src != "none" {
						g.bfs(tc, 400, okFloor)
						dPreC, remain = g.d(m.Position), g.d(nxt)
						pi, ti := g.idx(m.Position), g.idx(tc)
						g.bfs(tc, 400, func(ii int) bool { return g.walk[ii] > 0 || ii == pi || ii == ti })
						safeLen = g.d(m.Position)
					}
					extra := -1
					if safeLen >= 0 && dPreC >= 0 {
						extra = safeLen - dPreC
					}
					kc, age := "noCell", -1
					if d.has {
						ki := g.idx(d.c)
						switch {
						case ki >= 0 && g.walk[ki] < 0:
							kc = "knownHatch"
						case ki >= 0 && g.walk[ki] > 0:
							kc = "walked"
						case ki >= 0 && g.floor[ki] != 0:
							kc = "seen"
							age = pf.TurnNo - int(g.floor[ki])
						default:
							kc = "unseen"
						}
					}
					mf, mfd, mh := 0, 999, 0
					for _, o := range pf.State.Mice {
						if o.ID == m.ID {
							continue
						}
						cd := cheb(o.Position, m.Position)
						if cd <= 10 && o.Pocket.Cheese >= 2+2*o.Equipment.Belt {
							mf++
							if cd < mfd {
								mfd = cd
							}
						}
						if cd <= 10 && o.HP == 100 {
							mh++
						}
					}
					fmt.Fprintf(dw, "%s\t%d\t%s\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%d\t%s\t%v\t%d\t%d\t%d\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%s\t%d\t%d\t%d\t%d\t%d\t%v\t%s\n",
						r.ID, trips[i], m.ID, pf.TurnNo, d.cause, m.HP, m.Pocket.Cheese, m.Position[0], m.Position[1], nxt[0], nxt[1], band(m.Position), planner, plPrev, best, mbest, tc[0], tc[1], src, dPreC, remain, safeLen, extra, kc, age, unwalked, mf, mfd, mh, hasNote, pf.File)
				}
			}
			// new lives
			if trips[i] != 0 && (i == 0 || trips[i-1] != trips[i]) {
				ms = map[string]*mstate{}
			}
			for _, m := range fr.State.Mice {
				if pf == nil || !containsMouse(pf, m.ID) {
					lifeNo[strconv.Itoa(trips[i])+m.ID]++
					ms[m.ID] = nil
				}
			}
			// update terrain memory with this frame
			for _, l := range fr.Logs {
				if l.Has("hatch") {
					for _, c := range l.Cells() {
						if ii := g.idx(c); ii >= 0 {
							g.walk[ii] = -1
						}
					}
				}
			}
			vis := map[C]bool{}
			for _, c := range fr.State.Cells {
				markFloor(c, T)
				vis[c] = true
			}
			chNow := map[C]bool{}
			for _, c := range fr.State.Cheese {
				chNow[c] = true
				markFloor(c, T)
			}
			for c := range cheese {
				if vis[c] && !chNow[c] {
					delete(cheese, c)
				}
			}
			for c := range chNow {
				cheese[c] = true
			}
			for _, m := range fr.State.Mice {
				markWalk(m.Position, T)
			}
			if pf != nil {
				res := map[string]rec.MoveResult{}
				for _, mv := range fr.State.Moves {
					res[mv.MouseID] = mv
				}
				for _, cm := range pf.Command.Mice {
					mv, ok := res[cm.ID]
					if !ok {
						continue
					}
					for j := 0; j < mv.Steps && j < len(cm.Path); j++ {
						markWalk(cm.Path[j], T)
					}
				}
			}
		}
	}
}

func containsMouse(f *rec.Frame, id string) bool {
	for _, m := range f.State.Mice {
		if m.ID == id {
			return true
		}
	}
	return false
}

func mk(p string) *bufio.Writer {
	f, err := os.Create(p)
	if err != nil {
		panic(err)
	}
	return bufio.NewWriterSize(f, 1<<20)
}
