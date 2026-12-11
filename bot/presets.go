package main

import (
	"fmt"
	"slices"
	"sync"

	"github.com/saharasurfer/dats-escape-gamethon/bot/planner"
)

// presets tracks which preset the live bot plays by. The presets file is
// re-read on every switch, so a new or tuned preset needs no deploy.
type presets struct {
	path string

	mu     sync.Mutex
	name   string
	by     string
	preset planner.Preset
	// recallBy names who asked for a recall the bot has not sent yet.
	recallBy string
}

func newPresets(path string) (*presets, error) {
	p := &presets{path: path}
	return p, p.set("frontier", "start")
}

func (p *presets) set(name, by string) error {
	all, err := planner.LoadPresets(p.path)
	if err != nil {
		return err
	}
	preset, ok := all[name]
	if !ok {
		return fmt.Errorf("no preset %q in %s", name, p.path)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.name, p.by, p.preset = name, by, preset
	return nil
}

func (p *presets) active() (name, by string, preset planner.Preset) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.name, p.by, p.preset
}

// recall asks for the squad's recall with the next moves.
func (p *presets) recall(by string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.recallBy = by
}

// takeRecall returns who asked for a recall, "" if no one, and clears it.
func (p *presets) takeRecall() string {
	p.mu.Lock()
	defer p.mu.Unlock()
	by := p.recallBy
	p.recallBy = ""
	return by
}

// names lists the presets in the file, sorted.
func (p *presets) names() ([]string, error) {
	all, err := planner.LoadPresets(p.path)
	if err != nil {
		return nil, err
	}
	var names []string
	for n := range all {
		names = append(names, n)
	}
	slices.Sort(names)
	return names, nil
}
