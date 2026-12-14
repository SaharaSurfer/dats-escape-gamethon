// stall compares the prototype space-time planner with what the recorded
// leader did, at given turns of one recorded round.
//
//	stall -leaders why/18548.leader.tsv -turns 536,546 -H 10 files...
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
	"pf/planner"
	"pf/proto"
)

type cell = model.Cell

func main() {
	leadersF := flag.String("leaders", "", "leader tsv from cmd/why")
	turnsF := flag.String("turns", "", "comma list of turns, or every:N")
	H := flag.Int("H", 10, "horizon turns")
	flag.Parse()
	leader := map[int]string{}
	if f, err := os.Open(*leadersF); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			p := strings.Split(sc.Text(), "\t")
			t, _ := strconv.Atoi(p[1])
			if _, ok := leader[t]; !ok {
				leader[t] = p[2]
			}
		}
	}
	var turns []contracts.Turn
	for _, src := range flag.Args() {
		_, ts, err := contracts.ReadRecording(src)
		if err != nil {
			panic(err)
		}
		turns = append(turns, ts...)
	}
	// pass 1: positions, true sweeps, final terrain
	w := model.NewWorld()
	pos := map[int]map[string]cell{} // turn -> mouse prefix -> cell
	reason := map[int]map[string]string{}
	hp := map[int]map[string]int{}
	trueSweep := map[int]map[cell]bool{}
	for _, t := range turns {
		if err := w.UpdateRecorded(t); err != nil {
			panic(err)
		}
		n := w.State.TurnNo
		pos[n], hp[n] = map[string]cell{}, map[string]int{}
		reason[n-1] = map[string]string{}
		for _, m := range w.State.Moves {
			if m.Steps < m.Requested {
				reason[n-1][m.MouseId[:8]] = m.Reason
			}
		}
		for _, m := range w.State.Mice {
			pos[n][m.Id[:8]] = cell(m.Position)
			hp[n][m.Id[:8]] = m.Hp
		}
		ts := map[cell]bool{}
		for _, b := range w.State.Traps {
			if b.Type == "ball" {
				b.Active = true
				for _, c := range w.BallPath(b) {
					ts[c] = true
				}
			}
		}
		trueSweep[n] = ts
	}
	final := w.Terrain
	fsize := 823
	if len(w.State.Size) == 2 {
		fsize = w.State.Size[0]
	}
	fg := proto.NewGrid(fsize, final, planner.Shut(final), nil)
	ff := fg.Field(cell(game.MapCenter(w.State.Size)), game.ExitRadius)
	fat := func(c cell) int32 {
		i := fg.Idx(c)
		if i < 0 {
			return -1
		}
		return ff[i]
	}
	evalAt := map[int]bool{}
	every := 0
	if strings.HasPrefix(*turnsF, "every:") {
		every, _ = strconv.Atoi(strings.TrimPrefix(*turnsF, "every:"))
	} else {
		for _, s := range strings.Split(*turnsF, ",") {
			v, _ := strconv.Atoi(s)
			evalAt[v] = true
		}
	}
	// pass 2
	w = model.NewWorld()
	fmt.Println("turn\tleader\tf0\tprotoProg1\tprotoProg3\tprotoProg10\trecProg1\trecProg3\trecProg10\tprotoMove1\trecMove1\twallCutProto3\tballHitProto\tms\tprotoTrue1\trecTrue1\tprotoCut1\trecReason1\thitInfo\tunknownFinal1")
	for _, t := range turns {
		if err := w.UpdateRecorded(t); err != nil {
			panic(err)
		}
		n := w.State.TurnNo
		if !(evalAt[n] || every > 0 && n%every == 0) {
			continue
		}
		id := leader[n]
		var me game.DtoMouse
		for _, m := range w.State.Mice {
			if m.Id[:8] == id {
				me = m
			}
		}
		if me.Id == "" {
			continue
		}
		start := time.Now()
		size := 823
		if len(w.State.Size) == 2 {
			size = w.State.Size[0]
		}
		ex := cell(game.MapCenter(w.State.Size))
		shut := planner.Shut(w.Terrain)
		g := proto.NewGrid(size, w.Terrain, shut, planner.Standing(w))
		f := g.Field(ex, game.ExitRadius)
		sw := planner.BallFuture(w, *H)
		res := make([]map[cell]bool, *H)
		for k := range res {
			res[k] = map[cell]bool{}
			for _, e := range w.State.Enemy {
				if len(e.Position) == 2 {
					res[k][cell(e.Position)] = true
				}
			}
		}
		sp := me.Speed
		if sp == 0 {
			sp = 8
		}
		r := g.Plan(cell(me.Position), f, sp, *H, sw, res)
		ms := time.Since(start).Milliseconds()
		if os.Getenv("V") != "" {
			for j, p := range r.Turns {
				fmt.Fprintf(os.Stderr, "  t%d k%d %v sweep=%d\n", n, j, p, len(sw[min(j, len(sw)-1)]))
			}
		}
		at := func(c cell) int32 {
			i := g.Idx(c)
			if i < 0 {
				return -1
			}
			return f[i]
		}
		f0 := at(cell(me.Position))
		protoAt := func(k int) cell {
			c := cell(me.Position)
			for j := 0; j < k && j < len(r.Turns); j++ {
				if len(r.Turns[j]) > 0 {
					c = r.Turns[j][len(r.Turns[j])-1]
				}
			}
			return c
		}
		recAt := func(k int) (cell, bool) {
			c, ok := pos[n+k][id]
			return c, ok
		}
		prog := func(c cell) string {
			v := at(c)
			if v < 0 {
				return "NA"
			}
			return strconv.Itoa(int(f0 - v))
		}
		recProg := func(k int) string {
			c, ok := recAt(k)
			if !ok {
				return "gone"
			}
			return prog(c)
		}
		// wall cut within first 3 turns, against the final terrain
		cut := 0
		for j := 0; j < 3 && j < len(r.Turns); j++ {
			for _, c := range r.Turns[j] {
				if final[c] == model.Wall {
					cut++
					break
				}
			}
		}
		// ball hits against balls actually seen on those turns
		hits := 0
		c0 := cell(me.Position)
		for j := 0; j < len(r.Turns); j++ {
			ts := trueSweep[n+j]
			if len(r.Turns[j]) == 0 {
				if ts[c0] {
					hits++
				}
				continue
			}
			for _, c := range r.Turns[j] {
				if ts[c] {
					hits++
					break
				}
			}
			c0 = r.Turns[j][len(r.Turns[j])-1]
		}
		// turn 1 with the server cut simulated against the final terrain
		p1 := cell(me.Position)
		pcut := 0
		unk1 := 0
		if len(r.Turns) > 0 {
			for _, c := range r.Turns[0] {
				if final[c] == model.Wall {
					pcut = 1
					break
				}
				if final[c] == model.Unknown {
					unk1++
				}
				p1 = c
			}
		}
		true1 := func(c cell) string {
			a, b := fat(cell(me.Position)), fat(c)
			if a < 0 || b < 0 {
				return "NA"
			}
			return strconv.Itoa(int(a - b))
		}
		rc, rok := recAt(1)
		rt := "gone"
		if rok {
			rt = true1(rc)
		}
		hinfo := ""
		for j := 0; j < 2 && j < len(r.Turns); j++ {
			for _, c := range r.Turns[j] {
				if trueSweep[n+j][c] {
					hinfo += fmt.Sprintf("k%d%v;", j, c)
				}
			}
		}
		rr := reason[n][id]
		if rr == "" {
			rr = "-"
		}
		m1 := 0
		if len(r.Turns) > 0 {
			m1 = len(r.Turns[0])
		}
		rm := "NA"
		if c, ok := recAt(1); ok {
			d := c[0] - me.Position[0]
			if d < 0 {
				d = -d
			}
			e := c[1] - me.Position[1]
			if e < 0 {
				e = -e
			}
			rm = strconv.Itoa(d + e)
		}
		fmt.Printf("%d\t%s\t%d\t%s\t%s\t%s\t%s\t%s\t%s\t%d\t%s\t%d\t%d\t%d\t%s\t%s\t%d\t%s\t%s\t%d\n", n, id, f0,
			prog(protoAt(1)), prog(protoAt(3)), prog(protoAt(10)),
			recProg(1), recProg(3), recProg(10), m1, rm, cut, hits, ms, true1(p1), rt, pcut, rr, hinfo, unk1)
	}
}
