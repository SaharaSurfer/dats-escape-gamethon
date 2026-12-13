package main

import (
	"cmp"
	"slices"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// fullEvery is how many turns a live viewer that skipped a turn waits for
// the whole safe-cell layer.
const fullEvery = 200

// safeLayer sends the model's safe-cell layer as changes against the
// layer it sent last. The zero value sends the whole layer first.
type safeLayer struct {
	sent  map[model.Cell]int
	turns int
}

func (l *safeLayer) next(w *model.World) *contracts.SafeCells {
	now := w.SafeCells()
	out := &contracts.SafeCells{
		Full:  l.sent == nil || l.turns%fullEvery == 0,
		Cells: [][3]int{},
	}
	for c, class := range now {
		if out.Full || l.sent[c] != class {
			out.Cells = append(out.Cells, [3]int{c[0], c[1], class})
		}
	}
	if !out.Full {
		for c := range l.sent {
			if _, ok := now[c]; !ok {
				out.Cells = append(out.Cells,
					[3]int{c[0], c[1], contracts.ClassNone})
			}
		}
	}
	slices.SortFunc(out.Cells, func(a, b [3]int) int {
		return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(a[1], b[1]))
	})
	l.sent = now
	l.turns++
	if !out.Full && len(out.Cells) == 0 {
		return nil
	}
	return out
}
