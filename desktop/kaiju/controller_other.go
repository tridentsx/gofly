//go:build !windows && !linux && !darwin

package main

const noControllers = "native joysticks are supported on Windows, Linux and macOS only"

func listControllers() []controllerInfo { return nil }
