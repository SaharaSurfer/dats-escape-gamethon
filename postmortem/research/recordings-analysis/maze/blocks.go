package maze

// Block lattice: the map is a 2x-upscaled grid maze. Cell x belongs to block
// bx = (x+1)/2 (cells 3,4 -> 2; 1,2 -> 1). Block (even,even) = room,
// (odd,odd) = pillar, mixed parity = passage. Centre cell 411 (or 455) lies
// in block 206 (228), a room; BC() gives that block.

const Mixed = 3

type Blocks struct {
	N     int      // blocks per side
	Lab   []uint8  // Unseen/Floor/Wall/Mixed
	Obs   []uint8  // observed cells in block (0..4)
	Fl    []uint8  // floor cells observed
	Tn    []uint16 // first turn any cell of the block was seen
	TnAll []uint16 // turn by which all observed cells were seen (last first-seen)
}

func (r *Round) BC() int { return (int(r.C()) + 1) / 2 }

func (r *Round) Blocks() *Blocks {
	n := r.Size/2 + 2
	b := &Blocks{N: n, Lab: make([]uint8, n*n), Obs: make([]uint8, n*n), Fl: make([]uint8, n*n), Tn: make([]uint16, n*n), TnAll: make([]uint16, n*n)}
	for i, l := range r.Lab {
		if l == 0 {
			continue
		}
		x, y := i%r.Size, i/r.Size
		k := ((y+1)/2)*n + (x+1)/2
		if b.Obs[k] == 0 || r.Turn[i] < b.Tn[k] {
			b.Tn[k] = r.Turn[i]
		}
		if r.Turn[i] > b.TnAll[k] {
			b.TnAll[k] = r.Turn[i]
		}
		b.Obs[k]++
		if l == Floor {
			b.Fl[k]++
		}
	}
	for k, o := range b.Obs {
		switch {
		case o == 0:
		case b.Fl[k] == o:
			b.Lab[k] = Floor
		case b.Fl[k] == 0:
			b.Lab[k] = Wall
		default:
			b.Lab[k] = Mixed
		}
	}
	return b
}

func (b *Blocks) At(bx, by int) uint8 {
	if bx < 0 || by < 0 || bx >= b.N || by >= b.N {
		return 0
	}
	return b.Lab[by*b.N+bx]
}

// BlockKind: 'R','P','G'.
func BlockKind(bx, by int) byte {
	switch {
	case bx%2 == 0 && by%2 == 0:
		return 'R'
	case bx%2 == 1 && by%2 == 1:
		return 'P'
	}
	return 'G'
}

// BlockCentre returns the cell-space centre of block (bx,by): cells 2b-1,2b.
func BlockCentre(bx, by int) (float64, float64) {
	return float64(2*bx) - 0.5, float64(2*by) - 0.5
}
