package main

import "testing"

func TestHDWindowFitsDesktop(t *testing.T) {
	for _, size := range [][2]int{{2560, 1504}, {1280, 752}, {1920, 1040}, {1366, 728}, {1024, 1000}} {
		const left, top, frameW, frameH = 8, 12, 32, 78
		aw, ah := size[0], size[1]
		w, h, x, y := fitWindow(1920, 1080, left, top, aw, ah, frameW, frameH)
		if x < left || y < top || x+w+frameW > left+aw || y+h+frameH > top+ah || w*9-h*16 > 16 || h*16-w*9 > 16 {
			t.Fatal(size, w, h, x, y)
		}
		if aw == 2560 && (w != 1920 || h != 1080) {
			t.Fatal("unnecessary downscale", w, h)
		}
	}
}
