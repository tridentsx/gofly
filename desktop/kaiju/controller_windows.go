package main

import (
	"fmt"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	winmm       = windows.NewLazySystemDLL("winmm.dll")
	getPosition = winmm.NewProc("joyGetPosEx")
	getCaps     = winmm.NewProc("joyGetDevCapsW")
	getCount    = winmm.NewProc("joyGetNumDevs")
)

const noControllers = "no WinMM joysticks found. Check joy.cpl in Windows"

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

// Devices with fewer than four axes cannot carry roll, pitch, yaw and throttle.
func listControllers() []controllerInfo {
	count, _, _ := getCount.Call()
	var found []controllerInfo
	for i := 0; i < int(count); i++ {
		c, err := capabilities(i)
		if err != nil || c.numAxes < 4 {
			continue
		}
		if _, err = readStick(i); err != nil {
			continue
		}
		id := i
		found = append(found, controllerInfo{
			kind: usbController, name: windows.UTF16ToString(c.name[:]), slot: id, dir: "winmm",
			id: fmt.Sprintf("%d:%v", id, c), // unchanged so earlier calibrations still load
			open: func() (*device, error) {
				// Recheck device identity before accepting a reconnected slot.
				var mu sync.Mutex
				var lost time.Time
				read := func() (axes, error) {
					mu.Lock()
					defer mu.Unlock()
					if !lost.IsZero() {
						if time.Since(lost) < 250*time.Millisecond {
							return axes{}, fmt.Errorf("Windows joystick %d disconnected", id)
						}
						if next, e := capabilities(id); e != nil || next != c {
							lost = time.Now()
							return axes{}, fmt.Errorf("Windows joystick %d disconnected", id)
						}
						lost = time.Time{}
					}
					raw, err := readStick(id)
					if err != nil {
						lost = time.Now()
					}
					return raw, err
				}
				if _, err := read(); err != nil {
					return nil, err
				}
				return &device{read: read, close: func() {}}, nil
			},
		})
	}
	return found
}
