// Command desktop renders headless PNG snapshots of the shared physics with a
// small software renderer. It is pure Go: no window, SDL or cgo. Fly the
// simulator itself with the Kaiju client in desktop/kaiju.
package main

import (
	"flag"
	"fmt"
	"os"

	"example.com/rcsim/internal/input"
	"example.com/rcsim/internal/pilot"
	"example.com/rcsim/internal/sim"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	pt60 := flag.Bool("pt60", false, "experimental Great Planes PT-60 trainer profile")
	gear := sim.GrassGear()
	flag.Float64Var(&gear.Damping, "damping", gear.Damping, "main tyre and strut damping in N s/m")
	flag.Float64Var(&gear.Stiffness, "stiffness", gear.Stiffness, "main tyre and strut stiffness in N/m")
	shot := flag.String("snapshot", "", "save one frame as PNG (required)")
	at := flag.Int("tick", 0, "snapshot tick in the scripted flight (0-15000)")
	circuit := flag.Bool("circuit", false, "take off, fly a circuit and land")
	demo := flag.Bool("demo", false, "scripted five-second control sequence")
	flag.Parse()
	if *shot == "" {
		return fmt.Errorf("use -snapshot FILE.png; fly with ./desktop/run-kaiju.sh")
	}
	if *circuit && *demo {
		return fmt.Errorf("choose one flight mode")
	}
	if *at < 0 || *at > 15000 || (*at != 0 && !*demo && !*circuit) {
		return fmt.Errorf("use -tick 0..15000 with -demo or -circuit")
	}
	l, err := pilot.NewProfile(gear, *pt60)
	if err != nil {
		return err
	}
	mode := "KEYBOARD"
	var src pilot.Source = pilot.Script{Trim: l.Level.Command}
	if *circuit {
		l.Runway()
		src = pilot.Circuit{Loop: &l}
		mode = "CIRCUIT"
	}
	if *demo {
		mode = "SCRIPT"
	}
	for i := 0; i < *at; i++ {
		if err := l.Frame(1./sim.Hz, src); err != nil {
			return err
		}
	}
	s := newScreen()
	var c camera
	c.track(l.Now.Position, 0, true)
	s.field(c)
	s.plane(c, l.Now.State, l.Aircraft())
	s.hud(l, c, mode, true, false, src.Command(l.Now.Tick))
	return s.capture(*shot)
}

func (s screen) hud(l pilot.Loop, c camera, mode string, assist, paused bool, u input.Command) {
	const ink = 0x102837
	const ice = 0xe4f4fa
	s.box(0, 0, 1280, 58, ink)
	zoom := "FIXED"
	if assist {
		zoom = "ASSIST"
	}
	name := "GOFLY"
	if l.Aircraft().Source == "pt60-experimental-v1" {
		name = "PT60 EXP"
	}
	s.text(24, 20, 0x82ead3, fmt.Sprintf("%s %5.1fs", name, l.Now.Seconds()))
	if l.HalfSpeed {
		s.text(32, 74, ink, "0.5x")
	}
	s.text(302, 20, ice, fmt.Sprintf("%s   %5.1f M/S   ALT %5.1f M", mode, l.Now.Velocity.Length(), -l.Now.Position.Z))
	s.text(950, 20, 0xffce87, fmt.Sprintf("%s  HFOV %4.1f", zoom, c.fov))
	s.box(0, 660, 1280, 60, ink)
	s.text(22, 682, ice, fmt.Sprintf("THR %3.0f%%", 100*u.Throttle))
	s.box(172, 686, 118, 8, 0x456072)
	s.box(172, 686, int(118*u.Throttle), 8, 0xffbf63)
	help := "A/D ROLL  W/S PITCH  J/L YAW  Q/E POWER"
	if mode == "CIRCUIT" || mode == "SCRIPT" {
		help = "SCRIPTED FLIGHT    SPACE PAUSE/RESUME"
	}
	s.text(320, 682, ice, help)
	s.text(1012, 682, 0x82ead3, "Z ZOOM   R RESET")
	// Edge index stays visible even when the actual horizon is outside the view.
	y := int(max(85., min(630., 360-c.focal*c.fwd.Z/c.down.Z)))
	s.box(1200, y-12, 80, 26, ink)
	s.text(1216, y-8, ice, "HOR")
	if paused {
		msg := "PAUSED / LOW POWER + SPACE"
		if mode == "CIRCUIT" || mode == "SCRIPT" {
			msg = "PAUSED / SPACE"
		}
		if l.Now.Crashed {
			msg = "CRASH / B REWIND OR R RESET"
		}
		s.box(760, 88, 490, 46, ink)
		s.text(780, 104, 0xffca70, msg)
	} else if l.Lag {
		s.text(900, 100, ink, "SIM LAG")
	}
}
