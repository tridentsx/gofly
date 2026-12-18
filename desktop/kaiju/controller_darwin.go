package main

import (
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
	"unsafe"

	"kaijuengine.com/platform/dynlib"
)

// macOS joysticks come from the IOKit HID Manager. Kaiju's loader calls the
// framework directly, so this needs neither cgo nor SDL. Devices are polled
// with IOHIDDeviceGetValue, which returns the latest value the HID driver has
// for each input element, so no run loop is scheduled.
const noControllers = "no HID joysticks found. Check the transmitter is in joystick (USB HID) mode"

const (
	cfUTF8           = 0x08000100 // kCFStringEncodingUTF8
	cfNumberSInt64   = 4          // kCFNumberSInt64Type
	pageDesktop      = 0x01
	pageSimulation   = 0x02
	usageJoystick    = 0x04
	usageGamepad     = 0x05
	usageMultiAxis   = 0x08
	elementMisc      = 1    // kIOHIDElementTypeInput_Misc
	elementAxis      = 3    // kIOHIDElementTypeInput_Axis
	desktopFirstAxis = 0x30 // X, Y, Z, Rx, Ry, Rz, Slider, Dial, Wheel
	desktopLastAxis  = 0x38
)

type hidLib struct {
	createManager, setMatching, copyDevices, conforms, getProperty, deviceOpen, deviceClose,
	copyElements, elementType, elementPage, elementUsage, logicalMin, logicalMax, getValue, integerValue,
	release, retain, arrayCount, arrayAt, setCount, setValues, createString, getCString, numberValue uintptr
	keys map[string]uintptr
}

var iokit = sync.OnceValues(func() (*hidLib, error) {
	io, err := dynlib.Open("/System/Library/Frameworks/IOKit.framework/IOKit")
	if err != nil {
		return nil, err
	}
	cf, err := dynlib.Open("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation")
	if err != nil {
		return nil, err
	}
	h := &hidLib{keys: map[string]uintptr{}}
	for _, s := range []struct {
		lib  dynlib.Library
		name string
		to   *uintptr
	}{
		{io, "IOHIDManagerCreate", &h.createManager}, {io, "IOHIDManagerSetDeviceMatching", &h.setMatching},
		{io, "IOHIDManagerCopyDevices", &h.copyDevices}, {io, "IOHIDDeviceConformsTo", &h.conforms},
		{io, "IOHIDDeviceGetProperty", &h.getProperty}, {io, "IOHIDDeviceOpen", &h.deviceOpen},
		{io, "IOHIDDeviceClose", &h.deviceClose}, {io, "IOHIDDeviceCopyMatchingElements", &h.copyElements},
		{io, "IOHIDElementGetType", &h.elementType}, {io, "IOHIDElementGetUsagePage", &h.elementPage},
		{io, "IOHIDElementGetUsage", &h.elementUsage}, {io, "IOHIDElementGetLogicalMin", &h.logicalMin},
		{io, "IOHIDElementGetLogicalMax", &h.logicalMax}, {io, "IOHIDDeviceGetValue", &h.getValue},
		{io, "IOHIDValueGetIntegerValue", &h.integerValue},
		{cf, "CFRelease", &h.release}, {cf, "CFRetain", &h.retain}, {cf, "CFArrayGetCount", &h.arrayCount},
		{cf, "CFArrayGetValueAtIndex", &h.arrayAt}, {cf, "CFSetGetCount", &h.setCount},
		{cf, "CFSetGetValues", &h.setValues}, {cf, "CFStringCreateWithCString", &h.createString},
		{cf, "CFStringGetCString", &h.getCString}, {cf, "CFNumberGetValue", &h.numberValue},
	} {
		if *s.to, err = s.lib.Lookup(s.name); err != nil {
			return nil, fmt.Errorf("%s: %w", s.name, err)
		}
	}
	for _, k := range []string{"Product", "VendorID", "ProductID", "LocationID"} {
		buf := append([]byte(k), 0)
		h.keys[k] = dynlib.Call3(h.createString, 0, uintptr(unsafe.Pointer(&buf[0])), cfUTF8) // kept for the process
	}
	return h, nil
})

func (h *hidLib) str(device uintptr, key string) string {
	ref := dynlib.Call2(h.getProperty, device, h.keys[key])
	if ref == 0 {
		return ""
	}
	buf := make([]byte, 256)
	if dynlib.Call4(h.getCString, ref, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), cfUTF8)&0xff == 0 {
		return ""
	}
	return dynlib.String(unsafe.Pointer(&buf[0]))
}
func (h *hidLib) num(device uintptr, key string) int64 {
	ref := dynlib.Call2(h.getProperty, device, h.keys[key])
	out := new(int64)
	if ref == 0 || dynlib.Call3(h.numberValue, ref, cfNumberSInt64, uintptr(unsafe.Pointer(out)))&0xff == 0 {
		return 0
	}
	return *out
}

