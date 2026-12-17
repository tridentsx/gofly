# Milestone log

## M01 · Terminal wind tunnel · 2026-12-16

Completed locally in the working tree based on `8675dcd`. The starting
checkout had no Go module or tests. The new module uses the brief's
temporary path `example.com/rcsim`. No publication or push.

The [worked example](physics/tunnel.md) uses the design brief v0.1 arithmetic
fixture with constant density, area and coefficients. Both reference speeds
passed within 1e-9 absolute tolerance. Tests also cover zero speed or density,
negative lift, invalid ranges, nonfinite inputs, overflow and CLI output.

| Command | Local result |
|---|---|
| `go version` | go1.23.6 linux/amd64 |
| `go test -count=1 ./...` | Both packages passed |
| `go vet ./...` | Passed |
| `go test -bench=. -benchmem ./...` | AMD Ryzen AI 7 PRO 350, 6.526 ns per evaluation, 0 B and 0 allocations per evaluation |
| `go run ./cmd/rcsim tunnel -rho 1.2 -speed 10 -area 0.30 -cl 0.60 -cd 0.04` | 60 Pa, 10.8 N lift, 0.72 N drag |
| `go run ./cmd/rcsim tunnel -speed 20 -csv` | Header and one row, 240 Pa, 43.2 N lift (rounded), 2.88 N drag |
| Built CLI with `tunnel -speed -1` | Exit 1, diagnostic on stderr, empty stdout |
| `GOOS=windows GOARCH=amd64 go build -o /tmp/gofly-check.exe ./cmd/rcsim` | Cross-build passed |

The local Go build cache was set to `/tmp/gofly-cache`. Windows execution
and hosted Linux/Windows CI remain unverified. No concurrency or simulation
clock yet. Benchmark a simulated second once the tick loop exists.

### Sources and licensing

Original Go code and documentation use the supplied brief v0.1 example.
The only runtime dependency is the Go standard library (Go BSD licence).
CI uses actions/checkout v4 and actions/setup-go v5 (MIT). No aircraft
assets, measurements or pilot evaluations are included. Project ownership
and release licensing remain to be confirmed before distribution.

## M02 · Motion without wings · 2026-12-16

Completed in the local working tree on 8675dcd with M01 still uncommitted.
Rechecked M01 tests, vet and benchmarks before adding motion. No new
dependencies or assets. [Motion notes](physics/motion.md) describe the
calculated references and sign conventions.

Synthetic fixture v1 uses the brief's 1.5 kg example mass and unit principal
moments in kg·m² for the CLI drop. These choices do not affect free fall.
The solver tests use 2 kg to exercise force scaling and unequal principal
moments to exercise gyroscopic coupling. No measured aircraft data.
Forces and moments are held fixed in body axes per tick.

| Command | Result |
|---|---|
| `go version` | go1.23.6 linux/amd64 |
| `go run ./cmd/rcsim drop` | 500 ticks, 2 s, 19.6133 m down, 19.6133 m/s down |
| `go run ./cmd/rcsim drop -ticks 500 -csv` | Header plus 501 states, all columns checked against analytic motion by CLI test |
| `go test -count=1 ./...` | Three packages passed, including identity, yaw, −1 N·m roll, constant force, midpoint and gyroscopic checks |
| `go vet ./...` | Passed |
| `go test -bench=. -benchmem ./...` | AMD Ryzen AI 7 PRO 350, 33.905 µs per simulated second, 135.6 ns/step, zero allocations per step. Aero 5.671 ns per evaluation, zero allocations |
| `GOOS=windows GOARCH=amd64 go build -o /tmp/gofly-m02.exe ./cmd/rcsim` | Passed |

At 1 rad/s yaw over 15,000 ticks (60 s), quaternion norm stayed within
1e-9 of unity and forward-vector components within 3e-5 of analytic values.
The drop passed the 1e-6 position and speed limits. Windows execution and
hosted CI remain pending. No physical validation or ground contact.

## M03 · Interactive aerodynamic laboratory · 2026-12-16

