//go:build !windows

package main

import "errors"

func (*game) nativeRadio(int, bool, bool, bool) error {
	return errors.New("native joystick flags require Windows. On Linux use ./desktop/run-kaiju.sh -linux -usb INDEX")
}
