# Pilot view and input timing

During a pass the pilot sees a fast apparent turn across the runway
even in straight flight. At 12 m/s and 22 m lateral distance the peak
horizontal tracking rate is about 12 / 22 = 0.545 rad/s. A moving camera
would obscure that cue.

[Camera tracking](../../desktop/scene.go) smooths its target with a 65 ms
time constant, aiming up to 1.25 m below the model to keep runway context.
Assisted framing aims for a 13 m wide view at the target distance, bounded
between 7° and 48° to limit extreme zoom. Fixed mode uses 45°. The focal
length in pixels is half the 1280 pixel width divided by the tangent of
half the horizontal angle. Body vectors rotate into north-east-down
coordinates before projection. A positive roll should lower the right
wing. A mirrored bank suggests a reversed camera right vector. The
illustrative shadow projects along (0.32, 0.15, 1) onto z = 0, giving
a visible ground offset equivalent to an oblique light.

[The frame loop](../../internal/pilot/loop.go) accumulates 4 ms ticks. At
60 FPS one frame spans 4.167 ticks on average. It runs whole steps and
interpolates the two latest poses. The 16-step cap allows 64 ms of
catch-up before showing lag and slowing simulated time. It never
enlarges the physics step. Script commands use tick number only.

[Calibration](../../internal/input/input.go) scales each half of a stick
independently. A default 3% center deadband suppresses small neutral
jitter. Throttle uses a low-end deadband. Discovery requires at least
4096 raw counts of movement (about 6% of signed 16-bit travel) to reject
noise. The resume threshold is 5% normalized throttle. Keyboard travel is
40% for roll and pitch and 45% for yaw to soften digital steps. Power
changes by 60 percentage points per second with a 50 ms per-frame limit.
These are synthetic interface defaults awaiting pilot feedback.

## Kaiju coordinates

[The Kaiju client](../../desktop/kaiju/main.go) maps north to −Z, east to
+X and down to −Y. For example, a 90° right yaw must turn a northbound
nose towards +X. The quaternion vector part follows the same mapping
before conversion to the engine's Euler angles. The automated check
transforms all three basis vectors with Kaiju matrices at every scripted
tick. An inverted bank or pitch suggests an inconsistent axis mapping.

The USB reader sends one sample per 4 ms. A 200 ms freshness limit
allows transient scheduling delays while bounding stale control input
to 50 nominal ticks. Any reported device disconnect latches a pause
even if the device reconnects before the next rendered frame.
