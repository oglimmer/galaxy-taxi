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
	a := &player{out: make(chan any, 16), name: "Ann"}
	b := &player{out: make(chan any, 16), name: "Bob"}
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
	if m, _ := last(b).(map[string]string); m["t"] != "crash" || m["by"] != "Ann" {
		t.Fatal("shot must crash b and name the shooter", m)
	}
	if m, _ := last(a).(map[string]string); m["t"] != "kill" || m["name"] != "Bob" {
		t.Fatal("the shooter must get the kill and the victim's name", m)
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

func TestWeather(t *testing.T) {
	w := &world{players: map[int]*player{}}
	p := &player{out: make(chan any, 16)}
	w.players[1] = p
	now := time.Now()
	rolls := func(v ...float64) func() float64 {
		return func() float64 { r := v[0]; v = v[1:]; return r }
	}
	got := func() string {
		if len(p.out) == 0 {
			return ""
		}
		return (<-p.out).(map[string]any)["t"].(string)
	}
	w.weather(now, rolls(0.9, 0.9))
	if got() != "" {
		t.Fatal("no storm, no bazooka man")
	}
	w.weather(now, rolls(0.9, 0.1))
	if got() != "terror" {
		t.Fatal("want the bazooka man")
	}
	w.weather(now, rolls(0.1, 0.25))
	if got() != "storm" {
		t.Fatal("want a storm")
	}
	if m := w.stormMsg(now.Add(10 * time.Second)); m == nil || m["left"].(float64) != 20 {
		t.Fatal("a late joiner gets the 20 s that are left")
	}
	if w.stormMsg(now.Add(stormTime)) != nil {
		t.Fatal("storm is over after 30 s")
	}
}

func TestUsePad(t *testing.T) {
	p := &player{out: make(chan any, 4)}
	w := &world{players: map[int]*player{1: p}, pads: [4]int{0, 1, 2, 3}}
	next := []int{2, 3, 7} // 2 and 3 are taken: the pad must skip them
	w.usePad(1, func(int) int { s := next[0]; next = next[1:]; return s })
	if w.pads != [4]int{0, 7, 2, 3} {
		t.Fatalf("only pad 3 moves, to a free roof: %v", w.pads)
	}
	if m := (<-p.out).(map[string]any); m["t"] != "pads" {
		t.Fatal("all players hear about it")
	}
	w.usePad(9, nil) // bad pad number: nothing happens
}
