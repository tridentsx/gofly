# Open RC flight simulator
## Design brief and Codex implementation plan · v0.1

**First useful release** — Plug in an RC transmitter, calibrate four channels, take off from a grass strip, fly a circuit from a fixed pilot position, land, rewind the approach and try again. Everything runs offline. The aircraft is an original electric high-wing trainer. The pilot can inspect why it behaved as it did.

**Long-term goal** — A free, open-source alternative to RealFlight where clubs can share fields and builders can contribute aircraft with documented handling. Use original code, artwork, recordings, names and data with clear redistribution rights. RealFlight is a reference for the training experience.

## Start here in Codex

Copy this document to the repository root and give Codex this prompt.

> Read RC-Simulator-Codex-Brief.md and applicable repository instructions. Inspect the working tree, Go toolchain and existing tests. Implement M01 now, including working code, tests, sample output and the short physics explanation. Run the verification commands, fix failures and record results in docs/progress.md. Preserve unrelated work. Stop at the milestone boundary. Tell me what I can run, what the numbers mean, what remains unverified and which milestone comes next.

For subsequent sessions use this prompt.

> Read RC-Simulator-Codex-Brief.md and docs/progress.md. Verify the last completed milestone against the current checkout. Implement the next unfinished milestone and its acceptance tests. If hardware is unavailable, complete its automated checks, document the pending manual checks and continue independent work within that milestone. Do not claim a manual check passed without evidence. Update progress and give me a reproducible demonstration.

### Working agreement

- Use small, reviewable changes. Follow existing module paths and conventions. For a new local repository use module `example.com/rcsim` until a public path is chosen. Record the tested Go version. Do not publish anything.
- Add packages when needed. Keep the physics core pure Go, standard library first, with no graphics, device, wall-clock, file or network dependencies. Start with one module. Isolate the desktop client in a separate module if its dependencies interfere with headless builds.
- For each milestone record the commit or working-tree state, commands, results, test fixture version, assumptions, pending checks and next action. Distinguish calculated reference values, synthetic fixtures, measured data and pilot opinions.
- Teach as you build. Each new physics feature gets one short note in `docs/physics/` with a pilot observation, a diagram or worked example, units, the corresponding Go function and a failure symptom. Explain every tuning constant.
- Proposed defaults are MIT for original code and CC BY 4.0 for original shareable assets. Confirm ownership and licensing before release. Maintain a source and licence manifest for models, data, textures, sounds and dependencies. Keep unclear material out of distribution.

## Architecture

Use a standalone Go simulation and evaluate Kaiju as a replaceable Vulkan desktop client. The first rendered prototype uses simple shapes. Keep a headless executable as a permanent engineering tool.

| Boundary | Responsibility | Dependency rule |
|---|---|---|
| `cmd/rcsim` | Scenario runner, CSV export, replay verification | Calls the same simulation as the desktop app |
| `internal/sim` | State, forces, integration, servo dynamics, ground contact | Owns the fixed tick and all future-affecting state |
| `internal/aero` | Section forces, coefficient tables and diagnostics | Pure functions, no renderer types |
| `internal/aircraft` | Decode, validate and compile aircraft definitions | Converts external units once at load time |
| `internal/input` | Device profiles and normalized pilot commands | Hardware adapters stay outside the simulation |
| `internal/replay` | Tick inputs, checkpoints, seek and branch | Captures complete state, including random generator state |
| `desktop/` | Kaiju scene, camera, menus, sound and instruments | Reads immutable snapshots and submits pilot commands |

Prefer concrete Go types. A suggested seam is `Step(state *State, model *Model, input Controls, env Environment, dt float64)`. Keep model parameters immutable. Simulation time comes from integer ticks. Provide a separate force evaluation function so the lab and tests exercise the same calculations as flight.

### One simulation tick

