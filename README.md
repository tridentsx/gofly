# GoFly

![A Piper Cub floatplane over the Cedar Lake mountains in GoFly](docs/cedar-lake-hero.jpg)

GoFly is an offline radio-controlled flight simulator written in Go with the
Kaiju engine. Practise circuits from a pilot’s position on the ground, land
a floatplane on Cedar Lake, or try the packed snow at Frost Valley. Rewind the last
few seconds to try a tricky approach again.

- **Three 3D airfields** with fractal mountain ranges, valley haze, and a
  hangar, parking and picnic area at each club.
- **Real wind** that gusts and slowly changes direction, from calm to
  challenging, or random conditions for every flight. A windsock and a
  HUD wind arrow show where it blows.
- **Your own transmitter** in USB joystick mode on Windows, Linux and macOS,
  with trim, dual rates, expo and mixes. No drivers or extra libraries.
  Keyboard keys can be rebound.
- **Practice aids**: rewind, half speed, runway and approach starts, an
  automatic circuit to watch, and an orange locator when the model is
  far away or out of view.

The flight models are experimental. The [desktop guide](docs/desktop.md)
covers aircraft, fields, weather and USB transmitter calibration.
[Aircraft credits and licences](docs/validation/credits.txt) are included with each build.

## First flight

Download the archive for your machine from [GitHub Releases](https://github.com/tridentsx/gofly/releases)
once a version is tagged. Extract the entire folder and keep the game files
beside the launcher. You need a Vulkan-capable graphics driver.

| Platform | Archive ending | Launch from the extracted GoFly folder |
|---|---|---|
| Windows x64 | `windows_amd64.zip` | Open `GoFly.exe` |
| Linux x64 with X11 | `linux_amd64.tar.gz` | Run `./bin/gofly` |
| Apple Silicon with MoltenVK | `darwin_arm64.zip` | Run `./GoFly.command` (unsigned test build) |

Skip the intro with any key. Choose **Trainer** and **Pine Ridge HD** with
the arrow keys, then press **Enter**. Press **G** to set up on the runway,
**Space** to resume, and hold **E** to add power. Once the trainer has
picked up speed, pull back gently with **S**.

| Control | Keys |
|---|---|
| Throttle down / up | Q / E |
| Roll left / right | A / D |
| Push / pull | W / S |
| Rudder left / right | J / L |
| Pause / resume | Space |
| Rewind five seconds / one second | B / N |
| Set up on final approach | P |
| Flight settings and wind | F1 |
| Back to the main menu | Esc |
| Full screen on or off | F11 |

To fly with a transmitter or change keys, select **Controller** in the main
menu and press **Enter**.

## Fly your own airfield

Open a stitched 2:1 panorama directly with `GoFly.exe -pano "DJI_0001.JPG" -circuit`.
GoFly renders the full JPEG on a sphere from a fixed pilot position.
Use the [airfield contribution guide](airfields/README.md) to align the runway,
generate a menu preview and submit a field through a pull request.

## Build and release

On Linux or WSL, install Git, Go 1.27.4 and `glslang-tools`. From the
repository root, start the simulator. The launcher fetches the pinned Kaiju
Go module and prepares runtime content on the first run.

```sh
./desktop/run-kaiju.sh -hd -menu -aa -fps 60
```

For native Windows graphics from WSL, add `-windows` as the first argument.
For a terminal-only flight lab, run `go run ./cmd/rcsim lab` with Go 1.23.6
or newer. No engine checkout is needed for `go test ./...` at the root.

[GitHub Actions](https://github.com/tridentsx/gofly/actions/workflows/release.yml)
tests pull requests to main, merge queue entries and pushes to main.
It builds all three packages and checks their contents and SHA-256 sums.
To reproduce packaging locally with GoReleaser v2.20.6 and Python 3, run
`goreleaser release --snapshot --clean` followed by `python3 tools/check-release.py`.
The output goes into `dist/`.

Maintainers publish by pushing a new semantic version tag such as `v1.2.3`
on a tested commit. After the checks pass, GoReleaser uploads all three
archives and `checksums.txt` to GitHub Releases. Tags such as `v1.2.3-rc.1`
produce prereleases.

## Desktop flight prototype

Three [3D flying locations](docs/desktop.md#built-in-3d-airfields) are available without scenery downloads. Keep flying at Pine Ridge, practise on packed snow at Frost Valley or fly twin floats at Cedar Lake.

```sh
./desktop/run-kaiju.sh -windows -hd -menu -field lake -sun morning -aa -clouds -photo-lighting -fps 60
```

Try [Pine Ridge HD](docs/desktop.md#pine-ridge-hd) with atmospheric lighting, dynamic shadows and wind-responsive grass.

```sh
./desktop/run-kaiju.sh -hd -menu -field ridge-hd -pt60 -sun morning -circuit -weather light -aa -clouds -photo-lighting -fps 60
```

Run `./desktop/run-kaiju.sh -hd -menu -aa -fps 60` to
[choose an aircraft and airfield](docs/desktop.md#main-menu).
Use the arrow keys to select options and Enter to start.

Press **F1** in Kaiju for [wind and flight settings](docs/desktop.md#wind-and-flight-settings).
Try `-weather light -wind-from 90` for a crosswind from the right, or
`-weather random` for new conditions on every flight.

In Kaiju, press **X** to toggle the smoke trail and **M** for engine sound.
See [engine sound and smoke](docs/desktop.md#engine-sound-and-smoke).

Press **V** in Kaiju for a closer look at the moving controls. See
[aircraft detail and edge smoothing](docs/desktop.md#aircraft-detail-and-edge-smoothing) for the optional `-aa` preview.

WSL now launches the native Windows client for flight. Use `-linux` first
to override this. For a transmitter, plug it in as a USB joystick and pick it
in the [controller menu](docs/desktop.md#controller-menu). On Windows,
`./desktop/run-kaiju.sh -list-usb` lists what GoFly sees; see the
[Windows setup guide](docs/desktop.md#windows-transmitter-setup).

For [panorama practice](docs/desktop.md#panorama-practice-in-kaiju) with local rc-assets, run
`./desktop/run-kaiju.sh -hd -field osage -pt60 -circuit`. Omit `-circuit` to fly.

From the repository root, launch a complete Vulkan circuit.

```sh
./desktop/run-kaiju.sh -circuit
```

Omit `-circuit` for keyboard flight. `(cd desktop && go run . -circuit -tick 9800 -snapshot touchdown.png)`
renders a headless PNG from the same physics and tick loop. See the [desktop guide](docs/desktop.md) for Kaiju setup,
USB calibration and pending live checks.

Try the [experimental PT-60](docs/validation/pt60.md) with
`./desktop/run-kaiju.sh -pt60 -circuit` or fly it with `./desktop/run-kaiju.sh -pt60`.
Run `go run ./cmd/rcsim validate` for the three simulated handling metrics.

At about 40 seconds press **B** to rewind five seconds, **H** for half
speed and **Space** to repeat the landing. Press **T** before resuming to
take over on the keyboard. **G** starts runway practice and **P** sets up
an airborne approach.

![Headless software rendering just after touchdown](docs/physics/touchdown.png)

Run the remaining examples from the repository root with Go 1.23.6 or later.

## Tyre and landing practice

```sh
go run ./cmd/rcsim circuit
go run ./cmd/rcsim circuit -csv > circuit.csv
go run ./cmd/rcsim bounce -sink 1.6
go run ./cmd/rcsim bounce -sink 1.6 -damping 12
```

The [ground model](docs/physics/gear.md) combines tyre and strut flex.
Both desktop clients and both commands accept `-stiffness` in N/m and
`-damping` in N·s/m per main wheel. Try `./desktop/run-kaiju.sh -circuit -damping 12`
for a springier landing. The drop command isolates rebound at a selected
vertical speed. CSV includes each wheel's compression and normal load.

## Aerodynamic lab

```sh
go run ./cmd/rcsim lab
```

Open [the local lab](http://127.0.0.1:8080/) in a browser. If the port is
busy, add `-port 0` and open the address printed in the terminal. The Go
process serves embedded files on loopback only. Stop it with Ctrl+C.

1. Select **Run stall demo**. Watch lift rise and fall as incidence
   increases at constant airspeed. At zero speed the demo first sets
   airspeed to 10 m/s so the forces are visible.
2. Set incidence to 4°, select **Speed sweep**, then **Run speed sweep**.
   The coefficients stay flat while lift and drag rise with speed.
3. Change mass to move the weight line. Change wing area to move the
   lift and drag curves. Move incidence above 24° to see the range warning.

Export the same [synthetic model](docs/physics/polar.md) to CSV.

```sh
go run ./cmd/rcsim sweep -speed 10 > angles.csv
go run ./cmd/rcsim sweep -axis speed -angle 4 > speeds.csv
```

The angle sweep covers −20° through 24° in 1° steps. The speed sweep
covers 0 through 40 m/s in 1 m/s steps. Both accept `-area` in m² and
`-mass` in kg. The angle curve is illustrative and has no measured
aircraft data.

## Wind tunnel

For a single calculation with fixed coefficients, run the following.

```sh
go run ./cmd/rcsim tunnel -rho 1.2 -speed 10 -area 0.30 -cl 0.60 -cd 0.04
```

```text
Dynamic pressure: 60 Pa
Lift: 10.8 N
Drag: 0.72 N
```

These flags are also the defaults. Try twice the speed, export a CSV row
with full floating-point precision, or list the flags and units.

```sh
go run ./cmd/rcsim tunnel -speed 20
go run ./cmd/rcsim tunnel -speed 20 -csv
go run ./cmd/rcsim tunnel -h
```

Run `go test -count=1 ./...` and `go vet ./...` to check the code.

[Physics example](docs/physics/tunnel.md) · [Progress](docs/progress.md) · [Design brief](docs/RC-Simulator-Codex-Brief.md)

## Free fall

Run a two-second drop from rest or save the complete trajectory.

```sh
go run ./cmd/rcsim drop
go run ./cmd/rcsim drop -ticks 500 -csv > drop.csv
```

```text
Tick: 500
Time: 2 s
Downward travel: 19.6133 m
Downward speed: 19.6133 m/s
```

The CSV includes tick zero. Each tick adds 4 ms. World position and
velocity use north, east and down axes. The body-to-world quaternion is
ordered w,x,y,z. Body rates p,q,r are roll, pitch and yaw in rad/s.
See [motion and rotation](docs/physics/motion.md).

## Hands-off glide and elevator response

Run the synthetic glider from a steady 12 m/s glide. The pilot pulls back
3° above trim for half a second and releases. The table samples every
half second. CSV includes every 4 ms tick, including the initial state.

```sh
go run ./cmd/rcsim glide
go run ./cmd/rcsim glide -speed 10 -trim
go run ./cmd/rcsim glide -csv > glide.csv
go run ./cmd/rcsim glide -svg > glide.svg
go run ./cmd/rcsim glide -cg -0.02 -svg > aft.svg
```

Open the SVG files in a browser. Compare the pitch change during the gold
band. The CG is in metres forward of the wing reference point, from −0.05
to +0.05. Neutral stick retains the calculated elevator trim. Use `-trim`
alone to inspect a solution if the pulse exceeds available elevator travel.

![Synthetic glider response](docs/physics/glide.png)

[Glide physics and assumptions](docs/physics/glide.md)

## Electric trainer

Run a five-second manoeuvre from powered level trim at 50 m. Compare it
with a hands-off run in a steady wind blowing east at 3 m/s.

```sh
go run ./cmd/rcsim trainer
go run ./cmd/rcsim trainer -steady -east 3
go run ./cmd/rcsim trainer -wash=false -steady
go run ./cmd/rcsim trainer -csv > trainer.csv
go run ./cmd/rcsim trainer -aircraft internal/aircraft/trainer.json -hz 500 -strips 12
go test -count=1 -v -run TestConvergence ./internal/sim
```

The default speed is 12 m/s through the air. The wind example ends 60 m
north and 15 m east. Wind components are velocities towards north, east
and down. Trim is level relative to the air mass, so vertical wind moves
the model vertically relative to the ground.

CSV groups six rows per tick, one for each half-wing, tail, fin, fuselage
and propeller. Position uses north, east and down. The quaternion rotates
body to world, scalar first. Forces and moments use forward, right and
down axes about the CG and exclude gravity. Positive aileron, elevator
and rudder mean right roll, pull and right yaw. Normal load is positive up
along the body axis. A true polar_clamped marks a component that used an
endpoint coefficient.

[Trainer physics](docs/physics/trainer.md) · [Synthetic fixture](internal/aircraft/trainer.json)

## Contributing

Pull requests are welcome. See [CONTRIBUTING.md](CONTRIBUTING.md). Contributors
sign the [contributor licence agreement](CLA.md) once, by replying to a bot
comment on their first pull request. To add a photographed flying field, use
the [airfield contribution guide](airfields/README.md).

## Licence

GoFly is source-available under the
[PolyForm Noncommercial License 1.0.0](LICENSE). You may use, study,
modify and share it for any noncommercial purpose, including personal
flying, clubs, schools and research. Your own changes do not have to use
the same licence, but you must pass on the licence terms and the
`Required Notice` line. Commercial use, such as selling GoFly or including
it in a paid product or service, is not permitted without a separate
licence from the author.

Third-party parts keep their own licences: the Kaiju engine (MIT), the
aircraft and car models (CC BY 4.0) and the Rural Asphalt Road photograph
(CC0). See [credits](docs/validation/credits.txt).
