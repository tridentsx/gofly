module example.com/rcsim/desktop/kaiju

go 1.27.0

require (
	example.com/rcsim v0.0.0
	golang.org/x/image v0.30.0
	golang.org/x/sys v0.47.0
	kaijuengine.com v0.0.0
)

require (
	golang.org/x/net v0.58.0 // indirect
	golang.org/x/text v0.41.0 // indirect
)

replace example.com/rcsim => ../..

replace kaijuengine.com => ../../bin/kaiju/src
