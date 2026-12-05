package main

import (
	"testing"
	"time"
)

func TestTaxiCrash(t *testing.T) {
	w := &world{players: map[int]*player{}, board: &board{path: t.TempDir() + "/hs.json"}}
	add := func(id int, st State) *player {
		p := &player{st: st, out: make(chan any, 16)}
		w.players[id] = p
		return p
	}
	crashes := func(p *player) (n int) {
		for len(p.out) > 0 {
			if m, ok := (<-p.out).(map[string]string); ok && m["t"] == "crash" {
				n++
			}
		}
		return
	}
	a := add(1, State{X: 0, Y: 10, Alive: true})
	b := add(2, State{X: 2, Y: 10.5, Alive: true}) // overlaps a
	c := add(3, State{X: 2, Y: 10, Alive: true, Ghost: true})
	d := add(4, State{X: 20, Y: 10, Alive: true}) // far away

	w.tick()
	if crashes(a) != 1 || crashes(b) != 1 {
		t.Fatal("a and b touch: both must crash once")
	}
	if crashes(c) != 0 || crashes(d) != 0 {
		t.Fatal("ghost and far taxi must not crash")
	}
	w.tick()
	if crashes(a) != 0 || crashes(b) != 0 {
		t.Fatal("no second crash during the crash cooldown")
	}
	a.crashUntil, b.crashUntil = time.Time{}, time.Time{}
	b.st.Alive = false
	w.tick()
	if crashes(a) != 0 {
		t.Fatal("a crashed taxi cannot be hit")
	}
}

func TestShieldAndShots(t *testing.T) {
	w := &world{players: map[int]*player{}, board: &board{path: t.TempDir() + "/hs.json"}}
	a := &player{out: make(chan any, 16)}
	b := &player{out: make(chan any, 16)}
	w.players[1], w.players[2] = a, b
	now := time.Now()
	last := func(p *player) (m any) {
		for len(p.out) > 0 {
			m = <-p.out
		}
		return
	}
	isCrash := func(m any) bool { c, ok := m.(map[string]string); return ok && c["t"] == "crash" }
	crashes := func(p *player) (hit bool) { // any crash among the queued messages
		for len(p.out) > 0 {
			hit = isCrash(<-p.out) || hit
		}
		return
	}

	// shield: on, then off after 5s, and not again before the 30s cooldown
	w.handle(1, a, msg{State: State{Alive: true, Shield: true}}, now)
	if !a.st.Shield {
		t.Fatal("shield should turn on")
	}
	w.handle(1, a, msg{State: State{Alive: true, Shield: true}}, now.Add(7*time.Second))
	if a.st.Shield {
		t.Fatal("shield must end after 5s")
	}
	w.handle(1, a, msg{State: State{Alive: true, Shield: true}}, now.Add(10*time.Second))
	if a.st.Shield {
		t.Fatal("shield must wait for its cooldown")
	}

	// taxi crash: a has its shield, b does not -> only b crashes
	a.st, a.shieldAt = State{Alive: true, Shield: true}, time.Now()
	b.st = State{X: 1, Alive: true}
	w.tick()
	if crashes(a) || !crashes(b) {
		t.Fatal("shielded taxi survives, the other crashes")
	}

	// shots: the hit needs a real shot, one hit per shot, and a 15s cooldown
	b.crashUntil = time.Time{}
	w.handle(1, a, msg{T: "hit", ID: 2}, now)
	if isCrash(last(b)) {
		t.Fatal("hit without a shot must be ignored")
	}
	a.st.Shield = false
	w.handle(1, a, msg{T: "shot", Dx: 1}, now)
	if m, _ := last(b).(map[string]any); m["t"] != "shot" {
		t.Fatal("others must see the shot")
	}
	b.st.Shield = true
	w.handle(1, a, msg{T: "hit", ID: 2}, now)
	if isCrash(last(b)) {
		t.Fatal("shield must block the shot")
	}
	b.st.Shield = false
	w.handle(1, a, msg{T: "hit", ID: 2}, now)
	if !isCrash(last(b)) {
		t.Fatal("shot must crash b")
	}
	if m, _ := last(a).(map[string]string); m["t"] != "kill" {
		t.Fatal("the shooter must get the kill")
	}
	b.crashUntil = time.Time{}
	w.handle(1, a, msg{T: "hit", ID: 2}, now)
	if isCrash(last(b)) {
		t.Fatal("one shot hits once")
	}
	w.handle(1, a, msg{T: "shot"}, now.Add(5*time.Second))
	if last(b) != nil {
		t.Fatal("shot during the cooldown must be ignored")
	}
}

func TestFreeHome(t *testing.T) {
	w := &world{players: map[int]*player{1: {home: 0}, 2: {home: 2}}}
	if got := w.freeHome(3); got != 1 {
		t.Fatalf("want slot 1, got %d", got)
	}
}

var now0 = time.Now()
