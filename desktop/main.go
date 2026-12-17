package main

import (
	"example.com/rcsim/internal/pilot"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"example.com/rcsim/internal/input"
	"example.com/rcsim/internal/sim"
)

func main() {
	runtime.LockOSThread()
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
	usb := flag.Int("usb", -1, "SDL joystick index (0 for first)")
	shot := flag.String("snapshot", "", "save one frame as PNG and exit")
	at := flag.Int("tick", 0, "snapshot tick in the scripted flight (0-15000)")
	circuit := flag.Bool("circuit", false, "take off, fly a circuit and land")
	demo := flag.Bool("demo", false, "scripted five-second control sequence")
	pipe := flag.Bool("stream", false, "send calibrated USB commands on stdout")
	flag.Parse()
	if *pipe {
		return stream(*usb)
	}
	if *circuit && (*demo || *usb >= 0) {
		return fmt.Errorf("choose one flight mode")
	}
	if *at < 0 || *at > 15000 || (*at != 0 && (*shot == "" || !*demo && !*circuit)) {
		return fmt.Errorf("use -tick 0..15000 with -snapshot and -demo or -circuit")
	}
	l, err := pilot.NewProfile(gear, *pt60)
	if err != nil {
		return err
	}
	if *circuit {
		l.Runway()
	}
	s, err := openScreen()
	if err != nil {
		return err
	}
	defer s.close()
	var r radio
	defer r.close()
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	var c camera
	assist, focus, monitor := true, true, *usb >= 0
	gate := input.Gate{Paused: monitor}
	throttle := l.Level.Command.Throttle
	if *shot != "" && *usb < 0 {
		mode := "KEYBOARD"
		var src pilot.Source = pilot.Script{Trim: l.Level.Command}
		if *circuit {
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
		c.track(l.Now.Position, 0, assist)
		s.field(c)
		s.plane(c, l.Now.State, l.Aircraft())
		s.hud(l, c, mode, assist, false, src.Command(l.Now.Tick))
		return s.capture(*shot)
	}
	last := time.Now()
	for {
		now := time.Now()
		dt := now.Sub(last).Seconds()
		last = now
		resume := false
		if *usb >= 0 {
			connected := r.j != nil
			if !r.poll(*usb) {
				gate.Paused = true
				monitor = true
				r.calibrated = false
			} else if !connected {
				r.load(filepath.Join(dir, "gofly", "profiles"))
				gate.Paused = true
				monitor = true
			}
		}
		for k := event(); k != 0; k = event() {
			switch k {
			case -1, 27:
				return nil
			case -2:
				focus = false
				gate.Paused = true
			case -3:
				focus = true
			case 'z':
				assist = !assist
			case 'h':
				l.HalfSpeed = !l.HalfSpeed
			case 'b', 'n':
				seconds := uint64(5)
				if k == 'n' {
					seconds = 1
				}
				if err := l.Back(seconds); err != nil {
					return err
				}
				c = camera{}
				gate.Paused = true
			case 't':
				if *demo || *circuit {
					*demo = false
					*circuit = false
					throttle = 0
					gate.Paused = true
				}
			case 'g', 'p':
				*demo = false
				*circuit = false
				throttle = 0
				gate.Paused = true
				c = camera{}
				if k == 'g' {
					l.Runway()
				} else {
					l.Approach()
				}
			case 'r':
				if *circuit {
					l.Runway()
				} else {
					l.Reset()
				}
				c = camera{}
				gate.Paused = true
			case ' ':
				if gate.Paused {
					resume = true
				} else {
					gate.Paused = true
				}
			case 'm':
				if *usb >= 0 {
					monitor = !monitor
				}
			}
			if r.j != nil && monitor {
				var e error
				switch k {
				case 'c':
					r.calibrated = false
					r.step = 0
					r.message = ""
					gate.Paused = true
				case 13:
					e = r.capture()
				case '1', '2', '3', '4':
					if r.calibrated {
						ch := &r.profile[k-'1']
						ch.Reverse = !ch.Reverse
						e = r.save()
						gate.Paused = true
					}
				case '=', '-':
					if r.calibrated {
						for i := range r.profile {
							ch := &r.profile[i]
							ch.Deadband = max(0., min(.25, ch.Deadband+map[bool]float64{true: .01, false: -.01}[k == '=']))
						}
						e = r.save()
						gate.Paused = true
					}
				}
				if e != nil {
					r.message = e.Error()
				}
			}
		}
		var u input.Command
		ready := focus && !l.Now.Crashed
		mode := "KEYBOARD"
		if *usb >= 0 {
			mode = "USB"
			ready = ready && r.j != nil && r.calibrated
			if ready {
				u, err = r.profile.Read(r.axes)
				if err != nil {
					return err
				}
			}
		} else if *circuit {
			mode = "CIRCUIT"
			u = pilot.Circuit{Loop: &l}.Command(l.Now.Tick)
		} else if *demo {
			mode = "SCRIPT"
			u = pilot.Script{Trim: l.Level.Command}.Command(l.Now.Tick)
		} else {
			if focus {
				throttle = min(1., max(0., throttle+(key('e')-key('q'))*min(.05, dt)*.6))
			}
			u = input.Command{Roll: .4 * (key('d') - key('a')), Pitch: .4 * (key('s') - key('w')), Yaw: .45 * (key('l') - key('j')), Throttle: throttle}
		}
		var source pilot.Source = pilot.Live{Value: u, Trim: l.Level.Command.Pitch}
		check := u.Throttle
		if mode == "CIRCUIT" {
			source = pilot.Circuit{Loop: &l}
			check = 0
		} else if mode == "SCRIPT" {
			source = pilot.Script{Trim: l.Level.Command}
			check = 0
		}
		if gate.Allow(ready, resume, check) {
			if resume && mode == "USB" {
				monitor = false
			}
			if resume {
				dt = 0
			}
			if err := l.Frame(dt, source); err != nil {
				return err
			}
			if l.Now.Crashed {
				gate.Paused = true
			}
		} else {
			l.Pause()
		}
		state := l.Snapshot()
		c.track(state.Position, dt, assist)
		s.field(c)
		s.plane(c, state, l.Aircraft())
		s.hud(l, c, mode, assist, gate.Paused, u)
		if monitor {
			r.monitor(s, u)
		}
		if *shot != "" {
			return s.capture(*shot)
		}
		s.present()
		time.Sleep(time.Millisecond * 2)
	}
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
	if mode == "USB" {
		help = "M MONITOR    LOW POWER + SPACE RESUME"
	}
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
