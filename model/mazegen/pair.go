package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"text/tabwriter"
)

// A build is one side of a paired run: a revision's tree with the working
// copy's simulator, built once, and the preset it plays.
type build struct{ name, dir, bin, preset string }

// pair plays builds a and b on maps seeds from seed on, workers rounds at a
// time, and prints per number the mean difference b − a with its 95%
// interval and the maps where b is higher, lower and equal. args are the
// round flags both builds get.
func pair(revs, presets []string, args []string, seed int64,
	maps, workers int) error {
	tmp, err := os.MkdirTemp("", "mazegen-pair-")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	var builds [2]build
	for i := range builds {
		rev := revs[min(i, len(revs)-1)]
		preset := presets[min(i, len(presets)-1)]
		if i > 0 && rev == revs[0] {
			builds[i] = builds[0]
			builds[i].preset = preset
			continue
		}
		dir := filepath.Join(tmp, strconv.Itoa(i))
		commit, err := export(rev, dir)
		if err != nil {
			return err
		}
		if err = overlay(dir); err != nil {
			return err
		}
		bin := dir + ".mazegen"
		if err = compile(dir, bin); err != nil {
			return err
		}
		builds[i] = build{rev + " " + commit[:12], dir, bin, preset}
	}
	seeds := make([]int64, maps)
	for i := range seeds {
		seeds[i] = seed + int64(i)
	}
	numbers, err := playPairs(builds, args, seeds, workers)
	if err != nil {
		return err
	}
	for i, b := range builds {
		fmt.Printf("%c: %s, preset %s\n", 'A'+i, b.name, b.preset)
	}
	fmt.Printf("%d maps from seed %d, %s\n\n", maps, seed,
		strings.Join(args, " "))
	return compare(os.Stdout, numbers[0], numbers[1])
}

// export writes the tree of revision rev into dir, read-only: it resolves
// rev once, then reads each file of that commit without touching the
// working copy. It returns the commit id.
func export(rev, dir string) (string, error) {
	out, err := jj("log", "--no-graph", "-r", rev, "-T", `commit_id ++ "\n"`)
	if err != nil {
		return "", err
	}
	commits := strings.Fields(string(out))
	if len(commits) != 1 {
		return "", fmt.Errorf("revision %q is %d commits", rev, len(commits))
	}
	c := commits[0]
	out, err = jj("file", "list", "--ignore-working-copy", "-r", c)
	if err != nil {
		return "", err
	}
	for _, path := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		content, err := jj("file", "show", "--ignore-working-copy", "-r", c,
			"root-file:"+strconv.Quote(path))
		if err != nil {
			return "", err
		}
		file := filepath.Join(dir, path)
		if err = os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			return "", err
		}
		if err = os.WriteFile(file, content, 0o644); err != nil {
			return "", err
		}
	}
	return c, nil
}

// jj runs a jj command in the working directory, the repository's root.
func jj(args ...string) ([]byte, error) {
	var stderr bytes.Buffer
	cmd := exec.Command("jj", args...)
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("jj %s: %v: %s", strings.Join(args, " "), err,
			stderr.Bytes())
	}
	return out, nil
}

// simulator is the simulator's directory; both builds of a pair play with
// the working copy's, so that a pair compares bots, not simulators.
const simulator = "model/mazegen"

func overlay(dir string) error {
	target := filepath.Join(dir, simulator)
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	return os.CopyFS(target, os.DirFS(simulator))
}

// compile builds the simulator of the tree in dir into bin, with its arena
// beside it, where play finds it.
func compile(dir, bin string) error {
	for _, c := range [][]string{
		{"go", "build", "-o", bin, "./" + simulator},
		{"c++", "-std=c++17", "-O2", "-x", "c++",
			filepath.Join(simulator, "native/round.cu"), "-o", bin + ".arena"},
	} {
		cmd := exec.Command(c[0], c[1:]...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("%s in %s: %v: %s", strings.Join(c, " "), dir,
				err, out)
		}
	}
	return nil
}

// playPairs plays every seed with both builds, workers rounds at a time,
// and returns each build's numbers per seed.
func playPairs(builds [2]build, args []string, seeds []int64,
	workers int) ([2][]map[string]float64, error) {
	var numbers [2][]map[string]float64
	for i := range numbers {
		numbers[i] = make([]map[string]float64, len(seeds))
	}
	type job struct{ side, at int }
	jobs := make(chan job, 2*len(seeds))
	for m := range seeds {
		for side := range builds {
			jobs <- job{side, m}
		}
	}
	close(jobs)
	var (
		mu    sync.Mutex
		first error
		wg    sync.WaitGroup
	)
	for range workers {
		wg.Go(func() {
			for j := range jobs {
				mu.Lock()
				failed := first != nil
				mu.Unlock()
				if failed {
					return
				}
				b := builds[j.side]
				n, err := playRound(b, args, seeds[j.at])
				mu.Lock()
				if err != nil && first == nil {
					first = err
				}
				numbers[j.side][j.at] = n
				mu.Unlock()
				if err == nil {
					fmt.Fprintf(os.Stderr, "seed %d %c: score %v\n",
						seeds[j.at], 'A'+j.side, n["Score"])
				}
			}
		})
	}
	wg.Wait()
	return numbers, first
}

