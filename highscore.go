package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"slices"
	"strings"
	"unicode"
)

const topN = 100

// entry is one high score line: a player's best money in one Real world visit.
type entry struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// board is the top 100, kept in a JSON file. All methods need w.mu.
type board struct {
	path string
	list []*entry // best first
}

func loadBoard(path string) *board {
	b := &board{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return b
	}
	if err == nil {
		err = json.Unmarshal(data, &b.list)
	}
	if err != nil { // keep the broken file for a human; never overwrite it
		log.Printf("high scores: cannot read %s (%v), moved to %s.bad, starting empty", path, err, path)
		_ = os.Rename(path, path+".bad")
		b.list = nil
	}
	b.sort()
	return b
}

func (b *board) sort() {
	slices.SortStableFunc(b.list, func(x, y *entry) int { return y.Score - x.Score })
	if len(b.list) > topN {
		b.list = b.list[:topN]
	}
}

func (b *board) qualifies(score int) bool {
	return score > 0 && (len(b.list) < topN || score > b.list[len(b.list)-1].Score)
}

func (b *board) add(e *entry) {
	b.list = append(b.list, e)
	b.sort()
	b.save()
}

// save writes a temp file and renames it, so a crash mid-write never leaves half a file.
func (b *board) save() {
	data, _ := json.MarshalIndent(b.list, "", " ")
	tmp := b.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		log.Printf("high scores: save failed: %v", err)
		return
	}
	if err := os.Rename(tmp, b.path); err != nil {
		log.Printf("high scores: save failed: %v", err)
	}
}

func (b *board) copy() []entry {
	out := make([]entry, len(b.list))
	for i, e := range b.list {
		out[i] = *e
	}
	return out
}

// cleanName keeps a name short and printable; the page shows it as text, never as HTML.
func cleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, strings.TrimSpace(s))
	if r := []rune(s); len(r) > 16 {
		s = string(r[:16])
	}
	if s == "" {
		return "Anonymous"
	}
	return s
}
