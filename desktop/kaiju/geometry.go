package main

// Kaiju takes client dimensions but positions the outer window.
func fitWindow(width, height, left, top, areaW, areaH, frameW, frameH int) (int, int, int, int) {
	availableW, availableH := areaW-frameW, areaH-frameH
	if availableW <= 0 || availableH <= 0 {
		return width, height, -1, -1
	}
	if width > availableW || height > availableH {
		if availableW*height < availableH*width {
			height = max(1, height*availableW/width)
			width = availableW
		} else {
			width = max(1, width*availableH/height)
			height = availableH
		}
	}
	return width, height, left + (availableW-width)/2, top + (availableH-height)/2
}