1. Sample the latest calibrated controls for this tick. Apply configured rates, trims and servo travel limits once.
2. Evaluate local air velocities, aerodynamic forces, propulsion, gravity and wheel contact from a consistent state.
3. Sum forces and moments about the centre of gravity (CG). Integrate translation and rotation. Update auxiliary state once for the accepted step.
4. Record input, tick and diagnostics. Publish a snapshot. During replay, read the recorded commands instead of polling devices.

Start at 250 Hz (4 ms). Render independently by interpolating the previous and current positions and orientations. Use a bounded catch-up loop. If overloaded, report the lag and slow simulated time rather than taking a giant physics step. Pause on focus loss. Reset the accumulator on resume or rewind. Keep the first implementation single-threaded until profiling gives a reason to change it.

## Physics contract

All internal quantities use SI units, radians and float64. Use a local right-handed world frame with x north, y east and z down. Height above flat ground is −z. Body axes point forward, right and down. Positive body rates mean right wing down, nose up and nose right. Use a unit quaternion rotating body vectors into world coordinates. Specify component order in serialized data. Test the renderer conversion with coloured axes and a visibly asymmetric aircraft.

### Worked example for the first test

A model moving at 10 m/s through still air of density 1.2 kg/m³ has dynamic pressure of 60 Pa. A wing of area 0.30 m² with lift coefficient 0.60 and drag coefficient 0.04 produces **10.8 N of lift and 0.72 N of drag**. A 1.5 kg model weighs 14.709975 N at standard gravity. In level orientation with horizontal airflow and no vertical thrust, that lift is insufficient to hold altitude. Doubling airspeed at fixed coefficients multiplies both forces by four.

These are arithmetic fixtures. The trainer needs its own coefficients.

### Equations to implement and explain

```text
qbar       = 0.5 * density * speed²
lift       = qbar * area * CL
drag       = qbar * area * CD
vLocalBody = inverseRotate(q, velocityWorld - windWorld) + omegaBody × rBody
momentBody = rBody × forceBody + intrinsicMomentBody
aWorld     = rotate(q, sumNonGravityForcesBody) / mass + (0, 0, 9.80665)
omegaDot   = inverse(I) * (momentBody - omegaBody × (I * omegaBody))
qDot       = 0.5 * q ⊗ (0, omegaBody)     [Hamilton product, scalar first]
```

- Wind is the air mass velocity relative to the ground. The local velocity above is the section moving through air. The offset r runs from CG to the force application point. Add gravity exactly once.
- Transform local velocity into each section's axes including incidence, twist and dihedral. For a horizontal strip with span axis pointing right, remove the spanwise component, use `alpha = atan2(vDown, vForward)` and compute dynamic pressure from that projected speed. Drag opposes projected motion. Positive lift points along normalized span cross projected velocity. Mirror geometry without reversing lift. Rotate the fin frame explicitly.
- At negligible projected speed return zero aerodynamic force before normalization. A powered tail can still see local airflow. For positive forward propwash, air travels aft, increasing the tail's effective forward airspeed.
- Use coefficient tables indexed by angle, later by Reynolds number and control deflection. Reynolds number is density × speed × chord / dynamic viscosity. Document the supported range. Warn when using an explicit fallback outside it. Never extrapolate a linear lift slope indefinitely.
- Two-dimensional section data omits finite-wing effects. For an initial approximation use a documented finite-wing lift slope and add induced drag once per wing using wing CL² / (π × aspect ratio × efficiency). Distribute consistently across strips. Avoid adding it again to data that already includes it. Independent strips alone cannot predict accurate spins or stall progression.
- Use fixed-step midpoint integration for smooth rigid-body motion, evaluating loads again at the midpoint. Normalize rotations. Use a diagonal positive inertia tensor initially with body axes assumed principal. Treat contact stiffness and timestep convergence separately.

## Implementation milestones

Each milestone ends with a runnable demonstration and a recorded result. The numerical thresholds below are proposed engineering checks. Real-aircraft validation is a separate milestone.

