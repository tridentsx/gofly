# Why the trainer bounces

If the wheels touch down while the model is still descending, the tyres
and undercarriage compress. A spring stores energy and returns some of it
as the wheels unload. Damping removes energy during compression and
extension. The wing can also keep lifting the model during rollout.
A vertical drop isolates most of the tyre effect from forward flight.

## Three independent contact points

[Gear.Contact](../../internal/sim/gear.go) uses a flat field at z = 0
and the ground velocity of each wheel, including the effect of body
rotation. For compression x in metres and downward wheel speed v in m/s,
each main wheel supplies an upward force in newtons.

```text
N = clamp(k x + c v, 0, 120)    while x > 0
N = 0                          otherwise
```

With 10 mm compression and 0.5 m/s downward velocity the default main
wheel carries 1800 × 0.010 + 27 × 0.5 = 31.5 N. On rebound v is negative.
The lower bound keeps the ground from pulling on the wheel. A wheel
sticking to the surface during extension suggests a missing bound or
reversed damping sign.

The nosewheel sits 0.28 m ahead of the CG. Each main is 0.07 m aft and
0.19 m off centre. This 0.38 m track gives roll leverage. The lever arms
give a 20/40/40% load split on level ground, so the nose uses half the
main stiffness, damping and load limit. The unloaded 0.23 m height gives
the 0.17 m propeller tip clearance. The rendered wheel radius is 42 mm.

The combined stiffness of 4500 N/m gives about 3.27 mm static sag under
14.71 N. Default damping gives a vertical damping ratio of about 0.41
for 1.5 kg. These are synthetic choices for a visible, decaying rebound.
The 120 N main load cap bounds extreme impulses. The experiment accepts
500–10000 N/m and 0–150 N·s/m to cover soft, stiff and heavily damped
examples. It combines tyre and strut compliance in one element per wheel.
It does not simulate tyre pressure, rotating wheel inertia, individual
rubber compounds or structural damage.

## Try a drop

```sh
go run ./cmd/rcsim bounce -sink 1.6 -damping 27
go run ./cmd/rcsim bounce -sink 1.6 -damping 12 -csv > low-damping.csv
```

| Main damping (N·s/m) | Sink speed (m/s) | Rebound above initial contact (mm) |
|---:|---:|---:|
| 12 | 1.6 | 35.39 |
| 27 | 1.6 | 4.49 |
| 45 | 1.6 | 0.00 |
| 27 | 2.4 | 19.13 |

The two-second experiment starts at first contact. It samples at 250 Hz.
The displayed peak force is the largest sampled sum over all three wheels.
Ground calculations use four 1 ms midpoint steps per 4 ms tick below
0.85 m, enough clearance to include the airframe's furthest point.
The standard drop rebounded 4.196 mm with 4 ms steps, 4.419 mm at 2 ms,
4.488 mm at 1 ms and 4.513 mm at 0.25 ms. The 1 ms choice keeps this
error below 0.03 mm without changing the pilot input rate.

## Rollout and steering

Rolling resistance approaches 4.5% of wheel load. Side force approaches
65% to provide more grip across the tyre than along it. Smooth tanh
curves with speed scales 0.12 and 0.45 m/s reduce sign chatter near
rest. Both forces oppose patch motion. Nosewheel travel is 70% of
rudder deflection, giving 17.5° at full rudder. The entire flat field
uses one synthetic grass friction setting, including the marked strip.

Crash detection pauses for over 55 mm compression, wheel descent above
3.5 m/s at contact, or propeller, wingtip, tail or cabin contact. These
are demonstration thresholds for severe impacts and loss of clearance.
Rewind can recover a state before the impact.

## Circuit and practice

The [circuit controller](../../internal/pilot/circuit.go) supplies stick
commands through the same servos as the pilot. It uses full power for
five seconds, requests rotation above 9 m/s and targets 12 m/s at 8 m.
Two six-second half turns starting at 8 and 26 seconds create a downwind
leg east of the runway. A 0.68 rad bank limit keeps the turns moderate.
Course and bank feedback damp roll and yaw. Pitch and power feedback
compensate for climb and bank. Final follows a 7.5% descent towards the
point 45 m south, cuts power below 1.2 m and eases the flare below 0.35 m.
Controls release below 0.28 m for rollout. The numerical feedback gains
are scripted pilot settings tuned to this single calm-air fixture.

[Replay](../../internal/replay/buffer.go) keeps commands for 30 seconds
plus the partial second needed to reconstruct the oldest retained tick.
One-second checkpoints include position, velocity, quaternion, body rates,
actuator and motor state, tick, tick rate and crash status. The header
records format v1, aircraft SHA-256, gear settings and wind seed zero for
calm air. There is no random wind state. Restoration runs recorded inputs
from the preceding checkpoint. Live takeover blends over 50 ticks to
avoid a step change in command. Reproducibility is scoped to the same
binary and hardware.
