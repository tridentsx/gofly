# Motion without wings

A pilot sees a released model pick up downward speed. The drop scenario
isolates gravity by leaving out air, thrust and ground contact. Positive
world z points down. The starting point is the origin.

## Free fall

[sim.Step](../../internal/sim/motion.go) advances one 4 ms tick at the
brief's 250 Hz rate. It estimates motion at the halfway point, recalculates
acceleration there, then advances from the original state for the full
tick. This lets a rotating body's force change direction during a step.

Standard gravity g is 9.80665 m/s². From rest after 2 s, speed is
g × 2 s = 19.6133 m/s. Average speed is half the final speed, so travel
is 9.80665 m/s × 2 s = 19.6133 m. The numbers coincide only at this
nonzero time. Try 250 ticks for 4.903325 m and 9.80665 m/s.
Twice the expected travel suggests gravity was added twice.

## Attitude and torque

Body axes point forward, right and down. A positive 90° yaw turns a
north-facing nose east. Quaternion.Rotate maps body vectors to world
coordinates. Step normalizes the scalar-first quaternion at the midpoint
and end to keep rotations from distorting lengths.

A pilot sees the right wing rise under an upward force on that wing.
ForceAt computes offset × force. For a point 1 m right of the centre
of gravity, (0,1,0) m × (0,0,−1) N gives (−1,0,0) N·m. A right wing
that drops instead suggests a reversed cross product or vertical sign.

With roll inertia 2 kg·m² the acceleration is −0.5 rad/s². From rest,
two seconds gives −1 rad/s and −1 rad of roll. For simultaneous rotations,
evaluate subtracts angular velocity × angular momentum from torque before
dividing by the respective principal moments. The test uses distinct
moments (2,3,4) kg·m² to expose axis mix-ups.
