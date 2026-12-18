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

func TestDefaultWindowSize(t *testing.T) {
	for _, c := range []struct{ aw, ah, w, h int }{
		{2528, 1462, 1896, 1066}, // 2560x1600 laptop at 150% with taskbar and frame
		{1888, 970, 1416, 796},   // 1920x1080 monitor
		{1334, 650, 1280, 720},   // small screen: keep the old minimum, fitWindow shrinks it
		{3400, 1000, 1510, 850},  // ultrawide: limited by height
	} {
		if w, h := defaultSize(c.aw, c.ah); w != c.w || h != c.h {
			t.Fatal(c, w, h)
		}
	}
}

func TestHUDScale(t *testing.T) {
	for _, c := range []struct {
		display       float32
		width, height int
		want          float32
	}{
		{1, 1920, 1080, 1},
		{2, 2560, 1600, 2},      // 200% laptop full screen
		{2, 1900, 1068, 1.557},  // 200% laptop default window
		{1.5, 1920, 1080, 1.5},  // 150% laptop at 1080p
		{1.5, 1280, 720, 1.049}, // small window keeps the HUD inside it
		{2, 3840, 2160, 2},
		{0, 1280, 720, 1},
		{4, 7680, 4320, 3},
	} {
		if s := hudScale(c.display, c.width, c.height); s < c.want-.001 || s > c.want+.001 {
			t.Fatal(c, s)
		}
	}
}
