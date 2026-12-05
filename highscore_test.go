package main

import (
	"os"
	"strings"
	"testing"
)

func TestHighScore(t *testing.T) {
	path := t.TempDir() + "/hs.json"
	w := &world{players: map[int]*player{}, board: loadBoard(path)}
	p := &player{out: make(chan any, 16)}
	w.players[1] = p
	got := func() (ts []string) {
		for len(p.out) > 0 {
			if m, ok := (<-p.out).(map[string]string); ok {
				ts = append(ts, m["t"])
			}
		}
		return
	}

	w.handle(1, p, msg{T: "name", Name: "cheat"}, now0)
	if len(w.board.list) != 0 {
		t.Fatal("a name without the question must be ignored")
	}
	w.handle(1, p, msg{Money: 50}, now0)
	w.handle(1, p, msg{Money: 60}, now0)
	if g := got(); len(g) != 1 || g[0] != "top" {
		t.Fatalf("want one 'top' question, got %v", g)
	}
	w.handle(1, p, msg{T: "name", Name: "  Ace\x00Pilot with a very long name  "}, now0)
	w.handle(1, p, msg{Money: 80}, now0) // the entry follows the best money
	w.handle(1, p, msg{Money: 20}, now0) // spending does not lower it

	b := loadBoard(path) // as after a restart
	if len(b.list) != 1 || b.list[0].Name != "AcePilot with a " || b.list[0].Score != 80 {
		t.Fatalf("saved board wrong: %+v", b.list[0])
	}

	// only the top 100 stay; a low score no longer qualifies
	for i := range 120 {
		b.add(&entry{Name: "x", Score: 100 + i})
	}
	if len(b.list) != topN || b.list[0].Score != 219 || b.qualifies(100) || !b.qualifies(500) {
		t.Fatal("board must keep the best 100")
	}

	// a broken file is kept as .bad, not overwritten
	os.WriteFile(path, []byte("{oops"), 0o644)
	if b := loadBoard(path); len(b.list) != 0 {
		t.Fatal("broken file: start empty")
	}
	if data, _ := os.ReadFile(path + ".bad"); !strings.Contains(string(data), "oops") {
		t.Fatal("broken file must be kept")
	}
}
