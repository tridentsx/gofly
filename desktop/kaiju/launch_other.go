//go:build !darwin

package main

import "kaijuengine.com/bootstrap"

func runKaiju(g *game) error { return bootstrap.Main(g, nil) }
