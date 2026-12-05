# Galaxy Taxi

A small 3D browser game. You fly a taxi over a city at night. You pick up guests on one landing pad and fly them to another pad for money.

It is one HTML file. It uses [three.js](https://threejs.org/), which the page loads from a CDN. There is no build step for the game.

## Modes

- **Practice**: you fly alone. This needs no server.
- **Real world**: all players fly in one shared city. Real world is always Easy. You see the other taxis. If two taxis touch, both crash. A bullet that hits a taxi crashes it, and the shooter gets $100.
- The shield stops bullets. It also stops taxi crashes: if a taxi hits your shield, only the other taxi crashes. The shield does not stop crashes into buildings or the ground. After a respawn, your taxi is a "ghost" for 3 seconds (and as long as it still sits inside another taxi), so it cannot crash into other taxis. Each player has their own guests.

### High scores (Real world)

- The score is the most money you had in one visit. Spending money on fuel or shots does not lower it.
- The server keeps the top 100. When your money gets into the top 100, the game asks for your name once, after your next crash (never while you fly). After that, your line grows with your money.
- The start screen shows the list.
- The list is in a JSON file. Set the path with `HIGHSCORE_FILE` (default `highscores.json`). In Kubernetes it is on a small volume, so it stays after a restart.

Real world needs the Go server (`main.go`). There is no database: the world is in memory, and the high scores are in the file.

## Play

- **Space**: boost up. Gravity always pulls the taxi down.
- **Arrow keys / WASD**: steer. This works only while you fly. The keys follow the camera, so "up" always flies away from you.
- **Mouse drag**: turn the camera around the taxi.
- **Mouse wheel**: zoom.
- **E**: shoot. A shot costs $10. You can shoot once every 15 seconds. The bullet flies ahead and turns a little toward a taxi in front of it (up to about 35° to the side, at most 70 units away). `HOMING_TURN` sets how fast it turns.
- **F**: shield for 5 seconds. You can use it once every 30 seconds.

## Rules

- Each player has their own home pad (cyan, "HOME"). You start there, and you go back there after a crash. A home pad never has a guest. There are 8 home pads. With more than 8 players, players share them.
- If you hit a building, a house or the ground, you crash. The game puts you back on your home pad, and you lose your passenger.
- To land, come down slowly on a pad. The gauge on the right shows your vertical speed. Green means safe. If you move sideways too fast, you also crash. The text at the top left shows both speeds.
- Guests appear on the pads. A guest's color is the color of the pad they want to go to.
- Land on a guest's pad, and the guest walks to the taxi. A light beam then shows the drop-off pad.
- When you land there, you get paid. The fare is $15, plus a bonus for distance, minus $0.5 for every second of the ride. The lowest fare is $5. The text at the top left shows the fare now.
- If you fly into a guest, the guest dies. A waiting guest is then lost, and a new guest appears.
- Only one guest waits at a time. The next guest appears after you deliver one, or after you crash with one.

## Fuel

- Boost uses fuel. A full tank is about 60 seconds of boost, which is about 3 to 4 deliveries. The bar left of the speed gauge shows your fuel.
- Pad 1 has a gas station. Stay landed there to refuel. Fuel costs money: a full tank costs $50. If you run out of money, refueling stops.
- With an empty tank, you cannot boost. If you land on a pad with an empty tank, the game tows you to the gas station. After a tow or a crash, you always have at least 25% fuel.

## Run with the server (both modes)

```sh
go run .
```

Then open http://localhost:8080. Set `PORT` to use another port. `go build` makes one binary that holds the game files too.

`go test ./...` tests the taxi-crash rule.

## Run without the server (Practice only)

Open `index.html` in a browser. You need an internet connection to load three.js. Opened as a file, the game shows simple shapes, because the browser does not load the 3D models in `models/` from a file.

To see the 3D models (taxi, guests, gas pump, trees), serve the folder:

```sh
python3 -m http.server 8000
```

Then open http://localhost:8000.

## Deploy

### Kubernetes (https://space.oglimmer.com/, both modes)

The image is `registry.oglimmer.com/galaxy-taxi` (arm64). The Helm chart is `helm/galaxy-taxi`: one pod, one Service, a Traefik Ingress with a cert-manager certificate, and a 64Mi Longhorn volume for the high scores. `helm uninstall` keeps the volume. Keep it at 1 pod: the shared world lives in the pod's memory.

```sh
./oglimmer.sh build   # build + push the image, restart the pod
./oglimmer.sh helm    # first install, and after chart changes
```

### GitHub Pages (Practice only)

`.github/workflows/pages.yml` publishes the game to GitHub Pages on each push to `master`. In the repo, set **Settings → Pages → Source** to **GitHub Actions**. GitHub Pages has no Go server, so there only Practice works. Real world shows "No connection to the server" and you fly alone.

## Tuning

The physics numbers are at the top of the script in `index.html`:

| Constant | What it sets |
|---|---|
| `GRAVITY` | how fast the taxi falls |
| `BOOST` | the upward push from Space |
| `STEER` | the sideways push from the steering keys |
| `DRAG` | how fast sideways speed fades |
| `SAFE_VY` | the highest fall speed for a safe landing |
| `SAFE_H` | the highest sideways speed for a safe landing |
| `FUEL_MAX` | the size of the tank |
| `FUEL_BURN` | the fuel used per second of boost |
| `REFUEL_RATE` | the fuel added per second at the gas station |
| `FUEL_PRICE` | the money per unit of fuel |
| `EMERGENCY_FUEL` | the lowest fuel after a crash or a tow |

The fare formula is in `fareFor()`.
