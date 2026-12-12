package maze

import "math"

// Sparse binary-feature logistic regression.

type Sample struct {
	F []int32
	Y float64
	G int // fold / group
}

type Dict map[string]int32

func (d Dict) ID(s string) int32 {
	if v, ok := d[s]; ok {
		return v
	}
	v := int32(len(d))
	d[s] = v
	return v
}

func Sigmoid(z float64) float64 { return 1 / (1 + math.Exp(-z)) }

func Predict(w []float64, f []int32) float64 {
	z := 0.0
	for _, i := range f {
		if int(i) < len(w) {
			z += w[i]
		}
	}
	return Sigmoid(z)
}

// Fit trains on samples where keep(s) is true. Full-batch Adam.
func Fit(ss []Sample, nf int, keep func(*Sample) bool, iters int, l2 float64) []float64 {
	w := make([]float64, nf)
	m := make([]float64, nf)
	v := make([]float64, nf)
	g := make([]float64, nf)
	lr, b1, b2 := 0.1, 0.9, 0.999
	n := 0
	for i := range ss {
		if keep(&ss[i]) {
			n++
		}
	}
	for t := 1; t <= iters; t++ {
		for i := range g {
			g[i] = l2 * w[i]
		}
		for i := range ss {
			s := &ss[i]
			if !keep(s) {
				continue
			}
			p := Predict(w, s.F)
			e := (p - s.Y) / float64(n)
			for _, j := range s.F {
				g[j] += e
			}
		}
		for i := range w {
			m[i] = b1*m[i] + (1-b1)*g[i]
			v[i] = b2*v[i] + (1-b2)*g[i]*g[i]
			mh := m[i] / (1 - math.Pow(b1, float64(t)))
			vh := v[i] / (1 - math.Pow(b2, float64(t)))
			w[i] -= lr * mh / (math.Sqrt(vh) + 1e-8)
		}
	}
	return w
}

// LogLoss of probability p for label y (natural log), clipped.
func LogLoss(p, y float64) float64 {
	p = math.Min(math.Max(p, 1e-4), 1-1e-4)
	if y > 0.5 {
		return -math.Log(p)
	}
	return -math.Log(1 - p)
}
