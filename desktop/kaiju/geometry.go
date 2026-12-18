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

// defaultSize is the first window when -hd is not given: three quarters of
// the usable desktop width at 16:9, never smaller than 1280x720, so a high
// resolution laptop does not open a postage-stamp window.
func defaultSize(availableW, availableH int) (int, int) {
	w := max(1280, availableW*3/4) &^ 1
	h := w * 9 / 16
	if limit := availableH * 85 / 100; h > limit && limit >= 720 {
		h = limit
		w = h * 16 / 9 &^ 1
	}
	return w, h
}

// hudScale sizes the HUD and menus. They are laid out for 96 DPI, so they
// follow the desktop scale (150% or 200% on many laptops) but never outgrow
// the window. The status line and wind panel side by side need about 1220
// pixels at scale 1.
func hudScale(display float32, width, height int) float32 {
	s := min(max(1, display), 3)
	return max(1, min(s, float32(width)/1220, float32(height)/620))
}