// playRound plays one round and returns the numbers of its result line.
func playRound(b build, args []string, seed int64) (map[string]float64,
	error) {
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(b.bin, append(slices.Clone(args), "-play", b.preset,
		"-seed", strconv.FormatInt(seed, 10))...)
	cmd.Dir = b.dir
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("seed %d with %s: %v: %s", seed, b.name, err,
			stderr.Bytes())
	}
	lines := bytes.Split(bytes.TrimSpace(stdout.Bytes()), []byte("\n"))
	var r any
	if err := json.Unmarshal(lines[len(lines)-1], &r); err != nil {
		return nil, err
	}
	n := map[string]float64{}
	flatten("", r, n)
	return n, nil
}

// skipped are result fields that are no comparison: the map's identity,
// fixed settings, and copies of other fields (Dense.score is Score,
// Dense.deaths the deaths by cause).
var skipped = []string{"Seed", "Turns", "Dense.turns", "Dense.score",
	"Dense.deaths"}

// flatten collects the numbers in v by their dotted path. Lists such as the
// trips are left out; their sums are fields of their own.
func flatten(path string, v any, n map[string]float64) {
	if slices.Contains(skipped, path) {
		return
	}
	switch v := v.(type) {
	case float64:
		n[path] = v
	case map[string]any:
		for k, x := range v {
			flatten(strings.TrimPrefix(path+"."+k, "."), x, n)
		}
	}
}

// compare prints per number the mean of the per-map differences b − a, its
// 95% interval, and the maps where b is higher, lower and equal. A number
// absent from a result, such as a cause with no damage, is 0.
func compare(w io.Writer, a, b []map[string]float64) error {
	var keys []string
	for _, side := range [][]map[string]float64{a, b} {
		for _, n := range side {
			for k := range n {
				if !slices.Contains(keys, k) {
					keys = append(keys, k)
				}
			}
		}
	}
	slices.Sort(keys)
	t := tabwriter.NewWriter(w, 0, 0, 2, ' ', tabwriter.AlignRight)
	_, err := fmt.Fprintln(t, "number\tmean B−A\t95% interval\tB>A\tB<A\tB=A\t")
	for _, k := range keys {
		if err != nil {
			return err
		}
		d := make([]float64, len(a))
		var higher, lower int
		for i := range d {
			d[i] = b[i][k] - a[i][k]
			switch {
			case d[i] > 0:
				higher++
			case d[i] < 0:
				lower++
			}
		}
		mean, half := interval(d)
		_, err = fmt.Fprintf(t, "%s\t%+.4g\t[%+.4g, %+.4g]\t%d\t%d\t%d\t\n", k, mean,
			mean-half, mean+half, higher, lower, len(d)-higher-lower)
	}
	return cmp.Or(err, t.Flush())
}

// interval returns the mean of d and the half-width of its 95% Student t
// interval, mean ± t(0.975, n−1)·s/√n with s the sample standard
// deviation. The half-width is NaN for a single map.
func interval(d []float64) (mean, half float64) {
	n := float64(len(d))
	for _, x := range d {
		mean += x
	}
	mean /= n
	var ss float64
	for _, x := range d {
		ss += (x - mean) * (x - mean)
	}
	if len(d) < 2 {
		return mean, math.NaN()
	}
	return mean, tQuantile(len(d)-1) * math.Sqrt(ss/(n-1)/n)
}

// t975 is the 0.975 quantile of Student's t with 1 to 30 degrees of freedom.
var t975 = [...]float64{12.706, 4.303, 3.182, 2.776, 2.571, 2.447, 2.365,
	2.306, 2.262, 2.228, 2.201, 2.179, 2.160, 2.145, 2.131, 2.120, 2.110,
	2.101, 2.093, 2.086, 2.080, 2.074, 2.069, 2.064, 2.060, 2.056, 2.052,
	2.048, 2.045, 2.042}

// tQuantile is the 0.975 quantile of Student's t with df degrees of freedom:
// from the table up to 30, beyond it the Cornish–Fisher expansion around
// the normal quantile, within 0.001 of the exact value there.
func tQuantile(df int) float64 {
	if df <= len(t975) {
		return t975[df-1]
	}
	const z = 1.959964
	v := float64(df)
	return z + (z*z*z+z)/(4*v) +
		(5*math.Pow(z, 5)+16*z*z*z+3*z)/(96*v*v)
}