func (h *hidLib) axes(device uintptr) []hidAxis {
	list := dynlib.Call3(h.copyElements, device, 0, 0)
	if list == 0 {
		return nil
	}
	defer dynlib.Call1(h.release, list)
	var found []hidAxis
	for i := range int(dynlib.Call1(h.arrayCount, list)) {
		e := dynlib.Call2(h.arrayAt, list, uintptr(i))
		kind := uint32(dynlib.Call1(h.elementType, e))
		a := hidAxis{element: e, page: uint32(dynlib.Call1(h.elementPage, e)), usage: uint32(dynlib.Call1(h.elementUsage, e)),
			min: int64(dynlib.Call1(h.logicalMin, e)), max: int64(dynlib.Call1(h.logicalMax, e))}
		analog := a.page == pageDesktop && a.usage >= desktopFirstAxis && a.usage <= desktopLastAxis || a.page == pageSimulation
		if (kind == elementMisc || kind == elementAxis) && analog && a.max-a.min >= 2 {
			found = append(found, a)
		}
	}
	found = sortAxes(found)
	for _, a := range found {
		dynlib.Call1(h.retain, a.element) // outlives the element array
	}
	return found
}
func (h *hidLib) releaseAxes(list []hidAxis) {
	for _, a := range list {
		dynlib.Call1(h.release, a.element)
	}
}

type hidJoystick struct {
	device   uintptr
	name, id string
	location int64
	count    int
}

// enumerate lists joysticks, gamepads and multi-axis controllers. Each call
// uses a fresh manager so devices plugged in since the last call appear.
func (h *hidLib) enumerate() []hidJoystick {
	manager := dynlib.Call2(h.createManager, 0, 0)
	if manager == 0 {
		return nil
	}
	defer dynlib.Call1(h.release, manager)
	dynlib.Call2(h.setMatching, manager, 0)
	set := dynlib.Call1(h.copyDevices, manager)
	if set == 0 {
		return nil
	}
	defer dynlib.Call1(h.release, set)
	devices := make([]uintptr, int(dynlib.Call1(h.setCount, set)))
	if len(devices) == 0 {
		return nil
	}
	dynlib.Call2(h.setValues, set, uintptr(unsafe.Pointer(&devices[0])))
	var found []hidJoystick
	for _, d := range devices {
		if dynlib.Call3(h.conforms, d, pageDesktop, usageJoystick)&0xff == 0 &&
			dynlib.Call3(h.conforms, d, pageDesktop, usageGamepad)&0xff == 0 &&
			dynlib.Call3(h.conforms, d, pageDesktop, usageMultiAxis)&0xff == 0 {
			continue
		}
		probe := h.axes(d)
		count := len(probe)
		h.releaseAxes(probe)
		if count < 4 {
			continue
		}
		name := h.str(d, "Product")
		if name == "" {
			name = "HID joystick"
		}
		dynlib.Call1(h.retain, d)
		found = append(found, hidJoystick{device: d, name: name, location: h.num(d, "LocationID"), count: count,
			id: fmt.Sprintf("%s:%04x:%04x:%d", name, h.num(d, "VendorID"), h.num(d, "ProductID"), count)})
	}
	slices.SortFunc(found, func(a, b hidJoystick) int { return int(a.location - b.location) })
	return found
}

func listControllers() []controllerInfo {
	h, err := iokit()
	if err != nil {
		return nil
	}
	var found []controllerInfo
	for slot, j := range h.enumerate() {
		dynlib.Call1(h.release, j.device) // reopened by identity in open
		id := j.id
		found = append(found, controllerInfo{kind: usbController, name: j.name, id: id, dir: "hid", slot: slot,
			open: func() (*device, error) { return openHID(h, id) }})
	}
	return found
}

type hidReader struct {
	mu     sync.Mutex
	h      *hidLib
	id     string
	device uintptr
	axes   []hidAxis
	lost   time.Time
}

func (r *hidReader) attach() error {
	for _, j := range r.h.enumerate() {
		if j.id == r.id && r.device == 0 && dynlib.Call2(r.h.deviceOpen, j.device, 0)&0xffffffff == 0 {
			r.device, r.axes = j.device, r.h.axes(j.device)
			continue
		}
		dynlib.Call1(r.h.release, j.device)
	}
	if r.device == 0 {
		return errors.New("joystick disconnected")
	}
	return nil
}
func (r *hidReader) detach() {
	if r.device == 0 {
		return
	}
	r.h.releaseAxes(r.axes)
	dynlib.Call2(r.h.deviceClose, r.device, 0)
	dynlib.Call1(r.h.release, r.device)
	r.device, r.axes = 0, nil
}

func openHID(h *hidLib, id string) (*device, error) {
	r := &hidReader{h: h, id: id}
	if err := r.attach(); err != nil {
		return nil, err
	}
	return &device{read: r.read, close: func() { r.mu.Lock(); defer r.mu.Unlock(); r.detach() }}, nil
}

// read reattaches to the same device identity after an unplug.
func (r *hidReader) read() (axes, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var raw axes
	if r.device == 0 {
		if time.Since(r.lost) < 500*time.Millisecond {
			return raw, errors.New("joystick disconnected")
		}
		r.lost = time.Now()
		if err := r.attach(); err != nil {
			return raw, err
		}
	}
	value := new(uintptr)
	for i, a := range r.axes {
		if dynlib.Call3(r.h.getValue, r.device, a.element, uintptr(unsafe.Pointer(value)))&0xffffffff != 0 || *value == 0 {
			r.detach()
			r.lost = time.Now()
			return axes{}, errors.New("joystick disconnected")
		}
		raw[i] = scaleHID(int64(dynlib.Call1(r.h.integerValue, *value)), a.min, a.max)
	}
	return raw, nil
}