### M01 · A virtual wind tunnel in the terminal

1. Inspect or initialize the Go module. Create `internal/aero`, `cmd/rcsim`, a README and progress log. Avoid graphics and external dependencies.
2. Implement dynamic pressure and scalar lift and drag. Reject nonfinite values, negative speed, negative density, nonpositive area and negative drag coefficient. Allow negative lift.
3. Add `go run ./cmd/rcsim tunnel -rho 1.2 -speed 10 -area 0.30 -cl 0.60 -cd 0.04`. Print named quantities with units. Add `-csv` for machine-readable output with a header. Send errors to stderr and exit nonzero.
4. Add table-driven tests, a CLI smoke test and a plain-English explanation of why doubling speed quadruples force.

**Pass** — Verify 60 Pa, 10.8 N and 0.72 N to absolute tolerance 1e-9. At 20 m/s expect 43.2 N and 2.88 N. Cover zero speed, negative lift, NaN and invalid parameters. Run the shared checks below. End the first session here.

### M02 · Motion without wings

1. Add vectors, rotation, rigid-body state, fixed ticks and a headless `drop` scenario. Test identity rotation and a positive 90° yaw mapping forward to east.
2. Integrate gravity, constant forces and torques. Export tick, time, position, velocity, quaternion and angular rates to CSV. Disable the ground in this scenario.

**Pass** — From rest after 500 ticks at 250 Hz, downward travel and speed are both numerically 19.6133 in metres and m/s respectively, within 1e-6. A 1 N upward force applied 1 m to the right produces −1 N·m roll torque. Check quaternion norm within 1e-9 over 60 s and compare principal-axis rotation with its analytic solution.

### M03 · Interactive aerodynamic laboratory

1. Add strictly ordered synthetic polar data and piecewise linear interpolation. Include negative angles, a lift peak and post-stall points. Define a bounded fallback and expose a range warning. Label every synthetic plot.
2. Add a `sweep` command and a small local browser lab using Go's embedded assets and a loopback HTTP server. Sliders adjust speed, incidence, wing area and mass. Send inputs to the Go model. Plot CL, CD, forces and weight with the current point highlighted.
3. Include a stall demonstration that increases angle at fixed speed and a separate speed sweep at fixed angle. Explain why high angle of attack matters even at high speed.

**Pass** — Exact table knots, midpoint interpolation, continuous boundaries, zero-speed handling and rejected malformed tables have tests. A selected lab point matches CLI output. Show declining lift beyond the synthetic peak without claiming a real trainer stalls at that angle.

### M04 · Hands-off glider and pitch control

1. Build a synthetic wing, horizontal tail and fuselage drag model. Restrict the existing body solver to longitudinal motion for this exercise. Include wing incidence, tail arm, elevator deflection and CG.
2. Add a bounded trim solver for steady glide at a chosen airspeed. Solve force balance along and normal to the flight path plus pitch moment. Report residuals and failure to converge.
3. Run a scripted elevator pulse, return to neutral and plot pitch, angle of attack, height and speed. Vary CG while preserving the geometry datum.

**Pass** — For the documented stable fixture, trim residual force is below 1% of weight and residual pitch moment below 1% of weight × mean chord. A small positive angle perturbation at fixed controls gives a restoring pitch moment. Pulling back initially pitches up. A physically impossible trim request fails clearly.

### M05 · Six-degree-of-freedom electric trainer

1. Release the longitudinal constraint. Add left and right wing strips, dihedral, fin, rudder, ailerons, servo lag and travel limits. Begin with six strips per half-wing and compare against twelve. Sum section areas to the actual planform area.
2. Create a versioned aircraft definition. Start with strict JSON using Go's standard library. Support a later YAML adapter if useful. Include mass, inertia, datum, CG, surface frames, chord, span, polar IDs, control hinges, deflection limits and thrust line. Keep visual transforms separate.
3. Add a bounded thrust curve versus throttle and airspeed, motor response delay and a switchable propwash approximation. Separate measured parameters from fitted ones. Add steady wind and a powered level-flight trim scenario.
4. Export per-component force and moment diagnostics. Include airspeed, groundspeed, angle of attack, sideslip, servo positions, normal load and any out-of-range flags.

