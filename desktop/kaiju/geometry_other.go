//go:build !windows

package main

func enableDisplayScaling()                         {}
func initialGeometry(w, h int) (int, int, int, int) { return w, h, -1, -1 }