Implemented locally on 8675dcd with M01–M03 uncommitted. M02 tests,
drop demo, vet and benchmarks passed again before implementation.
The [synthetic v1 polar](physics/polar.md) and embedded HTML, CSS and
JavaScript are original teaching materials. No external runtime dependencies.
Horizontal airflow, constant density and angle-only coefficients are assumed.

| Command | Result |
|---|---|
| `go version` | go1.23.6 linux/amd64 |
| `go test -count=1 ./...` | All packages passed, including knots, midpoint, continuity, malformed data, zero speed, endpoint warning and HTTP handler vs CLI |
| `go vet ./...` and `go test -race ./...` | Passed |
| `go test -bench=. -benchmem ./...` | AMD Ryzen AI 7 PRO 350, 5.158 ns per aero evaluation and 32.050 µs per simulated second (128.2 ns/step), both zero allocations |
| `GOOS=windows GOARCH=amd64 go build -o /tmp/gofly-m03.exe ./cmd/rcsim` | Passed |
| `go run ./cmd/rcsim sweep -speed 10` | Lift fell from 21.6 N at 12° to 13.5 N at 20° |
| `go run ./cmd/rcsim sweep -axis speed -angle 6 -area .4 -mass 2` | At 20 m/s, 76.8 N lift and 5.04 N drag. All 41 rows agreed with the handler's numeric outputs |

The sandbox denied a loopback socket and blocked Chromium startup.
A temporary Node harness with simulated DOM and canvas calls and recorded
Go handler responses checked both demo sequences and the range warning.
Live HTTP, rendering, actual browser controls, Windows execution and hosted
CI remain unverified. Run `go run ./cmd/rcsim lab` and follow the README
to check the highlighted points, labels and warnings in a browser.

## M04 · Hands-off glider and pitch control · 2026-12-16

Local working tree based on 8675dcd with M01–M04 uncommitted. Rechecked
M03 tests, vet and the 12° sweep point before implementation. Original
[synthetic glider v1](physics/glide.md) uses the M03 wing fixture. No
new runtime dependencies. The sample PNG was rendered from the CLI SVG
using rsvg-convert and inspected locally.

| Command | Observed result |
|---|---|
| `go version` | go1.23.6 linux/amd64 |
| `go run ./cmd/rcsim glide -trim` | 12 m/s, CG +0.020 m, descent 8.555°, elevator +5.719°. Along 1.28e−9 N, normal −8.51e−9 N, pitch 4.6e−11 N·m |
| `go run ./cmd/rcsim glide` | Pitch rose from −6.780° to −3.052° during the pull |
| `go run ./cmd/rcsim glide -cg -0.02` | Aft CG required +0.779° trim. Pitch rose from −6.976° to −2.256° |
| `go run ./cmd/rcsim glide -speed 2` | Failed clearly with no steady glide trim |
| `go test -count=1 ./...` | Passed, including nine speed/CG cases held for 5 s, pulse timing, CSV and SVG. A +1° perturbation produced −0.332908 N·m at fixed controls |
| `go vet ./...` and `go test -race ./...` | Passed |
| `go test -bench=. -benchmem ./...` | AMD Ryzen AI 7 PRO 350, glide 95.607 µs per simulated second (382.4 ns/step), drop 150.7 ns/step, scalar loads 5.736 ns. Zero allocations in all three |
| `GOOS=windows GOARCH=amd64 go build -o /tmp/gofly-m04.exe ./cmd/rcsim` | Passed |

Windows execution, hosted CI, the live M03 browser check and real aircraft
validation remain pending. The synthetic response is a calculated example.

## M05 · Electric trainer · 2026-12-16

Local working tree on 8675dcd with M01–M05 uncommitted. Rechecked M04
tests, vet and glide trim. Original [synthetic trainer v1](physics/trainer.md)
uses the M03 and M04 coefficient tables and standard library only.
No outside assets, real measurements, fitted data or pilot evaluations.

