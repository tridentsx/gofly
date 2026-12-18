# Desktop flight and landing practice

![Pilot view from the headless snapshot renderer](physics/trainer-view.png)

## Startup screen

Menu launches show the blue-sky GoFly artwork and play the 4-second
stereo intro once. Press any key or click to skip to the menu. Use
`-splash=false` to bypass it or `-mute` for a short silent intro and
muted engine. Direct flights bypass the intro. Both files are embedded
from `desktop/kaiju/startup` at build time. The menus click softly when
you move between rows (Up / Down) and when you change or choose a value
(Left / Right / Enter); `-mute` silences them too.

## Main menu

Run `./desktop/run-kaiju.sh` for the keyboard menu. This example
preselects the PT-60 and Osage for an automatic flight.

```sh
./desktop/run-kaiju.sh -menu -pt60 -field osage -circuit -hd -aa -fps 60
```

Use **Up / Down** to move between Aircraft, Airfield and Start.
Use **Left / Right** to change the selected option. Press **Enter** to
load the flight or **Esc** to quit. In flight, **Esc** returns to this menu
to pick another combination. **F1** remains the in-flight settings menu.

| Aircraft | Flag | Characteristics |
|---|---|---|
| Trainer | `-aircraft trainer` | Original 1.50 m trainer |
| PT-60 EXP | `-aircraft pt60` or `-pt60` | Experimental trainer with the reported .90 and 12×8 prop |
| Cessna 172SP | `-aircraft cessna` | Experimental 1.66 m RC model with animated controls |
| Piper J-3 Cub | `-aircraft cub` | Yellow 1.80 m RC taildragger |
| Swift Sport | `-aircraft swift` | Shorter 1.32 m wing, 1.5° dihedral, increased aileron throw |
| Meadow 186 | `-aircraft meadow` | Longer 1.86 m wing, 6° dihedral, reduced aileron throw |

The menu rotates the selected aircraft, including floats at Cedar Lake.
Both Pine Ridge previews and the winter, lake and slope previews use native Windows simulator captures.
Panorama previews use a cropped view of the selected scenery.
Previews load on first selection and are reused while browsing.

Swift and Meadow are original variations on the trainer airframe.
Swift has a low, swept wing and lower canopy. Meadow has a narrower
cabin and a strut-braced high wing. These visual details do not change
the aerodynamic calculations.
The Cub has a black left wing stripe. The other aircraft have a yellow left wingtip marking. The menu opens on
Pine Ridge HD. Panorama choices depend on the installed scenery ZIPs.

**Runway** starts paused. Lower throttle and press **Space** to fly.
**Airborne** starts in level flight. **Circuit** automates the takeoff,
circuit and landing until **T** hands control to your controller.
Pick the controller on the **Controller** row, see below. A USB
controller always begins paused.

Explicit aircraft, field, USB, demo, control check or circuit options
skip the menu unless you include `-menu`. Use `-menu=false` for a direct
default flight.

## Built-in 3D airfields

Choose Airfield in the menu. All three locations work without panorama ZIPs.
They use Kaiju’s HD lighting, including the Sun row and optional `-clouds`,
`-photo-lighting` and `-mist`. The `-hd` switch sets the window resolution.

### Window size and full screen

On Windows GoFly opens at three quarters of the desktop width, at 16:9 and
at least 1280x720. `-hd` opens at exactly 1920x1080, which suits captures.
On Linux and macOS it opens at 1280x720. Press **F11**, or start with
`-fullscreen`, for a borderless window that covers the monitor at its own
resolution. F11 again returns to the previous window size.

The HUD, wind panel, locator and menus follow the desktop scale setting,
such as 150% or 200% on many laptops, but never grow larger than the window
allows. Frame rate falls roughly in step with the number of pixels. On an
integrated AMD Radeon 860M, Frost Valley with every effect on runs at about
80 frames/s in a 1900x1068 window and about 41 frames/s full screen at
2560x1600. Use a window if full screen is not smooth enough.