**Pass** — Symmetric loads cancel roll and yaw to numerical precision in the symmetric fixture with prop effects off. Right stick gives positive initial roll, pull gives positive pitch and right rudder gives positive yaw. Adding the same velocity to wind and aircraft leaves aerodynamic loads unchanged. Compare 250 and 500 Hz over a smooth five-second scripted manoeuvre. Investigate differences above 0.1 m or 0.5° and document convergence before tuning.

### M06 · Kaiju proof of concept and transmitter

1. Verify current Kaiju build instructions, licence, Go compatibility and APIs against a pinned revision. Record the tested commit, OS, GPU and driver. Build a minimal scene first. Keep the core build independent.
2. Use a procedurally generated trainer with distinct upper and lower colours, runway markings and a horizon. Start already airborne in trim. Use a fixed pilot location, smooth tracking and selectable fixed or assisted zoom. Display the true field of view and provide a horizon reference.
3. Add a device abstraction with scripted, keyboard and USB joystick sources. Test whether the chosen backend exposes raw axes and switches. Provide channel discovery, centre and endpoints, reversal, deadband and a live monitor. Store profiles per device. Avoid applying transmitter expo or mixing twice.
4. Normalize roll, pitch and yaw to [−1, 1] and throttle to [0, 1]. Pause on disconnect and require deliberate resume with low throttle. Keep the interface input-only.

**Pass** — Replay identical tick inputs at simulated 30, 60 and 144 FPS and compare states at matching ticks. Check visually that nose, bank and shadow directions agree with the physics. With a physical transmitter verify all four channels, disconnection, reconnection and profile reload. Record pending hardware tests separately.

### M07 · Takeoff, landing and repeat practice

1. Add a flat field, tricycle gear contact points, compression, damping, rolling resistance, lateral tyre forces and nosewheel steering. Bound normal loads to prevent ground attraction. Substep contact if the timestep study requires it.
2. Add a reset position, airborne approach preset, pause, half-speed practice and simple crash detection. Keep structural damage out of scope.
3. Implement a rolling 30-second buffer with tick inputs, complete checkpoints every second, aircraft hash, tick rate, format version and wind seed. Restore a checkpoint and replay to the selected tick. On resume discard the abandoned future and smooth the return to live stick positions.

**Pass** — A stationary aircraft settles without growing oscillations. A throttle-off rollout loses energy on level ground. Demonstrate takeoff, circuit, approach, touchdown and reset. Seek to a tick twice and reproduce the state on the same binary and hardware. Verify a new control input creates a different future. This is the first privately flyable build.

### M08 · Validate handling with a familiar model

1. Pick a real trainer the pilot knows. Record wingspan, chord, mass, balance point, throws, propeller, motor, battery and radio settings. Use existing telemetry, video with known scale or published measurements where permitted. Record uncertainty and missing values.
2. Create a reference card with conditions, data source, observed range, simulation result and error for each manoeuvre. Use airspeed for aerodynamic comparisons. GPS groundspeed alone cannot establish stall airspeed in wind.
3. Tune in order from mass and dimensions to glide drag and trim, then propulsion, then control response. Reserve at least one manoeuvre or recording for validation. Save the old and new traces and configuration diff.
4. Ask experienced pilots to rate orientation, flare timing, power-off glide, stall onset, recovery and crosswind handling. Separate camera problems from physics problems by reviewing telemetry and fixed-camera replay.

