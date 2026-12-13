package belief

import (
	"bufio"
	"bytes"
	"compress/gzip"
	_ "embed"
	"encoding/binary"
	"io"
	"maps"
	"slices"
	"sync"
)

// Count is how many training cells had a key, and how many were floor.
type Count struct{ F, N uint32 }

// Tables are the trained model: counts per lattice, 3×3 and 5×5 key, and
// per map size the other maps' vote on each cell (see votes).
type Tables struct {
	Lat, K3, K5 map[uint64]Count
	Votes       map[int][]uint8
	p0          float64 // floor share of all training cells
}

// NewTables returns empty tables to train.
func NewTables() *Tables {
	return &Tables{Lat: map[uint64]Count{}, K3: map[uint64]Count{},
		K5: map[uint64]Count{}, Votes: map[int][]uint8{}}
}

// Add counts one training cell.
func (t *Tables) Add(k [3]uint64, isFloor bool) {
	for i, m := range [3]map[uint64]Count{t.Lat, t.K3, t.K5} {
		c := m[k[i]]
		c.N++
		if isFloor {
			c.F++
		}
		m[k[i]] = c
	}
}

// Finish computes the prior once training is done.
func (t *Tables) Finish() {
	var f, n float64
	for _, c := range t.Lat {
		f += float64(c.F)
		n += float64(c.N)
	}
	t.p0 = f / n
}

// P is the probability of floor for keys k: each finer table shrinks
// towards the coarser one, so a rare pattern leans on its lattice key.
func (t *Tables) P(k [3]uint64) float64 {
	pl := smooth(t.Lat, k[0], t.p0, 2)
	p3 := smooth(t.K3, k[1], pl, 4)
	return smooth(t.K5, k[2], p3, 4)
}

func smooth(m map[uint64]Count, k uint64, prior, a float64) float64 {
	c, ok := m[k]
	if !ok {
		return prior
	}
	return (float64(c.F) + a*prior) / (float64(c.N) + a)
}

//go:embed tables.gz
var embedded []byte

// Embedded is the model trained by ./model/belief/train, decoded once.
var Embedded = sync.OnceValue(func() *Tables {
	t, err := Decode(bytes.NewReader(embedded))
	if err != nil {
		panic(err)
	}
	return t
})

// Encode writes t gzipped: each table as sorted keys by delta with their
// counts, then each size's votes, all as varints.
func (t *Tables) Encode(w io.Writer) error {
	z, _ := gzip.NewWriterLevel(w, gzip.BestCompression)
	bw := bufio.NewWriter(z)
	put := func(v uint64) {
		var b [binary.MaxVarintLen64]byte
		_, _ = bw.Write(b[:binary.PutUvarint(b[:], v)])
	}
	for _, m := range []map[uint64]Count{t.Lat, t.K3, t.K5} {
		ks := slices.Sorted(maps.Keys(m))
		put(uint64(len(ks)))
		prev := uint64(0)
		for _, k := range ks {
			put(k - prev)
			put(uint64(m[k].F))
			put(uint64(m[k].N))
			prev = k
		}
	}
	sizes := slices.Sorted(maps.Keys(t.Votes))
	put(uint64(len(sizes)))
	for _, s := range sizes {
		put(uint64(s))
		_, _ = bw.Write(t.Votes[s])
	}
	if err := bw.Flush(); err != nil {
		return err
	}
	return z.Close()
}

// Decode reads tables Encode wrote.
func Decode(r io.Reader) (*Tables, error) {
	z, err := gzip.NewReader(r)
	if err != nil {
		return nil, err
	}
	br := bufio.NewReader(z)
	var rerr error
	get := func() uint64 {
		v, err := binary.ReadUvarint(br)
		if err != nil && rerr == nil {
			rerr = err
		}
		return v
	}
	t := NewTables()
	for _, m := range []map[uint64]Count{t.Lat, t.K3, t.K5} {
		n := get()
		k := uint64(0)
		for range n {
			k += get()
			m[k] = Count{F: uint32(get()), N: uint32(get())}
		}
	}
	for range get() {
		s := int(get())
		v := make([]uint8, s*s)
		if _, err := io.ReadFull(br, v); err != nil {
			return nil, err
		}
		t.Votes[s] = v
	}
	if rerr != nil {
		return nil, rerr
	}
	t.Finish()
	return t, nil
}
