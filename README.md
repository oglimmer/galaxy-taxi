# Galaxy Taxi

A small 3D browser game. You fly a taxi over a city at night. You pick up guests on one landing pad and fly them to another pad for money.

It is one HTML file. It uses [three.js](https://threejs.org/), which the page loads from a CDN. There is no build step.

## Play

- **Space**: boost up. Gravity always pulls the taxi down.
- **Arrow keys / WASD**: steer. This works only while you fly. The keys follow the camera, so "up" always flies away from you.
- **Mouse drag**: turn the camera around the taxi.
- **Mouse wheel**: zoom.

## Rules

- If you hit a building, a house or the ground, you crash. The game puts you back on pad 1 (the gas station), and you lose your passenger.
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

## Run locally

Open `index.html` in a browser. You need an internet connection to load three.js. Opened as a file, the game shows simple shapes, because the browser does not load the 3D models in `models/` from a file.

To see the 3D models (taxi, guests, gas pump, trees), serve the folder:

```sh
python3 -m http.server 8000
```

Then open http://localhost:8000.

## Deploy

`.github/workflows/pages.yml` publishes the game to GitHub Pages on each push to `master`. In the repo, set **Settings → Pages → Source** to **GitHub Actions**.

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