| Observation | Check first | Independent comparison |
|---|---|---|
| Floats too far on approach | Ground effect, idle thrust, drag | Power-off glide from a known height |
| Rolls too quickly | Actual radio output, throws, inertia | Time through a measured bank change |
| Drops a wing too readily | Asymmetry, polar range, local flow | Repeat with mirrored inputs in calm air |
| Feels small or fast | Field of view, tracking, visual scale | Apparent wingspan at a measured distance |

**Pass** — Publish a comparison for at least three metrics including one held-out case. Set tolerances from measurement uncertainty before tuning. Mark unsupported manoeuvres and unmatched results openly. Without independent evidence, label the aircraft experimental. Regression tests alone establish consistency.

### M09 · Community airfields and public alpha

1. Add an original equirectangular 360° field photographed at pilot eye height. Calibrate horizon, runway heading and scale using surveyed reference points. Add a shadow receiver, depth masks and collision proxies for major obstacles. Keep the pilot at the capture point.
2. Add propeller audio tied to RPM, wind indicators, a basic settings screen and an offline package importer. Support versioned manifests and relative paths, reject path traversal and excessive archive sizes, and avoid executable content in community packages.
3. Ship the original trainer and field, calibration guide, known limitations, licence manifest and reproducible build instructions. Test a clean offline installation on Windows and Linux. Record frame-time percentiles, input latency method and hardware at 1080p before setting a 4K target.

**Pass** — A fresh user can install, calibrate, fly, rewind and import another valid package offline. Invalid packages leave the previous installation intact. Confirm scenery occlusion and contact against the same landmarks. Release only after the owner approves publication.

## Shared verification and diagnostics

Run from the core module root and repeat in each changed Go module. Format changed files only. Adapt commands to an existing repository and record deviations.

```sh
go version
go test -count=1 ./...
go vet ./...
go test -bench=. -benchmem ./...
```

Run `go test -race ./...` on supported CI hosts once concurrency is introduced. Add Windows and Linux headless test jobs. Keep GPU and physical-device smoke tests separate. Benchmark one simulated second and report allocations per step. Target zero steady-state allocations in force evaluation. Report the environment alongside measurements.

If a run diverges, preserve the earliest failing tick, model hash, seed, controls, state and individual component loads. Check units, axis signs, wind direction, radians, CG offsets and timestep before changing coefficients. Never silently replace nonfinite state with zero. Do not regenerate expected traces solely to make a failing test pass.

## Decisions to defer

- Additional sailplanes and aerobatic models follow the trainer. Validate high-angle and reversed flow before claiming credible hovering, spins or knife-edge behaviour.
- Add fully 3D terrain before free movement or FPV at photographic sites. Helicopters, VR, networking, online repositories and a visual model editor can wait until the flying loop is reliable.
- Consider JSBSim as a separate reference executable if a comparable aircraft model is available. Matching two uncalibrated models provides limited evidence. Keep the Go engine usable independently.
- If Kaiju cannot meet the camera, controller or deployment requirements, retain the headless core and recorded scenarios. Compare alternative clients with the same flights before switching.

## Technical references

- [Kaiju documentation](https://kaijuengine.com/) and [engine licence](https://github.com/KaijuEngine/kaiju/blob/master/LICENSE) for the desktop evaluation.
- [NASA Glenn on drag coefficients](https://www1.grc.nasa.gov/beginners-guide-to-aeronautics/drag-coefficient/) for reference area, flow similarity and induced drag.
- [University of Illinois airfoil data FAQ](https://m-selig.ae.illinois.edu/ads_faq.html) for low-speed model aircraft research. Airfoil coordinates describe shape. Polars describe aerodynamic performance. Check dataset permissions individually.
- [JSBSim reference manual](https://jsbsim-team.github.io/jsbsim-reference-manual/) for an independent flight dynamics architecture.
- [PicaSim repository and licensing notes](https://github.com/Rowlhouse/PicaSim) for background on an existing RC simulator. Its noncommercial terms and separate asset licences make it unsuitable as a default source of reusable project content.
