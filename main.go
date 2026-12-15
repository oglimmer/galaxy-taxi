// Galaxy Taxi server: serves the game and runs the one shared "real world".
// No database: all state lives in memory and is gone on restart.
// Each client flies its own taxi and reports where it is; the server relays all taxis
// to everyone and decides taxi-taxi crashes, so both players crash at the same moment.
package main

import (
	"context"
	"embed"
	"encoding/json"
	"log"
	"math"
	"math/rand/v2"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
)

//go:embed index.html models sounds lib
var static embed.FS

// taxi half size, same as HX/HY/HZ in index.html
const hx, hy, hz = 1.4, 0.6, 1.4

// same as in index.html; the server enforces them so a changed client cannot cheat
const (
	homeSlots      = 8 // home pads in the city
	shotCooldown   = 15 * time.Second
	shotLife       = 2 * time.Second // a bullet flies this long
	shieldTime     = 5 * time.Second
	shieldCooldown = 30 * time.Second
	slack          = time.Second // network delay
	weatherEvery   = time.Minute
	stormTime      = 30 * time.Second
)

type State struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	Z      float64 `json:"z"`
	Ry     float64 `json:"ry"`
	Up     bool    `json:"up"`     // thruster on
	Alive  bool    `json:"alive"`  // false while crashed or before the game starts
	Ghost  bool    `json:"ghost"`  // just respawned: cannot crash into others yet
	Shield bool    `json:"shield"` // shots and taxis cannot crash it
	Wreck  int     `json:"wreck"`  // 1 = crashed and falling, 2 = burning on the ground
}

// shortcut: money is counted in the browser, so a changed browser can fake a high score; move money to the server if that happens

// msg is what a client sends: its state (t "s"), a shot it fired, or a hit its bullet made.
type msg struct {
	T string `json:"t"`
	State
	Dx    float64 `json:"dx"` // shot direction
	Dz    float64 `json:"dz"`
	ID    int     `json:"id"`    // hit: the player the bullet hit
	Money float64 `json:"money"` // state: the player's money now
	Name  string  `json:"name"`  // name: the name for the high score
	Pad   int     `json:"pad"`   // pad: the pad a guest got in or out at (0 = pad 2)
}

func touch(a, b State) bool {
	return math.Abs(a.X-b.X) < 2*hx && math.Abs(a.Y-b.Y) < 2*hy && math.Abs(a.Z-b.Z) < 2*hz
}

type player struct {
	st         State
	home       int       // home pad slot
	crashUntil time.Time // no second crash while the first one plays out
	shotAt     time.Time // last shot
	shotUsed   bool      // the last shot already hit someone
	shieldAt   time.Time // last time the shield went on
	money      int       // the player's money, from the last state
	name       string    // shown to others when this player shoots or gets shot
	out        chan any
}

func (p *player) canHit(now time.Time) bool {
	return p.st.Alive && !p.st.Ghost && now.After(p.crashUntil)
}

// send never blocks the world: a client too slow to read loses messages
func (p *player) send(m any) {
	select {
	case p.out <- m:
	default:
	}
}

type world struct {
	mu       sync.Mutex
	board    *board
	next     int
	players  map[int]*player
	stormAt  time.Time // when the last storm started
	stormAng float64   // its first wind direction
	pads     [4]int    // the roof (index into padSpots in index.html) each of pads 2-5 sits on
}

// padSpots: roofs a pad can sit on; must match padSpots.length in index.html
const padSpots = 52

// freeSpot is a random roof no pad sits on.
func freeSpot(pads [4]int, roll func(int) int) int {
	for {
		s := roll(padSpots)
		if !slices.Contains(pads[:], s) {
			return s
		}
	}
}

// usePad: a guest got in or out at pad k (0 = pad 2). That pad moves to another roof for all players.
func (w *world) usePad(k int, roll func(int) int) {
	if k < 0 || k >= len(w.pads) {
		return
	}
	w.pads[k] = freeSpot(w.pads, roll)
	for _, p := range w.players {
		p.send(map[string]any{"t": "pads", "spots": w.pads})
	}
}

// weather runs once a minute and is the same for all players:
// a 50% chance of a storm; with no storm, a 50% chance of the bazooka man.
func (w *world) weather(now time.Time, roll func() float64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	var m map[string]any
	if roll() < 0.5 {
		w.stormAt, w.stormAng = now, roll()*2*math.Pi
		m = w.stormMsg(now)
	} else if roll() < 0.5 {
		m = map[string]any{"t": "terror"}
	} else {
		return
	}
	for _, p := range w.players {
		p.send(m)
	}
}

// stormMsg is nil when no storm blows now.
func (w *world) stormMsg(now time.Time) map[string]any {
	left := stormTime - now.Sub(w.stormAt)
	if left <= 0 {
		return nil
	}
	return map[string]any{"t": "storm", "ang": w.stormAng, "left": left.Seconds()}
}

