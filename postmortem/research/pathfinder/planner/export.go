package planner

import (
	"github.com/saharasurfer/dats-escape-gamethon/game"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

// BallFuture returns, for k = 0..h-1, the cells balls sweep on turn now+k
// as the bot's model predicts them: exact balls rolled forward, inexact
// ones (wide danger) held for the first two turns only, as Plan does.
func BallFuture(w *model.World, h int) []map[model.Cell]bool {
	out := make([]map[model.Cell]bool, h)
	for k := range out {
		out[k] = map[model.Cell]bool{}
	}
	for _, d := range dangers(w) {
		if len(d) < 2 || len(d) > exactSweep {
			for k := 0; k < min(2, h); k++ {
				for _, c := range d {
					out[k][c] = true
				}
			}
			continue
		}
		for k := 0; k < h; k++ {
			for _, c := range d {
				out[k][c] = true
			}
			n := len(d)
			var facing string
			for name, dir := range dirs {
				if add(d[n-2], dir, 1) == d[n-1] {
					facing = name
				}
			}
			d = w.BallPath(game.DtoVisibleTrap{Type: "ball", Active: true,
				Position: d[n-1][:], Facing: facing})
			if len(d) < 2 {
				break
			}
		}
	}
	return out
}

// Exported views of the planner's sets, for the prototype.
func Standing(w *model.World) map[model.Cell]bool             { return standing(w) }
func NextSweeps(w *model.World) map[model.Cell]bool           { return nextSweeps(w) }
func NoRest(w *model.World) map[model.Cell]bool               { return noRest(w) }
func Shut(t map[model.Cell]model.Terrain) map[model.Cell]bool { return shut(t) }
func Exit() model.Cell                                        { return exit }
