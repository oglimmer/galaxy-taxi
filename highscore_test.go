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
	last := func() (m map[string]any) {
		for len(p.out) > 0 {
			switch v := (<-p.out).(type) {
			case map[string]any:
				m = v
			case map[string]string:
				m = map[string]any{"t": v["t"]}
			}
		}
		return
	}

	w.handle(1, p, msg{T: "name", Name: "broke"}, now0)
	if len(w.board.list) != 0 || last()["t"] != "nosave" {
		t.Fatal("quit with $0 must not save")
	}
	w.handle(1, p, msg{Money: 80.7}, now0)
	w.handle(1, p, msg{T: "name", Name: "  Ace\x00Pilot with a very long name  "}, now0)
	if m := last(); m["t"] != "saved" || m["score"] != 80 {
		t.Fatalf("want saved $80, got %v", m)
	}
	if p.money != 0 {
		t.Fatal("money goes back to 0 after quit")
	}
	w.handle(1, p, msg{T: "name", Name: "again"}, now0)
	if len(w.board.list) != 1 {
		t.Fatal("a second quit right away has $0 and must not save")
	}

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