func (w *world) tick() {
	w.mu.Lock()
	defer w.mu.Unlock()
	now := time.Now()
	all := make(map[int]State, len(w.players))
	for id, p := range w.players {
		all[id] = p.st
		for id2, q := range w.players {
			if id < id2 && p.canHit(now) && q.canHit(now) && touch(p.st, q.st) {
				for _, v := range []*player{p, q} { // a shield survives the crash, the other taxi does not
					if !v.st.Shield {
						v.crashUntil = now.Add(3 * time.Second)
						v.send(map[string]string{"t": "crash", "why": "taxi"})
					}
				}
			}
		}
	}
	msg := map[string]any{"t": "s", "p": all}
	for _, p := range w.players {
		p.send(msg)
	}
}

// handle applies one client message; the caller holds w.mu.
func (w *world) handle(id int, p *player, m msg, now time.Time) {
	switch m.T {
	case "shot":
		if now.Sub(p.shotAt) < shotCooldown-slack {
			return
		}
		p.shotAt, p.shotUsed = now, false
		out := map[string]any{"t": "shot", "x": m.X, "y": m.Y, "z": m.Z, "dx": m.Dx, "dz": m.Dz, "by": id}
		for id2, q := range w.players {
			if id2 != id {
				q.send(out)
			}
		}
	case "hit": // the shooter's client saw its bullet hit; the server checks the shot is real
		q := w.players[m.ID]
		if q == nil || m.ID == id || p.shotUsed || now.Sub(p.shotAt) > shotLife+slack || !q.canHit(now) || q.st.Shield {
			return
		}
		p.shotUsed = true
		q.crashUntil = now.Add(3 * time.Second)
		q.send(map[string]string{"t": "crash", "why": "shot", "by": p.name})
		p.send(map[string]string{"t": "kill", "name": q.name}) // the shooter gets the bounty
	case "name": // the player quits: their money goes into the high scores and back to 0
		if !w.board.qualifies(p.money) {
			p.send(map[string]string{"t": "nosave"})
			return
		}
		w.board.add(&entry{Name: cleanName(m.Name), Score: p.money})
		p.send(map[string]any{"t": "saved", "score": p.money})
		p.money = 0
	case "pad":
		w.usePad(m.Pad, rand.IntN)
	default: // state
		if money := int(m.Money); money >= 0 && money < 1e9 {
			p.money = money
		}
		st := m.State
		if st.Shield && !p.st.Shield { // shield goes on
			if now.Sub(p.shieldAt) < shieldCooldown-slack {
				st.Shield = false
			} else {
				p.shieldAt = now
			}
		}
		if st.Shield && now.Sub(p.shieldAt) > shieldTime+slack {
			st.Shield = false
		}
		p.st = st
	}
}

// freeHome is the lowest home pad no player has; with all taken, players share.
func (w *world) freeHome(id int) int {
	used := map[int]bool{}
	for _, p := range w.players {
		used[p.home] = true
	}
	for k := range homeSlots {
		if !used[k] {
			return k
		}
	}
	return id % homeSlots
}

func (w *world) serveWS(rw http.ResponseWriter, r *http.Request) {
	c, err := websocket.Accept(rw, r, nil) // default: same-origin pages only
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(512)
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()

	p := &player{out: make(chan any, 16), name: cleanName(r.URL.Query().Get("name"))}
	w.mu.Lock()
	w.next++
	id := w.next
	p.home = w.freeHome(id)
	p.send(map[string]any{"t": "hello", "id": id, "home": p.home, "pads": w.pads}) // queued before any world state
	if m := w.stormMsg(time.Now()); m != nil {                                     // join during a storm: you get it too
		p.send(m)
	}
	w.players[id] = p
	w.mu.Unlock()
	log.Printf("player %d joined", id)
	defer func() {
		w.mu.Lock()
		delete(w.players, id)
		w.mu.Unlock()
		log.Printf("player %d left", id)
	}()

	go func() {
		for {
			select {
			case m := <-p.out:
				if wsjson.Write(ctx, c, m) != nil {
					cancel()
					return
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	for {
		var m msg
		if err := wsjson.Read(ctx, c, &m); err != nil {
			return
		}
		for _, v := range []float64{m.X, m.Y, m.Z, m.Ry, m.Dx, m.Dz} {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				return
			}
		}
		w.mu.Lock()
		w.handle(id, p, m, time.Now())
		w.mu.Unlock()
	}
}

func main() {
	file := os.Getenv("HIGHSCORE_FILE")
	if file == "" {
		file = "highscores.json"
	}
	w := &world{players: map[int]*player{}, board: loadBoard(file), pads: [4]int{-1, -1, -1, -1}}
	for k := range w.pads {
		w.pads[k] = freeSpot(w.pads, rand.IntN)
	}
	go func() {
		for range time.Tick(50 * time.Millisecond) {
			w.tick()
		}
	}()
	go func() {
		for now := range time.Tick(weatherEvery) {
			w.weather(now, rand.Float64)
		}
	}()
	http.HandleFunc("/ws", w.serveWS)
	http.HandleFunc("GET /api/highscores", func(rw http.ResponseWriter, r *http.Request) {
		w.mu.Lock()
		list := w.board.copy()
		w.mu.Unlock()
		rw.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(rw).Encode(list)
	})
	http.Handle("/", http.FileServerFS(static))
	addr := ":" + os.Getenv("PORT")
	if addr == ":" {
		addr = ":8080"
	}
	log.Printf("Galaxy Taxi on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