| Airfield | Field ID | Flying conditions |
|---|---|---|
| [Pine Ridge HD](#pine-ridge-hd) | `ridge-hd` | Paved strip, club buildings and an automatic tour |
| Frost Valley | `winter` | 120 × 10 m packed-snow strip with orange edge poles, hangar, parking and pit area |
| Cedar Lake | `lake` | Twin floats, dock, a buoy-marked water lane and a lakeside hangar, parking and picnic area |

### Frost Valley

![Frost Valley](../desktop/kaiju/previews/winter.jpg)

```sh
./desktop/run-kaiju.sh -windows -hd -field winter -pt60 -circuit -sun morning -aa -clouds -photo-lighting -fps 60
```

Packed snow offers less lateral grip and lower rolling resistance than
grass. Leave more room to slow down. Use **G** for a paused manual start.

### Cedar Lake

![Cedar Lake](../desktop/kaiju/previews/lake.jpg)

```sh
./desktop/run-kaiju.sh -windows -hd -field lake -sun morning -aa -clouds -photo-lighting -fps 60
```

The direct launch defaults to the Cub on the water. Press **Space**, then
hold **E** to increase power. Use **J / L** for water steering. Keep the
wings level as the floats rise onto the step. **P** sets up an approach,
**G** returns to the water and `-circuit` flies a complete demonstration.
All six aircraft can use floats. The shoreline and dock are obstacles.

Press **C** for an elevated rear view of both wakes. See the Windows
[takeoff](cedar-lake-takeoff.png) and [touchdown](cedar-lake-touchdown.png) captures. Try an automatic
water takeoff and splashdown with the following command.

```sh
./desktop/run-kaiju.sh -windows -hd -field lake -aircraft cub -circuit -rear -sun morning -aa -clouds -photo-lighting -fps 60
```

Kaiju’s ocean material supplies waves, ripples and sun glints. GoFly
samples terrain height along 512 bearings from the pilot to approximate
the reflected skyline. Ripple normals break up the reflection. The effect
uses the lakebed depth to lighten shallows and darkens the water beneath
the dock. Aircraft and trees are outside this reflection model. Each wet pontoon leaves its own foam trail and spreading crest.
Spray responds to speed, touchdown velocity and wind. Old wakes remain
on the water for up to four seconds after liftoff.

Four contact points model displacement, speed-dependent planing lift,
damping, drag and water rudders. The floats also add aerodynamic drag.
They use the same dimensions across aircraft and retain the aircraft’s
original mass and inertia. Water contact uses mean lake level. The small
animated waves are visual. Coefficients are provisional.

### Mountains, haze and facilities

Frost Valley and Cedar Lake surround the field with ridged fractal
mountains: sharp crests, spurs and valleys at several scales, with some
summits standing clear of the range. The same heights drive rendering,
tree placement and terrain collision.

Rock faces show layered bedding and dark water streaks. At Cedar Lake the
lower slopes carry dark forest up to a ragged tree line, and the water
reflects forest, rock and snow in the mirrored range.

All three fields use a low layer of blue-grey haze for aerial
perspective. Distant ridges fade toward the sky while the sky overhead
stays clear. It is one of Kaiju's atmosphere fog volumes, so it costs
almost nothing.

Behind the pilot stand, both fields have a steel hangar facing the strip
or the water, a parking lot with cars, picnic tables and service benches.
The hangar and cars are solid, like the Pine Ridge clubhouse. On sloping
ground they stand on level pads.

The cars are ten models from Comrade1280's
[Generic passenger car pack](validation/credits.txt) (CC BY 4.0): hatchback,
sedan, wagon, SUV, compact, pickup, minivan, off-road, coupe and sports car.
Frost Valley's lot holds the four-wheel drives, with snow settled on their
roofs and bonnets. The lots are surfaced like the Pine Ridge runway: the
same road photograph and aggregate grain with a normal map, painted bays,
polished wheel paths, oil drips, aisle tyre tracks and sealed cracks. In
winter, ploughed snow banks the edges over wet slush and salt stains.

To rebuild the embedded cars from the download, run
`python3 tools/bake_cars.py "$GOFLY_RC_ASSETS/generic_passenger_car_pack.zip"`
with Python 3, NumPy and Pillow. It checks the archive hash first.

![Snow-covered cars in the ploughed Frost Valley lot](frost-valley-parking.jpg)

![Frost Valley hangar, parking, service benches and picnic tables](frost-valley-facilities.jpg)

![Cedar Lake lakeside hangar, picnic area and parking](cedar-lake-facilities.jpg)

### Frame captures

`-shot file.png` saves one rendered frame and quits. Kaiju reads the frame
back from the GPU, so no screen capture is involved. `-shot-at` sets the
simulated second, default 6. `-shot-view` fixes the camera as eye and
target in metres, east, up, south.

```sh
./desktop/run-kaiju.sh -hd -field lake -aircraft cub -circuit -menu=false -shot lake.png -shot-at 3 -shot-view 15,16,-70,-15,1,5
```

## Desktop packages

Run these scripts from the repository root after preparing the Kaiju
runtime content with `./desktop/prepare-kaiju.sh`. The scripts include prepared shaders and omit local
Pine Ridge photographic maps. The original icon ZIP is not needed.

| Command | Output | Launch after extraction |
|---|---|---|
| `./desktop/build-windows.sh` | `bin/GoFly-windows-amd64.zip` | `GoFly/GoFly.exe` |
| `./desktop/build-mac.sh` | `bin/GoFly-mac-arm64.zip` | `GoFly/GoFly.app` or `GoFly/GoFly.command` |
| `./desktop/build-linux.sh` | `bin/GoFly-linux-amd64.tar.gz` | `GoFly/bin/gofly` |

Keep the extracted layout intact. All three binaries embed the window PNG,
startup art, sound and field previews. Kaiju reads its runtime files and
optional scenery maps from disk. The Windows executable also contains a
multi-size icon group. Go selects the matching `gofly_windows_*.syso` file
in `desktop/kaiju`. Regenerate these files when changing the ICO.

The unsigned Mac test build needs MoltenVK. Finder and the Dock use
`Contents/Resources/GoFly.icns` inside the app. The command launcher also
checks Homebrew for MoltenVK. Linux uses a freedesktop launcher and 16
hicolor PNG sizes. For desktop menu integration install the extracted
`bin` and `share` trees under the same prefix, such as `~/.local`, with its
`bin` directory on the desktop session's PATH.

## Kaiju / Vulkan

Under WSL, flight commands now launch the Windows x64 client by default.
Use `-linux` first for Linux rendering or `-windows` to select Windows explicitly.
Native Linux keeps the Linux default. Build-only commands are `-build` for
Linux and `-windows -build` for Windows. Use `-fps 120` for an optional cap.
Both clients use the same fixed-tick loop. For Kaiju,
use a Vulkan-capable desktop with a visible display. The launcher prepares
`bin/kaiju/game_content` automatically on the first run.
See the source setup below for a new checkout. Use these commands from the
gofly root, one at a time.

```sh
./desktop/run-kaiju.sh -build
./desktop/run-kaiju.sh -demo
./desktop/run-kaiju.sh -circuit
./desktop/run-kaiju.sh
./desktop/run-kaiju.sh -usb 0
```

The launcher uses Go 1.27.4 by default. Set `KAIJU_GO` to select another
compatible toolchain. Everything builds with cgo disabled, and no C
compiler, SDL or other native library is needed on any platform. Joysticks
are read in-process, see [Controller menu](#controller-menu). No network
server or controller output is used. Input loss or samples older than
200 ms pause flight. After reconnect, lower throttle and press Space.

The camera uses the current window aspect ratio to convert the horizontal
field of view displayed in the HUD to Kaiju's vertical angle. The field
and sky meet at the horizon. Z switches zoom, R resets, Space pauses and
Esc quits. The other keyboard controls are listed below. The Linux client
built locally and the Windows client cross-compiled. X11 window creation
was blocked in the sandbox. The image above comes from the headless
snapshot renderer described below.

## Controller menu

The main menu's **Controller** row picks Keyboard, a USB joystick or
transmitter. Use Left and Right to
switch. The list refreshes each time, so you can plug a device in while
the menu is open. Press **Enter** on the row to open Controller setup:

| Row | Left / Right |
|---|---|
| Controller | switch device |
| Calibration | press Enter, then hold each of the 12 prompted positions and press Enter |
| Roll, Pitch, Yaw trim | 1% steps up to ±25%, held even with centered sticks |
| Roll, Pitch, Yaw rate | dual rate, 20 to 100% of full throw |
| Expo | 0 to 90%, softer around center, full throw unchanged |
| Mix | Off, Aileron > Rudder, Rudder > Aileron, Throttle > Elevator |
| Mix amount | −100 to +100% of the source channel added to the target |

The bottom four rows are a live test of exactly what the aircraft will
receive: calibration, then rate and expo, then the mix, then trim. During
calibration they show raw axes A0 to A7 instead. Backspace resets the
selected row; on the Controller row it resets all tuning. Keyboard flight
uses trim, rates and mixes too.

With Keyboard selected, the Calibration row becomes **Keys**. Enter opens
the key page: pick an action, press Enter, then the new key (Esc cancels).
Arrow keys and others are allowed. Keys that already run a simulator
function (Space, Esc, Enter, F1, R, B, N, H, Z, C, V, X, M, T, P, G) are
refused. Choosing a key another action uses swaps the two. Backspace
restores one default, and the Defaults row restores all. Hold keys to
watch the live bars. Assignments save to `gofly/keyboard/keys.json`.
Esc returns to the main menu.

Changes save at once next to the calibration as `<profile>-tuning.json`.
The last controller you flew is selected next time. A USB device must be
calibrated before **Enter** will start a flight with it.

Windows reads joysticks through WinMM. Linux reads `/dev/input/js*`
directly, with no SDL, so your user needs read access (usually the
`input` group). macOS uses the IOKit HID Manager through Kaiju's
framework loader, so the release app needs neither SDL nor cgo. It lists
HID joysticks, gamepads and multi-axis controllers with at least four
analog axes, numbered X, Y, Z, Rx, Ry, Rz, then slider and dial. Put the
transmitter in USB joystick (HID) mode. Profiles live in `gofly/winmm`,
`gofly/js` and `gofly/hid` under the user config directory. Earlier
Windows `-calibrate` profiles still load.

## Windows transmitter setup

Connect the transmitter in joystick mode to Windows. Leave the device
attached to Windows when launching from WSL. Check the index first.
Replace 0 below with the listed index.

```sh
./desktop/run-kaiju.sh -list-usb
./desktop/run-kaiju.sh -usb 0 -calibrate
./desktop/run-kaiju.sh -usb 0 -monitor
./desktop/run-kaiju.sh -usb 0 -hd -field osage -pt60 -fps 120
```

Hold each prompted position and press Enter. Check the monitor for positive
right roll, pull and right rudder, with throttle going from 0 to 100%.
Press Ctrl+C to leave the monitor. Flight starts paused.

In USB flight, press **C** while paused to check the sticks from behind
the aircraft. The HUD shows percentages after controller trim, rates and
mixes. The surfaces also include the aircraft's level-flight pitch trim. Moving the throttle here only changes the readout.
Press **C** again to return to the pilot view.
Lower throttle fully and press Space. Test disconnect and reconnect while stationary.
A loss should pause the simulation until throttle is low and Space is pressed.

Windows uses [WinMM joystick axes](https://learn.microsoft.com/en-us/windows/win32/api/joystickapi/ns-joystickapi-joyinfoex)
and [device capabilities](https://learn.microsoft.com/en-us/windows/win32/api/joystickapi/ns-joystickapi-joycapsw).
It supports six axis slots and requires four independent channels.
If the list is empty, check joy.cpl. Profiles live in
`%APPDATA%/gofly/winmm`. The index and
reported device capabilities identify the profile. Identical devices may
share the same information, so verify the monitor after changing devices.
Recalibrate after changing the transmitter channel order or device slot.
On Linux and macOS the same `-list-usb`, `-calibrate` and `-monitor` flags
work, with indices from `-list-usb`.

## Flight practice

The pilot stands at the origin, eye height 1.65 m. The initial pass starts
26 m south, 22 m east and 3.4 m above the runway. The trainer flies north
at 12 m/s. The demo applies five seconds of M05 inputs then holds the trim
commands. Press R and Space to repeat the demo. Use `-circuit` for a separate
60-second takeoff, circuit and landing demonstration. Watch for touchdown
near 39 seconds. The aircraft remains on the field after rollout.

G and P leave script mode
and pause. Press Space with low throttle to begin. For takeoff, raise
power with E and pull gently with S near 11 m/s. The approach preset starts
90 m south at 4 m height, descending at 0.85 m/s. Use small inputs and
flare above the runway. A crash pauses the simulation. Rewind to retry or
select a new preset. Resetting or changing presets clears the history.

| Keys | Action |
|---|---|
| A / D | Roll left / right (defaults; see Controller menu to change) |
| W / S | Push / pull |
| J / L | Rudder left / right |
| Q / E | Decrease / increase throttle |
| Z | Toggle assisted zoom and fixed 45° horizontal field of view |
| Space | Pause or deliberately resume |
| G | Start on the runway with zero throttle |
| P | Start on final approach |
| H | Toggle half speed |
| B / N | Rewind 5 s / 1 s and pause, up to 30 s |
| T | Take over a script on the keyboard and pause |
| R | Reset airborne, or restart the active circuit on the runway, and pause |
| Esc | Back to the main menu (quits from the menu) |
| F11 | Full screen on or off, also in the menus |

The keyboard starts at trim power. On resume hold Q until the throttle
reads 5% or less, press Space, then restore power with E. Script playback
does not use a live throttle. Focus loss pauses the loop and discards lag.
HFOV is the actual horizontal viewing angle in degrees. HOR marks the
geometric horizon and stays at the screen edge when it is out of view.

To repeat a landing, rewind with B and press Space. To fly a different
ending from the circuit, rewind, press T and then Space. Keyboard power
starts at zero on takeover. In USB mode rewind directly while flying live.
Return throttle to 5% or lower before resuming. The first new tick discards
the old future and recorded commands blend into live inputs over 0.2 s.
The rolling history stays in memory for this session.

## Snapshot renderer

`desktop/` is a small pure-Go software renderer that writes one 1280x720
PNG of the shared physics, with no window. It replaced the SDL2 prototype,
so it needs no cgo, and it is how the documentation views were produced.
Run it from `desktop/`:

```sh
go run . -snapshot /tmp/level.png
go run . -demo -tick 370 -snapshot /tmp/bank.png
go run . -circuit -tick 840 -snapshot /tmp/circuit.png
```

`-tick` advances the scripted demo or circuit (0 to 15000 at 250 Hz)
before drawing. `-pt60`, `-damping` and `-stiffness` match the flight
client. `go test ./...` in `desktop/` checks the renderer and frame-rate
independence of the loop.

For physical acceptance with a transmitter verify all four channels,
profile reload after restart, unplug/replug and rejection of high-throttle
resume. Check zoom, orientation, shadow, focus pause and live latency
with a visible window. These checks are pending.

## Kaiju evaluation

Pinned source review at [1d92bd9](https://github.com/KaijuEngine/kaiju/tree/1d92bd99a61bb5810b5d34449f205ea2ccf2744f).
The [module](https://github.com/KaijuEngine/kaiju/blob/1d92bd99a61bb5810b5d34449f205ea2ccf2744f/src/go.mod)
requires Go 1.27.0. The [licence](https://github.com/KaijuEngine/kaiju/blob/1d92bd99a61bb5810b5d34449f205ea2ccf2744f/LICENSE)
is MIT. The [desktop guide](https://github.com/KaijuEngine/kaiju/blob/1d92bd99a61bb5810b5d34449f205ea2ccf2744f/docs/getting_started/start_without_editor.md)
uses a non-editor build from src with cgo disabled. A Vulkan driver is
required at runtime. The [entry point](https://github.com/KaijuEngine/kaiju/blob/1d92bd99a61bb5810b5d34449f205ea2ccf2744f/src/main.test.go)
launches through Game.Launch, creates entities and meshes via host
services and registers per-frame callbacks on host.Updater. The stock
scene includes an arena and hurdles at this revision. The [gofly adapter](../desktop/kaiju/main.go) registers its frame
callback and applies a body-to-world rotation to a hierarchy of primitive
meshes. Go resolves Kaiju through the versioned replacement in
`desktop/kaiju/go.mod`. The upstream module declares `kaijuengine.com` in
the GitHub repository’s `src` subdirectory. No local engine clone is required.
`go.sum` verifies its source and runtime content. The upstream notices live
outside that module. Refresh `desktop/third_party/kaiju` from the same
upstream revision whenever updating the engine.

Install glslang-tools for shader compilation. To prepare content before
running the desktop tests or after updating Kaiju, run from the repository root.

```sh
./desktop/prepare-kaiju.sh
```

Then use
`./desktop/run-kaiju.sh -demo` for the simulator. The small `bin/go.mod`
keeps upstream example programs out of the root test suite.

To verify the adapter independently of X11 and Vulkan, run from the root.

```sh
(cd desktop/kaiju && GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test -count=1 -v ./...)
```

## Experimental PT-60

Add `-pt60` to the flight or snapshot command. With a calibrated device
use `./desktop/run-kaiju.sh -usb 0 -pt60` for the first joystick.
See the [reference card](validation/pt60.md) for model limitations.

## Native 360° photography

See the [capture and contribution guide](../airfields/README.md) for direct
JPEG flights, calibration, menu previews and publishing.

## Panorama practice in Kaiju

Watch the PT-60 fly itself first. Use the second command to fly by keyboard
or the third for a previously calibrated transmitter.

```sh
./desktop/run-kaiju.sh -hd -field osage -pt60 -circuit
./desktop/run-kaiju.sh -hd -field osage -pt60
./desktop/run-kaiju.sh -usb 0 -hd -field osage -pt60
```

The launcher checks Downloads/rc-assets in the Linux home directory and
then in Windows profiles under /mnt/c/Users. Set GOFLY_RC_ASSETS or pass
`-assets /absolute/path/to/rc-assets` to choose a directory. Leave the
original ZIPs intact. No download or extraction is needed.

| Field | Local archive | Side images |
|---|---|---|
| osage | Osage_Park_Winter_HD.zip | 4096 × 1024 |
| oaxaca | Oaxaca_HD.zip | 4096 × 1024 |
| cabo | Cabo_HD.zip | 4096 × 1024 |
| primavera | Primavera_HD.zip | 4096 × 1024 |

Omit `-field` for Pine Ridge HD. The `-hd` flag requests a
1920 × 1080 window. Both trainers have shaped wings and a tapered fuselage.
Omit `-pt60` to try the lighter synthetic trainer. Press Z to compare fixed
and assisted zoom, and T to take control during an automated flight.

These local panoramas use a fixed pilot viewpoint and the simulator's
existing runway and grass contact model. Use the rendered runway markings
as landing references. Photographed features have no depth, surveyed
alignment, terrain or collision geometry. Horizon alignment, visual seams and colour still need a live check. Reuse terms remain
unconfirmed, so the scenery files stay outside the repository.

## Checking panorama motion

Run the same automated pass twice from WSL, closing the first window
before starting the next. The second command uses WSL interoperability
to start a native Windows x64 process. It requires Windows Vulkan support.
Use keyboard or circuit mode for this comparison.

```sh
./desktop/run-kaiju.sh -linux -hd -field osage -pt60 -circuit -stats
./desktop/run-kaiju.sh -windows -hd -field osage -pt60 -circuit -stats
```

Compare the first flyby at the same simulation time. Ignore startup and
window resizing. Every five seconds the terminal reports elapsed time
between Kaiju updates. At 60 Hz the display interval is about 16.7 ms.
The 99th percentile (p99) highlights occasional slow updates. This
measurement ends before display presentation, so steady intervals alone
cannot rule out compositor or display problems.

Change one setting per repeat. Use Z or start with `-fixed-fov` to isolate
zoom, omit `-hd` for 720p, or try `-fps 60` for an optional update cap on
a 60 Hz display. The cap is independent of the 250 Hz physics loop.
Use `./desktop/run-kaiju.sh -windows -build` to cross-compile only.

## Aircraft detail and edge smoothing

```sh
./desktop/run-kaiju.sh -hd -field osage -pt60 -circuit -aa -stats
```

Press **V** for a closer tracking view of the aircraft. Press V again to
return to the previous zoom mode. Z exits detail view and toggles normal
zoom. H slows the flight to half speed. Watch the first turn for aileron
movement or use the manual controls after taking over with T.

Both Kaiju trainers animate their ailerons, rudder and elevator from
interpolated servo angles. The shadow follows the same hinges. A right
roll raises the right aileron, with less down travel on the PT-60's left
aileron. The blade tips blend into a translucent disc as the motor spins
up. On the PT-60 the audio, propeller and thrust model share the same estimated RPM. The
runway uses one filtered texture with fractional coverage at paint edges.

The optional `-aa` flag applies contrast-based smoothing to diagonal edges
in the scene before the HUD. Compare with the same command without `-aa`
to check distant aircraft clarity and update times. The launcher builds
`bin/gofly-aa.spv` from the pinned engine's combine pass plus
`desktop/kaiju/edges.glsl`. It checks PATH and
`$HOME/.local/glslang/bin/glslangValidator`. Set `GLSLANG_VALIDATOR` for
another compiler location. Keep the shader beside the executable when
running directly. The stock Kaiju content is unchanged. The default
renderer requires no shader compiler for these additions.

All three custom variants (`-aa`, `-clouds`, or both) skip the editor’s
5×5 selection outline scan. GoFly never sets the editor selection flag.
The centre position sample remains available for lighting and sky coverage.
The client reflects the compiled shader stages and
checks the resulting layout against Kaiju's combine pipeline before loading
the replacement. If this check fails, the client reports the error and
uses the stock shader. Omit both flags to skip the optional build and override.
If a blank window recurs, capture the first startup errors before repeated
draw errors with `./desktop/run-kaiju.sh -hd -field osage -pt60 -circuit -aa 2>&1 | head -n 30`.

## Seeing the control surfaces

Run a 15-second repeating visual check with the aircraft parked.

```sh
./desktop/run-kaiju.sh -hd -pt60 -check-controls
```

The yellow surfaces sweep through their modelled limits, one control at
a time. The camera starts behind the wings for the ailerons, then moves
closer for the elevator and rudder. Space pauses the sweep, R restarts it
and Esc exits. This is a visual demonstration with the motor stopped.
It does not test the transmitter or change flight behaviour.

For normal flight, press **C** to toggle an aircraft-relative rear view
with live surface angles in degrees. Start there with the following command.

```sh
./desktop/run-kaiju.sh -hd -pt60 -circuit -rear
```

The readout shows trailing-edge directions as seen from behind the aircraft.
Press H for half speed. V and Z return to the fixed pilot location.
Panoramas assume a fixed viewpoint, so use the plain field
when inspecting controls from behind. The rear camera is a diagnostic view.

## Engine sound and smoke

```sh
./desktop/run-kaiju.sh -hd -field osage -pt60 -circuit -smoke -aa -fps 60
```

Press **X** to start or stop white display smoke. The switch works during
the circuit and in manual or USB flight. Without `-smoke`, it starts off.
Existing smoke drifts and fades over four simulation seconds. Pause freezes
it. Rewind and reset clear the particles. Smoke has no aerodynamic effect.
Crashes stop the engine and emit a separate short burst of dust and sparks.
The effects use Kaiju's bundled smoke_dense and spark masks. Its flame
animation and campfire example remain unused.

Press **M** to mute or restore sound, or launch with `-mute`. The engine
uses a synthesized loop, stereo position, distance attenuation and Doppler
pitch from the pilot's viewpoint. The listener stays at the pilot stand in
rear view. The parked control demonstration is silent. Kaiju can fall back
to a silent backend if the platform has no supported audio device.
See the [PT-60 reference card](validation/pt60.md) for assumptions.

## Wind and flight settings

Try a light easterly crosswind in the automatic PT-60 circuit.

```sh
./desktop/run-kaiju.sh -hd -field osage -pt60 -circuit -weather light -wind-from 90 -smoke -aa -fps 60
```

Press **F1** to pause and open settings. Up and Down select a row.
Left and Right change its value immediately. Close with F1 or Escape.
For manual flight, lower the throttle before pressing Space to resume.
The wind rows are Weather (a preset or random), Wind from, Speed, Gusts,
Turbulence and Direction swing. The same menu controls smoke, sound,
automatic zoom and frame cap.
Wind changes carry over to the next flight started from the main menu.
The other settings apply to this session. Aircraft and scenery remain
launch options.

| Preset | Mean speed | Gust amplitude | Turbulence per axis | Direction swing |
|---|---:|---:|---:|---:|
| calm (default) | 0 | 0 | 0 | 0 |
| light | 1.5 | 0.375 | 0.09 | ±12° |
| moderate | 3 | 0.75 | 0.18 | ±18° |
| challenging | 5 | 1.25 | 0.30 | ±25° |
| random | 1 to 4 | up to 30% | up to 8% | ±10 to 25° |

Speeds are in m/s. The direction swings slowly either side of its mean
over tens of seconds, as real wind does. `random` rolls a new direction,
strength and gustiness for every flight; F1 shows what it picked.
Override individual values with `-wind`, `-gust`, `-turbulence` and
`-veer` (degrees). Wind direction is where it comes **from**.
The runway starts facing north. Use 0 for a headwind, 90 for wind
from the right, 180 for a tailwind and 270 for wind from the left.
The HUD shows airspeed (AIR) and ground speed (GND). The wind panel at the
top right shows the current speed and source bearing, with an arrow
pointing downwind relative to your view: up means the wind blows away
from you, left means it blows from right to left across the view. The
orange and white windsock beyond the runway points downwind as well.

When the aircraft is more than 100 m away, an orange marker above it
shows its distance. If it leaves the view, an orange arrow on the screen
edge points the way to turn, with the distance beside it.

![Wind panel and the edge locator pointing to the aircraft](hud-wind-locator.jpg)
Press Z for a wider view during a pass. Smoke and impact dust drift in
the same air. The mast is a visual marker without collision geometry.

This is a uniform practice wind with repeatable time-varying gusts and
three-axis turbulence. It does not model terrain, thermal lift or wind
shear. Rewind restores the weather that produced the selected flight state.
The automatic pilot can lose control in stronger crosswinds. Start with
light wind for a demonstration. The manual flight controls remain available
with all presets.

## Cessna 172SP RC

```sh
./desktop/run-kaiju.sh -hd -menu -aircraft cessna -field osage -circuit -aa -fps 60
```

The Cessna uses [NLM’s CC BY 4.0 exterior](validation/credits.txt).
The simulator embeds the converted mesh. The ZIP is only needed to rebuild
the asset. From the repository root with Python 3, NumPy and Pillow installed,
run `python3 tools/bake_cessna.py "$GOFLY_RC_ASSETS/free_cessna_172sp.zip"`.
The converter checks the archive hash before reading its fixed set of files.

The experimental RC profile assumes 1.82 kg, a 1.66 m span and 15 N
static thrust. It uses the simulator’s common tricycle gear, trainer
aerodynamics and control setup. Flaps remain fixed. The automated circuit
checks basic handling and landing. Independent flight measurements are pending.

## Piper J-3 Cub RC

```sh
./desktop/run-kaiju.sh -hd -menu -aircraft cub -field osage -aa -fps 60
```

Choose **Runway** for a manual start or **Circuit** to watch a takeoff
and landing. The Cub rests nose high. Use rudder to steer on the ground.
The tailwheel unloads as the tail rises, so directional control then
depends on the rudder and the forces at the main wheels.

The 1.80 m span, 1.72 kg mass and 13 N static thrust are experimental
RC assumptions. The procedural covered airframe uses the proportions of
[Matheus Camacho’s framework model](validation/credits.txt). The gear
uses two 104 mm main tyres ahead of the CG and a 36 mm steerable
tailwheel. The tailwheel follows the rudder directly without caster slack.

## Pine Ridge terrain

Pine Ridge HD needs no scenery ZIP or running editor. Its 1.92 km
square terrain has a level centre with a 120 m runway,
a clubhouse to the southwest and pine stands on the surrounding hills.
Normal tyre contact applies on level ground. Contact with rising terrain,
the clubhouse, shade structures, portable toilet or trees, and leaving the square trigger a crash. Use **B** to
rewind or **R** to restart. The obstacle tests use approximate envelopes
around the aircraft centre. Hill contact checks the wheel patches.

### Regenerating the terrain

The editor's headless MCP server runs `tools/ridge.lua` in a temporary
project. Kaiju's Box3D height field and GoFly's collision checks share
the resulting 193 × 193 elevation samples. The renderer places the
grass slightly below the runway to separate the surfaces.

Only this optional upstream editor workflow needs a separate engine
checkout. On Linux or WSL with Python 3 and Go installed, use a separate
directory for the editor source.

```sh
git clone https://github.com/KaijuEngine/kaiju.git bin/kaiju-editor
git -C bin/kaiju-editor checkout --detach 1d92bd99a61bb5810b5d34449f205ea2ccf2744f
(cd bin/kaiju-editor/src && GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go build -tags=debug,editor,filedrop,rawsrc -o ../../gofly-editor ./)
python3 tools/ridge.py
(cd desktop/kaiju && GOTOOLCHAIN=go1.27.4 CGO_ENABLED=0 go test -run PineRidge .)
```

Beyond 450 m, the generator folds the higher slopes into intersecting
ridges and cuts smaller saddles between peaks. Rendering and terrain
contact use the same elevations. [Compare the skyline from the pilot
station](pine-ridge-skyline.png).

The generator replaces `internal/field/ridge.u16`. Rebuild the game to
include any changes. No editor or engine source changes are needed.

## Pine Ridge HD

On Pine Ridge HD, **Circuit** (`-circuit`) takes off, turns left
and flies a wider back leg at an 11 m target height. Assisted zoom widens
and frames the aircraft above centre to show the clubhouse and horizon.
The pilot camera tracks the
aircraft through a full 360° sweep before the end of rollout. Use the
normal pilot view to see the whole panorama. Other fields keep the
right-hand circuit. The separate `-demo` flag runs the short flyby.

Select **Pine Ridge HD** in the main menu. The fourth row selects
**noon**, **morning** or **evening**.
The HD preview shows a flight in morning light regardless of the selected sun angle.

```sh
./desktop/run-kaiju.sh -hd -menu -field ridge-hd -pt60 -sun morning -circuit -weather light -aa -clouds -photo-lighting -fps 60
```

The HD field uses PBR materials, directional shadow maps and an atmospheric
sky. Clear air is the default. Add `-mist` for light fog starting 140 m
from the camera. By default the renderer uses Kaiju’s smaller performance sky probe
grid and skips screen-space ambient occlusion and contact shadows.
Use `-photo-lighting` for a denser 32³ skylight grid, screen-space
occlusion, short contact shadows and subtle bloom on bright highlights.
A cool haze softens distant ridges, and a darker turf palette reduces the
yellow cast in direct sun. Exposure stays fixed while tracking aircraft. These
extra passes cost GPU time. Omit the flag to compare frame times.
The sun stays at the selected angle. World HDR supplies indirect lighting
and reflections. The visible sky is procedural. Grass near the pilot
bends with the simulated wind at up to 30 updates per simulation second.
Both Ridge fields blend lowland grass into ochre soil and weathered grey
stone on high ground. Steep faces expose stone at lower elevations. The
transition follows local slope and elevation and is baked into vertex colours.
A 43 m asphalt taxiway joins the large-model bay to the runway through
the fence opening. The 4.6 m strip widens at both ends. The HD version
adds a yellow centreline and paired holding marks. Tyre behaviour follows
the existing field surface setting. The mown area has dry thatch and
weathered verges. The 14 × 8 m building has a covered porch
and a recessed workshop bay displaying a [3.6 m span Cub](parked-cub.png).
HD uses painted siding with overlapping courses, grime at the seams
and darker lower boards. The windows have smooth, opaque tinted panes
that reflect the environment. The close-up is a flat-shaded geometry preview. The parked model uses the
flyable Cub airframe with neutral controls and a stopped propeller. Three
four-post shades cover the two picnic tables and a mechanics’ bench.
A turquoise portable toilet stands beside the clubhouse.
[Preview the clubhouse and pit shelter](pine-ridge-club.png) in a
flat-shaded view.  Behind the pilot are a low rail fence,
three T-shaped mechanics’ benches with padded wing restraints and tail
channels, and two picnic tables with attached seats. The vintage 72 MHz
board shows channels 11–30. Red tags mark example occupied channels.
The board is static and independent of transmitter input. These details are
decorative and do not change obstacle or ground contact physics. The runway
has faded markings, rubber wear, cracks and narrow shoulders. Grass and
asphalt have colour, normal and roughness detail. These surface
changes are visual. Above 20 m, the mesh builder compares each height with
its surroundings at 10 and 30 m to shade recessed gullies, exposed spurs
and fractured stone. The elevation and collision grid stay unchanged.

GoFly generates six pine and two broadleaf silhouettes
in one atlas. Ground height and local variation group the broader crowns
on lower slopes. All 833 tree positions are shared with the original field.
Kaiju selects
two trimmed panels per tree below a projected bounding radius of 60 pixels.
At larger sizes it uses two more finely segmented panels. Each side keeps
a constant angle from base to tip to avoid corkscrew silhouettes during zoom.
The exposed stems use elongated bark grain and tapered, shaded bases. Kaiju draws them as static instances
with masked PBR, thin-sheet transmission and cutout shadows. Larger trees
also have individually culled solid trunks. If material or instance setup
fails, the HD field falls back to solid crowns and logs a warning.
Both Ridge fields use the same clubhouse and outdoor structures.
The clubhouse uses a solid pitched-roof collision envelope, including
the display bay. The shade roofs and posts leave open sides. The
portable toilet has a box-shaped collision envelope.

[Preview the pit furniture and sign artwork](pine-ridge-pits.png)
in a flat-shaded model view.

### Broken clouds

```sh
./desktop/run-kaiju.sh -hd -field ridge-hd -pt60 -circuit -sun morning -weather light -aa -clouds -fps 60 -stats
```

The optional `-clouds` flag adds a stationary layer to Kaiju’s atmospheric
sky in the combine pass. The camera and sunlight intersect the same
720 m cloud layer. Dense clouds dim the solar disc and cast broad patches
of cooler shade across the field. The shading approximates cloud shadows
by tinting the combined scene before fog. Flight weather is unchanged. The launcher compiles a local shader
variant with glslangValidator, with or without `-aa`. Omit `-clouds` for the
stock sky. For an uncapped comparison use `-fps 0 -gpu-profile` and compare
the combine pass with the same camera settings.

### Fixed-view temporal anti-aliasing

Try Kaiju’s native temporal AA on Pine Ridge HD with a fixed 45° pilot view.

```sh
./desktop/run-kaiju.sh -hd -field ridge-hd -pt60 -circuit -sun morning -weather light -fixed-fov -taa -fps 60 -stats
```

Use the same command with `-aa` in place of `-taa` to compare moving wing
edges and tree shimmer at the same zoom. If both flags are supplied,
`-aa` takes priority. Kaiju keys temporal history by projection, so GoFly
suspends temporal AA during assisted zoom, close-up and rear inspection.
It resumes once the fixed pilot view settles. The HUD shows the TAA
request. Actual execution depends on the device and render attachments.
Rewind and restart clear the accumulated image history.

### Road photograph and sky lighting

The asphalt, taxiway, parking lots and turf use photographic detail from
[Rural Asphalt Road](https://polyhaven.com/a/rural_asphalt_road) by
Alexander Scholten, a CC0 HDRI from Poly Haven. The road and verge tiles
and a 1K version of the HDR sky (1.5 MB), which lights and reflects the HD
fields, are embedded in GoFly (`desktop/kaiju/surface`), so every build has
them. To compare skies, `-sky-map bin/ridge-sky.hdr` loads the full 4K map
and `-sky-map off` uses procedural sky lighting.

To recreate everything from the matching download on Linux or WSL, use
Python with NumPy and the FreeImage 3 shared library. From the repository
root run the following with your own assets path.

```sh
python3 tools/ridge_assets.py "$GOFLY_RC_ASSETS"
```

The converter verifies the SHA-256 of `rural_asphalt_road_4k.exr`, writes
the full sky to `bin/ridge-sky.hdr` and the road and verge detail to
`bin/ridge-road.rgb` and `bin/ridge-grass.rgb`, and refreshes the embedded
1K sky and tiles. Local road and verge tiles in `bin/` take precedence.
The terminal reports whether Kaiju loaded the HDR map. If Kaiju cannot
initialise the HD material or lighting profile the simulator reports the
reason and uses the standard field.

### Comparing the two fields

Run these separately with the same window, weather, aircraft and camera.
Compare the five-second update interval reports after the first circuit.
The counters measure Kaiju updates, not display refreshes. A 60 Hz display
has about 16.7 ms per frame. Use `-fps 0` to remove GoFly’s update cap when measuring headroom.

With `-stats`, the startup line identifies the active Vulkan device and
window size. GPU timing measures completed rendering passes, excluding
CPU work and presentation. The CPU recording time covers drawing commands
only. The measurements can overlap. A GPU p95 near or above 16.7 ms
means some frames are close to or over the 60 Hz budget. Low GPU times
with long update intervals warrant checking CPU load and presentation
pacing. Devices without usable timestamp queries report an unavailable
interval.

Pine Ridge HD uses Kaiju’s `pbr_opaque.material` for solid field surfaces.
The runway and shoulders are submitted before the grass below them so
depth testing can reject covered fragments. The HD ground mesh is ordered
once at startup, with the apron first and hills in expanding rings around
the pilot to reduce overdraw on overlapping ridges. The aircraft retains its
original material and pine needles use masked PBR. Check for `pbr_opaque`
in the startup output when profiling.

The ground and fallback solid forest use Kaiju static instances with
`EnableRangeCulling`. Kaiju groups 128 consecutive triangles into a bounding
box. GoFly keeps 8×8 cells together so a box generally covers 8 m × 8 m on
the apron or 80 m × 80 m in the hills. The engine tests these boxes against
the camera frustum and merges adjacent visible index ranges for indirect
drawing. Devices without the required indirect draw features keep whole
meshes. The wind-driven grass remains dynamic. Pine crowns use their own
instance bounds and screen-size tiers.

With `-stats` or `-gpu-profile`, inspect the latest static geometry snapshot.
Range draws and clipped triangles show whether camera range culling is
active. Selected triangles include static foliage and exclude ordinary
drawings. These are snapshots taken at report time, independent of the
five-second timing aggregates. Repeat the same circuit with
`-field-ranges=false` to keep the same meshes, order and materials while
disabling range culling. This tests frustum rejection independently of
hardware depth testing. Current-frame Hi-Z requires at least 1,024 eligible
placements per group in the pinned engine. No Pine Ridge group qualifies.

All four HD fields pack roughness into the unused diffuse texture alpha
channel on opaque surfaces. The terrain shader varies rock colour and
relief in world coordinates, places snow on gentler slopes and shades damp
sand at the lake. It works independently of `-aa` and `-clouds`. The
simulator uses stock Kaiju materials if the custom shader is unavailable.
Repeat the same circuit with `-packed-ground=false` for the stock material
and separate roughness map. Compare opaque and total GPU times at the
same point on approach, especially around 40–45 seconds.

With `-taa`, each report gives the number of timed frames containing the
temporal pass, even when it falls outside the five slowest scopes. Its
median and p95 cover only frames where it ran. Camera transitions log the
requested state separately.

Each five-second interval lists up to five GPU scopes ranked by p95, the
share of timed frames above the 60 Hz budget, and shadow updates per frame.
Scopes overlap and can nest. For repeated names only the longest occurrence
per frame counts. Percentiles include only frames where the scope ran.

Use `-gpu-profile` for a diagnostic circuit. It enables `-stats` and requests
Vulkan pipeline counters before device creation. The four fragment invocation
counts include discarded fragments. Masked draws can include other objects
besides trees. These queries add overhead, so use plain `-stats` for speed
comparisons.

```sh
./desktop/run-kaiju.sh -hd -field ridge-hd -pt60 -circuit -weather light -aa -fps 60 -stats
```
