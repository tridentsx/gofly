package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// The kernel joystick API needs no SDL or cgo, so the menu can list and switch
// devices directly. /dev/input/jsN reports axes in -32767..32767.
const noControllers = "no joysticks in /dev/input/js*. Check the device and that you can read it (input group)"

const (
	jsAxis  = 0x02
	jsInit  = 0x80
	jsAxes  = 0x80016a11 // JSIOCGAXES
	jsName0 = 0x80006a13 // JSIOCGNAME(0); length goes in bits 16..29
)

func jsIoctl(f *os.File, req uintptr, buf []byte) error {
	conn, err := f.SyscallConn()
	if err != nil {
		return err
	}
	var errno unix.Errno
	if err = conn.Control(func(fd uintptr) {
		_, _, errno = unix.Syscall(unix.SYS_IOCTL, fd, req, uintptr(unsafe.Pointer(&buf[0])))
	}); err != nil {
		return err
	}
	if errno != 0 {
		return errno
	}
	return nil
}

func jsDescribe(f *os.File) (string, int, error) {
	name := make([]byte, 128)
	if err := jsIoctl(f, jsName0|uintptr(len(name))<<16, name); err != nil {
		return "", 0, err
	}
	count := make([]byte, 1)
	if err := jsIoctl(f, jsAxes, count); err != nil {
		return "", 0, err
	}
	return strings.TrimRight(string(name), "\x00"), int(count[0]), nil
}

// jsEvent applies one 8-byte js_event: time u32, value s16, type u8, number u8.
func jsEvent(state *axes, e []byte) {
	value := int(int16(binary.LittleEndian.Uint16(e[4:6])))
	if e[6]&^jsInit == jsAxis && int(e[7]) < len(state) {
		state[e[7]] = value
	}
}

func listControllers() []controllerInfo {
	paths, _ := filepath.Glob("/dev/input/js*")
	var found []controllerInfo
	for _, path := range paths {
		slot, err := strconv.Atoi(strings.TrimPrefix(path, "/dev/input/js"))
		if err != nil {
			continue
		}
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		name, count, err := jsDescribe(f)
		f.Close()
		if err != nil || count < 4 {
			continue
		}
		id := fmt.Sprintf("%s:%d", name, count)
		found = append(found, controllerInfo{kind: usbController, name: name, id: id, dir: "js", slot: slot,
			open: func() (*device, error) { return openJS(path, id) }})
	}
	return found
}

type jsReader struct {
	mu     sync.Mutex
	state  axes
	ok     bool
	closed bool
	file   *os.File
}

func openJS(path, id string) (*device, error) {
	j := &jsReader{}
	f, err := j.reopen(path, id)
	if err != nil {
		return nil, err
	}
	go j.run(path, id, f)
	// Initial events report every axis; wait briefly so the first read is real.
	for i := 0; i < 20 && !j.ready(); i++ {
		time.Sleep(5 * time.Millisecond)
	}
	return &device{read: j.read, close: j.close}, nil
}

// Only accept the same device back after an unplug.
func (j *jsReader) reopen(path, id string) (*os.File, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	name, count, err := jsDescribe(f)
	if err == nil && fmt.Sprintf("%s:%d", name, count) != id {
		err = errors.New("different joystick at " + path)
	}
	if err != nil {
		f.Close()
		return nil, err
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed {
		f.Close()
		return nil, os.ErrClosed
	}
	j.file = f
	return f, nil
}

func (j *jsReader) run(path, id string, f *os.File) {
	buf := make([]byte, 8)
	for {
		if _, err := f.Read(buf); err == nil {
			j.mu.Lock()
			jsEvent(&j.state, buf)
			j.ok = true
			j.mu.Unlock()
			continue
		}
		f.Close()
		j.mu.Lock()
		j.ok, j.state = false, axes{}
		closed := j.closed
		j.mu.Unlock()
		for !closed {
			time.Sleep(250 * time.Millisecond)
			var err error
			if f, err = j.reopen(path, id); err == nil {
				break
			} else if errors.Is(err, os.ErrClosed) {
				return
			}
		}
		if closed {
			return
		}
	}
}
func (j *jsReader) ready() bool { j.mu.Lock(); defer j.mu.Unlock(); return j.ok }
func (j *jsReader) read() (axes, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.ok {
		return axes{}, errors.New("joystick disconnected")
	}
	return j.state, nil
}
func (j *jsReader) close() {
	j.mu.Lock()
	defer j.mu.Unlock()
	j.closed = true
	if j.file != nil {
		j.file.Close()
	}
}
