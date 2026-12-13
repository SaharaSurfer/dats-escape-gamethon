package main

import (
	"bufio"
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/saharasurfer/dats-escape-gamethon/game"
)

// The CUDA build's --verify option supplies the freshly compiled executable.
func TestRoundEngineParity(t *testing.T) {
	gpu := os.Getenv("MAZE_VERIFY_ARENA")
	if gpu == "" {
		t.Skip("requires the CUDA build")
	}
	cpu := filepath.Join(t.TempDir(), "cpu")
	build := exec.Command("c++", "-std=c++17", "-O2", "-x", "c++",
		"native/round.cu", "-o", cpu)
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
	const limit = 30
	a := populate(generate(97, 17, true), 17, true)
	var input bytes.Buffer
	w := bufio.NewWriter(&input)
	if err := a.initialize(w, 17, limit, 2); err != nil {
		t.Fatal(err)
	}
	// The first party waits on spawn; later parties get new positions. Two
	// groups of opponents patrol meanwhile.
	var wait [squadSize]order
	for i := range wait {
		wait[i] = newOrder()
	}
	for range limit {
		if err := encode(w, int32(0), wait); err != nil {
			t.Fatal(err)
		}
	}
	run := func(exe string) ([]frame, []game.State) {
		t.Helper()
		cmd := exec.Command(exe)
		cmd.Stdin = bytes.NewReader(input.Bytes())
		cmd.Stderr = os.Stderr
		output, err := cmd.Output()
		if err != nil {
			t.Fatal(err)
		}
		r := bytes.NewReader(output)
		var frames []frame
		var states []game.State
		prev := int32(1)
		for range limit + 1 {
			var f frame
			if err := decode(r, &f); err != nil {
				t.Fatal(err)
			}
			s, _, err := f.observation(r, a.Stride, "parity", prev)
			if err != nil {
				t.Fatal(err)
			}
			prev = f.Party
			frames = append(frames, f)
			states = append(states, s)
		}
		if r.Len() != 0 {
			t.Fatal("trailing arena output")
		}
		return frames, states
	}
	expected, observations := run(cpu)
	actual, got := run(gpu)
	for i := range actual {
		if actual[i] != expected[i] || !reflect.DeepEqual(got[i], observations[i]) {
			t.Fatalf("CPU and CUDA diverged at turn %d", i+1)
		}
	}
}
