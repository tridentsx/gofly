package main

/*
#cgo pkg-config: sdl2
#cgo LDFLAGS: -lSDL2_test
#define SDL_MAIN_HANDLED
#include <SDL.h>
#include <SDL_test_font.h>
#include <stdlib.h>

static int event() {
 SDL_Event ev;
 while(SDL_PollEvent(&ev)){
  if(ev.type==SDL_QUIT)return -1;
  if(ev.type==SDL_WINDOWEVENT && ev.window.event==SDL_WINDOWEVENT_FOCUS_LOST)return -2;
  if(ev.type==SDL_WINDOWEVENT && ev.window.event==SDL_WINDOWEVENT_FOCUS_GAINED)return -3;
  if(ev.type==SDL_KEYDOWN&&!ev.key.repeat)return ev.key.keysym.sym;
 }
 return 0;
}
static int key(int k){return SDL_GetKeyboardState(NULL)[SDL_GetScancodeFromKey(k)];}
static SDL_Color rgb(int c){return (SDL_Color){c>>16,c>>8,c,255};}
static void rect(SDL_Renderer*r,int x,int y,int w,int h,int c){
 SDL_Rect b={x,y,w,h};SDL_SetRenderDrawColor(r,c>>16,c>>8,c,255);SDL_RenderFillRect(r,&b);
}
static void label(SDL_Renderer*r,int x,int y,int c,const char*str){
 SDL_SetRenderDrawColor(r,c>>16,c>>8,c,255);
 SDL_RenderSetScale(r,2,2);SDLTest_DrawString(r,x/2,y/2,str);SDL_RenderSetScale(r,1,1);
}
static void triangle(SDL_Renderer*r,float x,float y,float u,float v,float a,float b,int c){
 SDL_Color color=rgb(c);
 SDL_Vertex points[3]={{{x,y},color,{0,0}},{{u,v},color,{0,0}},{{a,b},color,{0,0}}};
 SDL_RenderGeometry(r,NULL,points,3,NULL,0);
}
static void guid(SDL_Joystick*j,char*buf){SDL_JoystickGetGUIDString(SDL_JoystickGetGUID(j),buf,33);}
*/
import "C"

import (
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"unsafe"
)

type screen struct {
	w *C.SDL_Window
	r *C.SDL_Renderer
}

func openScreen() (screen, error) {
	C.SDL_SetMainReady()
	if C.SDL_Init(C.SDL_INIT_VIDEO|C.SDL_INIT_JOYSTICK) != 0 {
		return screen{}, sdlError()
	}
	title := C.CString("gofly | RC trainer")
	defer C.free(unsafe.Pointer(title))
	w := C.SDL_CreateWindow(title, C.SDL_WINDOWPOS_CENTERED, C.SDL_WINDOWPOS_CENTERED, 1280, 720, 0)
	if w == nil {
		return screen{}, sdlError()
	}
	r := C.SDL_CreateRenderer(w, -1, C.SDL_RENDERER_PRESENTVSYNC)
	if r == nil {
		r = C.SDL_CreateRenderer(w, -1, C.SDL_RENDERER_SOFTWARE)
	}
	if r == nil {
		return screen{}, sdlError()
	}
	return screen{w, r}, nil
}
func sdlError() error { return errors.New(C.GoString(C.SDL_GetError())) }
func (s screen) close() {
	C.SDLTest_CleanupTextDrawing()
	C.SDL_DestroyRenderer(s.r)
	C.SDL_DestroyWindow(s.w)
	C.SDL_Quit()
}
func (s screen) present() { C.SDL_RenderPresent(s.r) }
func (s screen) capture(path string) error {
	img := image.NewRGBA(image.Rect(0, 0, 1280, 720))
	if C.SDL_RenderReadPixels(s.r, nil, C.SDL_PIXELFORMAT_RGBA32, unsafe.Pointer(&img.Pix[0]), 1280*4) != 0 {
		return sdlError()
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}
func (s screen) box(x, y, w, h, c int) { C.rect(s.r, C.int(x), C.int(y), C.int(w), C.int(h), C.int(c)) }
func (s screen) text(x, y, c int, str string) {
	p := C.CString(str)
	defer C.free(unsafe.Pointer(p))
	C.label(s.r, C.int(x), C.int(y), C.int(c), p)
}
func (s screen) tri(a, b, d pixel, c int) {
	C.triangle(s.r, C.float(a.x), C.float(a.y), C.float(b.x), C.float(b.y), C.float(d.x), C.float(d.y), C.int(c))
}
func event() int        { return int(C.event()) }
func key(k int) float64 { return float64(C.key(C.int(k))) }

type stick struct {
	j        *C.SDL_Joystick
	id, name string
	axes     []int
	buttons  []bool
	hats     []int
}

func (s *stick) close() {
	if s.j != nil {
		C.SDL_JoystickClose(s.j)
		s.j = nil
	}
}
func (s *stick) poll(index int) bool {
	C.SDL_JoystickUpdate()
	if s.j != nil && C.SDL_JoystickGetAttached(s.j) == 0 {
		s.close()
		return false
	}
	if s.j == nil {
		if index < 0 || index >= int(C.SDL_NumJoysticks()) {
			return false
		}
		j := C.SDL_JoystickOpen(C.int(index))
		if j == nil {
			return false
		}
		s.j = j
		var id [33]C.char
		C.guid(j, &id[0])
		s.name = C.GoString(C.SDL_JoystickName(j))
		s.id = C.GoString(&id[0]) + "-" + C.GoString(C.SDL_JoystickGetSerial(j))
		if len(s.id) == 33 {
			s.id += fmt.Sprint(index)
		}
		s.axes = make([]int, int(C.SDL_JoystickNumAxes(j)))
		s.buttons = make([]bool, int(C.SDL_JoystickNumButtons(j)))
		s.hats = make([]int, int(C.SDL_JoystickNumHats(j)))
	}
	for i := range s.axes {
		s.axes[i] = int(C.SDL_JoystickGetAxis(s.j, C.int(i)))
	}
	for i := range s.buttons {
		s.buttons[i] = C.SDL_JoystickGetButton(s.j, C.int(i)) != 0
	}
	for i := range s.hats {
		s.hats[i] = int(C.SDL_JoystickGetHat(s.j, C.int(i)))
	}
	return true
}

// joystickOnly runs without a video window. The Vulkan client owns focus.
func joystickOnly() error {
	C.SDL_SetMainReady()
	if C.SDL_Init(C.SDL_INIT_JOYSTICK) != 0 {
		return sdlError()
	}
	return nil
}
func quitJoystick() { C.SDL_Quit() }