| Command | Result |
|---|---|
| `go version` | go1.23.6 linux/amd64 |
| `go run ./cmd/rcsim trainer` | 12 m/s trim at 1.817° alpha, 4.321° elevator and 33.99% throttle. Residuals 7.14e−15 N and 2.73e−16 N·m |
| `go run ./cmd/rcsim trainer -steady -east 3 -wash=false` | 60 m north, 15 m east, 50 m height after 5 s. Trim elevator 5.663°, throttle 32.85% |
| `go test -count=1 ./...` | Passed symmetry, area, all three control signs from powered trim, wind invariance, actuator limits, propwash, trim, strict JSON, CSV and regressions |
| `go vet ./...` and `go test -race ./...` | Passed |
| `go test -bench=. -benchmem ./...` | AMD Ryzen AI 7 PRO 350, 515.54 µs per simulated trainer second, 2062 ns per step, zero allocations. Glider 415.1 ns/step, drop 163.6 ns/step and scalar forces 5.417 ns/op |
| `GOOS=windows GOARCH=amd64 go build -o /tmp/gofly-m05.exe ./cmd/rcsim` | Passed |

Run `go test -count=1 -v -run TestConvergence ./internal/sim` to reproduce
the five-second comparison. Maximum errors across 1,250 matching times
use Euclidean position distance and shortest quaternion angle.

| Change from 250 Hz and six strips per half-wing | Position | Attitude |
|---|---:|---:|
| 500 Hz | 0.00000973 m | 0.00013882° |
| Twelve strips per half-wing | 0.01162166 m | 0.04727105° |

Both stay below 0.1 m and 0.5°. Retain 250 Hz and six strips. The initial
control test started with a nose-down moment and zero elevator. Testing
from balanced trim removes this bias while retaining servo delay.
Live M03 browser checks, Windows execution, hosted CI, graphics, transmitter
and physical flight validation remain pending.

## M06 · Pilot view and transmitter · 2026-12-16

**Partial.** Local working tree on 8675dcd with M01–M06 uncommitted.
Rechecked M05 tests and steady flight at 12 m/s. The synthetic v1 trainer
uses the same core. See [desktop instructions](desktop.md) and
[pilot view physics](physics/pilot.md).

WSL2 Linux 6.6.87.2-microsoft-standard-WSL2 amd64, Go 1.23.6 and SDL2
2.32.10 with SDL2_test. The dummy video driver and software renderer
produced the sample PNG. No GPU or driver was tested. This environment
has no /dev/dri, /dev/dxg or /dev/input. SDL and its test library come
from the system development package (zlib licence). The scene geometry,
colours, synthetic controls and pilot-view code are original.

Reviewed Kaiju 1d92bd99a61bb5810b5d34449f205ea2ccf2744f via the GitHub
connector. Verified the MIT licence, Go 1.27 requirement, non-editor
build instructions and host APIs against source. Go 1.27.4 is cached.
No engine checkout is available, the shell cannot access the dependency
proxy and Git remote access failed. The Kaiju smoke helper passed
`sh -n` only. The desktop prototype uses SDL2 as a fallback.

| Command | Result |
|---|---|
| `go version` | go1.23.6 linux/amd64 in both modules |
| `go test -count=1 ./...` and `go vet ./...` | Passed independently at root and in desktop |
| `go test -race ./...` at root | Passed |
| `go test -bench=. -benchmem ./...` | Passed in both modules. AMD Ryzen AI 7 PRO 350, trainer 547.605 µs per simulated second, 2190 ns per step and zero allocations. No desktop benchmark |
| `GOOS=windows GOARCH=amd64 go build -o /tmp/gofly-m06.exe ./cmd/rcsim` | Headless cross-build passed |
| `go test -count=1 -tags virtual -v ./...` in desktop | Exact flight states at all 1,250 ticks at 30/60/144 FPS. Passed lag cap, projection and profile reload tests. SDL virtual joystick exposed raw axis 4, button 5 and hat 0. Detach and reattach detected |
| `go test -race -tags virtual ./...` in desktop | Passed |
| SDL dummy snapshots at ticks 0, 370 and 840 | Inspected nose, bank, horizon, runway and projected shadow. Automated right-wing-down and ground-plane checks passed |

### M06 follow-up · Kaiju client · 2026-12-16

Local working tree on 8675dcd. The user supplied the pinned Kaiju
checkout and generated runtime content under bin/kaiju. Verified HEAD
1d92bd99a61bb5810b5d34449f205ea2ccf2744f. The earlier checkout blocker
is resolved. The local engine is unchanged. The Kaiju module uses the
MIT-licensed engine and reads its stock materials, shaders, texture
and UI resources from that local checkout. No third-party assets copied
into version control. Review individual runtime asset licences before
distribution.

