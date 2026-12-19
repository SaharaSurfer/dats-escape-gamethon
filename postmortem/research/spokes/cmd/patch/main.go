// patch: print the known terrain of a box at a turn, with the radius bands.
// usage: patch <recording> <turn> <x0> <y0> <x1> <y1>
package main

import (
	"fmt"
	"log"
	"math"
	"os"
	"strconv"

	"github.com/saharasurfer/dats-escape-gamethon/contracts"
	"github.com/saharasurfer/dats-escape-gamethon/model"
)

func main() {
	_, turns, err := contracts.ReadRecording(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	a := make([]int, 5)
	for i := range a {
		a[i], _ = strconv.Atoi(os.Args[2+i])
	}
	w := model.NewWorld()
	for _, t := range turns {
		if err := w.UpdateRecorded(t); err != nil {
			log.Fatal(err)
		}
		if w.State.TurnNo >= a[0] {
			break
		}
	}
	mice := map[model.Cell]bool{}
	for _, m := range w.State.Mice {
		if len(m.Position) == 2 {
			mice[model.Cell{m.Position[0], m.Position[1]}] = true
		}
	}
	for y := a[2]; y <= a[4]; y++ {
		fmt.Printf("%3d ", y)
		for x := a[1]; x <= a[3]; x++ {
			c := model.Cell{x, y}
			r := math.Hypot(float64(x-411), float64(y-411))
			ch := byte(' ')
			switch w.Terrain[c] {
			case model.Floor:
				ch = '.'
				if r >= 391.5 && r < 394.5 {
					ch = 'o'
				}
			case model.Wall:
				ch = '#'
			}
			if mice[c] {
				ch = 'M'
			}
			fmt.Printf("%c", ch)
		}
		fmt.Println()
	}
}
