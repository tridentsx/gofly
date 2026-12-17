package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
	"unsafe"

	"example.com/rcsim/internal/input"
	"golang.org/x/sys/windows"
)

var (
	winmm       = windows.NewLazySystemDLL("winmm.dll")
	getPosition = winmm.NewProc("joyGetPosEx")
	getCaps     = winmm.NewProc("joyGetDevCapsW")
	getCount    = winmm.NewProc("joyGetNumDevs")
)

// WinMM JOYCAPSW and JOYINFOEX use 32-bit integers even on Win64.
type joyCaps struct {
	manufacturer, product               uint16
	name                                [32]uint16
	limits                              [15]uint32
	flags, maxAxes, numAxes, maxButtons uint32
	registry                            [32]uint16
	driver                              [260]uint16
}
type joyInfo struct {
	size, flags          uint32
	positions            [6]uint32
	buttons, number, pov uint32
	reserved             [2]uint32
}

func capabilities(id int) (joyCaps, error) {
	var c joyCaps
	code, _, _ := getCaps.Call(uintptr(id), uintptr(unsafe.Pointer(&c)), unsafe.Sizeof(c))
	if code != 0 {
		return c, fmt.Errorf("Windows joystick %d unavailable (WinMM %d)", id, code)
	}
	return c, nil
}
func readStick(id int) (axes, error) {
	var info joyInfo
	info.size = uint32(unsafe.Sizeof(info))
	info.flags = 0x3f // X, Y, Z, R, U and V
	code, _, _ := getPosition.Call(uintptr(id), uintptr(unsafe.Pointer(&info)))
	var raw axes
	if code != 0 {
		return raw, fmt.Errorf("Windows joystick %d disconnected (WinMM %d)", id, code)
	}
	for i, v := range info.positions {
		raw[i] = int(min(v, 65535)) - 32768
	}
	return raw, nil
}

func (g *game) nativeRadio(id int, list, calibrate, monitor bool) error {
	count, _, _ := getCount.Call()
	if list {
		found := false
		for i := 0; i < int(count); i++ {
			c, err := capabilities(i)
			if err != nil {
				continue
			}
			raw, err := readStick(i)
			if err != nil {
				continue
			}
			fmt.Printf("%d  %s  (%d axes)  %v\n", i, windows.UTF16ToString(c.name[:]), c.numAxes, raw)
			found = true
		}
		if !found {
			return fmt.Errorf("no WinMM joysticks found. Check joy.cpl in Windows")
		}
		return nil
	}
	if id < 0 || id >= int(count) {
		return fmt.Errorf("invalid joystick index, try -list-usb")
	}
	c, err := capabilities(id)
	if err != nil {
		return err
	}
	if c.numAxes < 4 {
		return fmt.Errorf("need four independent axes, Windows reports %d", c.numAxes)
	}
	read := func() (axes, error) { return readStick(id) }
	if _, err = read(); err != nil {
		return err
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	identity := fmt.Sprintf("%d:%v", id, c)
	path := filepath.Join(dir, "gofly", "winmm", fmt.Sprintf("%x.json", sha256.Sum256([]byte(identity))))
	fmt.Printf("Joystick %d  %s\n", id, windows.UTF16ToString(c.name[:]))
	if calibrate {
		p, err := calibrateRadio(os.Stdin, os.Stdout, read)
		if err != nil {
			return err
		}
		data, err := json.MarshalIndent(p, "", "  ")
		if err != nil {
			return err
		}
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err = os.WriteFile(path, data, 0600); err != nil {
			return err
		}
		fmt.Println("Saved", path)
		return nil
	}
	var p input.Profile
	data, err := os.ReadFile(path)
	if err != nil || json.Unmarshal(data, &p) != nil || p.Validate(len(axes{})) != nil {
		return fmt.Errorf("first run ./desktop/run-kaiju.sh -usb %d -calibrate", id)
	}
	if monitor {
		fmt.Println("Move each stick to verify direction and throttle range. Ctrl+C to exit.")
		for {
			raw, err := read()
			if err != nil {
				return err
			}
			u, err := p.Read(raw[:])
			if err != nil {
				return err
			}
			fmt.Printf("\rRoll %+.2f  Pitch %+.2f  Yaw %+.2f  Throttle %3.0f%%  ", u.Roll, u.Pitch, u.Yaw, 100*u.Throttle)
			time.Sleep(50 * time.Millisecond)
		}
	}
	g.radio = &receiver{}
	g.gate.Paused = true
	go func(r *receiver) {
		ticker := time.NewTicker(8 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			now := time.Now()
			raw, err := read()
			if err != nil {
				r.publish(input.Sample{})
				// Recheck device identity before accepting a reconnected slot.
				for {
					time.Sleep(250 * time.Millisecond)
					if next, e := capabilities(id); e == nil && next == c {
						break
					}
				}
				continue
			}
			cmd, err := p.Read(raw[:])
			r.publish(input.Sample{Connected: err == nil, Command: cmd, UnixMillis: now.UnixMilli()})
		}
	}(g.radio)
	return nil
}