The shared pilot loop drives both renderers. The new Kaiju client uses
primitive geometry, the fixed pilot camera, HUD, keyboard and script
input and a local pipe from the SDL profile reader. Linux WSL2 amd64
with Go 1.27.4 for Kaiju, Go 1.23.6 for core and SDL2. No accessible
GPU or physical transmitter. Vulkan driver unverified.

| Check | Result |
|---|---|
| `./desktop/run-kaiju.sh -build` with GOPROXY off | Linux amd64 build passed with cgo off |
| `./desktop/run-kaiju.sh -demo` | User confirmed the live demo ran successfully. The sandbox run stopped at X11 window creation |
| `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -o ../../bin/gofly-kaiju.exe .` in desktop/kaiju | Cross-build passed |
| `go test -count=1 ./...`, `go vet ./...`, `go test -race ./...` and `go test -bench=. -benchmem ./...` | Passed across core, SDL2 and Kaiju modules, enabling cgo for race checks. Trainer 1.558 ms per simulated second, 6234 ns per tick and zero allocations on AMD Ryzen AI 7 PRO 350 during concurrent builds |
| Kaiju tests | Required assets readable, three transformed axes agree at all 1,250 ticks, aspect conversion and radio loss checks pass |
| SDL2 regression checks | Virtual joystick race test passed, dummy PNG byte-identical to baseline. Reader without a device emitted a disconnected sample |

## M07 · Takeoff, landing and repeat practice · 2026-12-16

Implemented in the working tree on 8675dcd. Rechecked M06 core, SDL
virtual input and Kaiju adapter tests before changes. The user previously
confirmed the M06 flyby. The [M07 synthetic gear and circuit](physics/gear.md)
use trainer v1 in calm air with original code and no new dependencies.
The [touchdown frame](physics/touchdown.png) was generated locally using
SDL software rendering at tick 9800 and inspected. All observations below
are calculated values, without measured aircraft or pilot validation.

| Verification | Result |
|---|---|
| `go run ./cmd/rcsim circuit` | Airborne at 2.59 s, downwind at 20 s, final approach at 36 s, touchdown at 38.95 s and 10.89 m/s. Stopped inside runway at 53.20 m north and 23.50 m east, reset to tick zero |
| `go run ./cmd/rcsim circuit -csv` | 15,001 states through tick 15000, first landing load at 38.952 s |
| `go run ./cmd/rcsim bounce -sink 1.6` | 19.16 mm peak compression, 4.49 mm rebound. Reducing damping to 12 N·s/m produced 35.39 mm rebound |
| `go test -count=1 -v -run 'Gear|Bounce|ContactConvergence' ./internal/sim` | Passed settling, dissipative rollout, steering, unilateral load and bounce checks. 1 ms substeps moved the default rebound within 0.026 mm of the 0.25 ms reference |
| `go test -count=1 ./internal/pilot ./internal/replay` | Full circuit, half speed, crash, reset, 30 s history wrap, repeated exact seek through touchdown and smooth branch to a changed future passed |
| `go test -count=1 ./...`, `go vet ./...`, `go test -race ./...`, `go test -bench=. -benchmem ./...` | Passed in all three modules. Go 1.23.6 for core and SDL2, 1.27.4 for Kaiju. WSL2 Linux amd64, AMD Ryzen AI 7 PRO 350. One simulated ground second 3.096 ms, 12,386 ns/step, zero allocations |
| `go test -tags virtual -race ./...` in desktop | Passed |
| `./desktop/run-kaiju.sh -build` | Linux build passed. Kaiju and headless Windows amd64 cross-builds also passed |

The first scripted rollout ran beyond the marked strip. Moving the final
descent target 30 m earlier preserved the original tyre coefficients
and gave a full on-runway stop. Impact detection now checks substeps to
avoid missing a hard landing after the dampers have slowed the descent.

### Next

Live M07 window, keyboard and transmitter checks are pending, including
the physical reconnect checks from M06. The sandbox cannot access X11
or the transmitter. Windows runtime and the M03 live browser checks
remain unverified. M08 requires a familiar aircraft and independent
measurements or flight observations for validation.

## M08 in progress · PT-60

The [experimental trainer](validation/pt60.md) flies the automated circuit.
Three predictions, two traces and a configuration diff are recorded. Independent
measurements, uncertainty bounds, held-out comparison and pilot feedback are
outstanding. No real-world handling claim yet.

## Visual practice preview

Kaiju can display seven local panoramas, a 1080p window and contoured
trainer meshes during M08 evaluation. See [practice commands](desktop.md#panorama-practice-in-kaiju).
The field previews do not satisfy M09 survey, obstacle or release requirements.

## Windows flight testing

Pilot timing reports for the 1080p Osage PT-60 circuit showed 284–315
updates/s on Windows and 6–8 updates/s on WSL Linux. These are update
rates, not presented frame counts. At 250 Hz with 16 steps per update,
each update advances at most 64 ms, so the Linux run lost simulation time.
WSL launches Windows for flight by default. Native WinMM calibration,
monitoring and flight input require physical joystick verification.
The new flattened airframe shadow and wheel hubs await visual inspection.

## Kaiju visual controls

Both profiles now share servo angles between physics and visible controls.
The propeller uses an estimated visual speed. The runway markings use a
filtered texture. V provides close tracking and -aa enables an experimental
edge filter. Linux and Windows builds, shader compilation and headless
tests passed. Live visual comparison and Windows timing with AA remain open.

## AA startup correction

The original AA override paired a new fragment binary with the old
combine.shader metadata. Kaiju's readStage rejected the mismatched digest.
The override now regenerates the reflection metadata and verifies layout
compatibility. A headless comparison using Kaiju's loader reproduced the
rejection and accepted the corrected asset pair. Windows display retest pending.

## Glow power, sound and smoke

PT-60 trim and validation traces have been regenerated with provisional
idle thrust, prop drag and spool torque. The prior PT-60 trace is retained.
The automatic circuit landed and rolled to rest within the runway.
Kaiju's capture mixer and smoke lifetime tests passed. Windows speaker
output, particle appearance and live performance still require a flight check.

## Wind practice

Kaiju now supports four weather presets, configurable wind, gusts and
turbulence, a windsock and wind-driven smoke. F1 opens the paused settings
menu. Both light PT-60 crosswind circuits landed within the runway in
automated tests. The replay test covers weather changes inside a checkpoint
interval after buffer wrap. Stronger winds can defeat the automatic pilot.
Live Vulkan inspection and pilot validation remain pending.

## Pine Ridge workshop verification · 2026-12-17

The core, SDL desktop and Kaiju test suites passed, along with core
`go vet ./...`. The parked Cub test checks bay clearance, wingspan and
contact with the bench at all three wheels. Kaiju built for Linux and
Windows amd64 with Go 1.27.4 and CGO disabled. The AA, clouds and combined
shader variants compiled, including the packed ground shader.

Live inspection of the workshop and GPU timing remain open. This environment
had no hardware graphics device exposed under `/dev/dri`.

## Pine Ridge HD lighting · 2026-12-17

Native Windows Vulkan launched on a Radeon 860M at 1920 × 1080 with
morning light, HDR, AA, clouds, photo lighting and the PT-60 circuit.
One early interval measured 49.9 updates/s and 17.95 ms median GPU time
with a 60 Hz cap. This is a sample, not a full circuit benchmark.
Kaiju tests passed. Native Windows visual review is still open.

## Three additional 3D airfields · 2026-12-17

Frost Valley, Cedar Lake and Summit Pass share terrain samples between the
flight model and Kaiju. Native Windows simulator captures supply the new
field previews. The first slope trial drifted downwind and lost altitude.
Solving for idle glide trim and compensating for launch crosswind gave
the Meadow a 5.3 m climb in nine seconds at zero throttle in the default
3.5 m/s easterly. Replay reproduced the trial. All six float configurations
completed calm automatic lake circuits. The PT-60 snow circuit also passed.
These are simulation checks. Float coefficients, snow friction and ridge
lift still need comparison with real flight data.
