package main

import (
	"kaijuengine.com/engine/ui"
	"kaijuengine.com/matrix"
	"kaijuengine.com/rendering"
)

const (
	menuWidth = 460
	rowHeight = 34
	firstRow  = 64
)

type settingsPanel struct {
	panel                       *ui.Panel
	title, paused, keys, resume *ui.Label
	names, values               []*ui.Label
}

// Kaiju root offsets are measured from the upper left of the window.
// Scale the entire panel including type and padding on small displays.
func menuBounds(width, height float32) (x, y, w, h, scale float32) {
	baseHeight := float32(firstRow + rowHeight*len(rows) + 78)
	scale = min(1.25, width/1280+.25, height/720+.25, width*.94/menuWidth, height*.94/baseHeight)
	w, h = menuWidth*scale, baseHeight*scale
	return (width - w) / 2, (height - h) / 2, w, h, scale
}

func (g *game) initSettingsPanel(white *rendering.Texture) {
	p := &g.settingsPanel
	p.panel = g.ui.Add().ToPanel()
	p.panel.Init(white, ui.ElementTypePanel)
	p.panel.DontFitContent()
	p.panel.SetColor(matrix.NewColor(.018, .048, .078, .97))
	p.panel.SetBorderRadius(12, 12, 12, 12)
	add := func(text string) *ui.Label {
		label := g.ui.Add().ToLabel()
		label.Init(text)
		label.SetWrap(false)
		p.panel.AddChild(label.Base())
		label.Base().Layout().SetPositioning(ui.PositioningAbsolute)
		return label
	}
	p.title = add("Flight settings")
	p.paused = add("PAUSED")
	for _, name := range rows {
		p.names = append(p.names, add(name))
		p.values = append(p.values, add(""))
	}
	p.keys = add("Up / Down    Select       Left / Right    Change")
	p.resume = add("F1 or Esc    Close         Space    Resume")
	p.panel.Base().Hide()
}

func (g *game) drawSettings(width, height float32) {
	g.settingsPanel.draw(width, height, rows, g.settingsValues(), g.menu.row, "Flight settings", "PAUSED", "Up / Down    Select       Left / Right    Change", "F1 or Esc    Close         Space    Resume")
}
func (p *settingsPanel) draw(width, height float32, names, values []string, selected int, title, badge, keys, footer string) {
	if width < 1 || height < 1 {
		return
	}
	p.title.SetText(title)
	p.paused.SetText(badge)
	p.keys.SetText(keys)
	p.resume.SetText(footer)
	x, y, w, h, s := menuBounds(width, height)
	root := p.panel.Base().Layout()
	root.Scale(w, h)
	root.SetOffset(x, y)
	put := func(l *ui.Label, x, y, width, size float32, c matrix.Color) {
		l.SetFontSize(size * s)
		l.SetMaxWidth(width * s)
		l.SetColor(c)
		layout := l.Base().Layout()
		layout.ScaleWidth(width * s)
		layout.SetOffset(x*s, y*s)
	}
	mint := matrix.NewColor(.44, .95, .82, 1)
	muted := matrix.NewColor(.67, .78, .84, 1)
	put(p.title, 26, 15, 285, 24, matrix.ColorWhite())
	put(p.paused, 352, 22, 92, 14, mint)

	for i, name := range names {
		y := float32(firstRow + i*rowHeight)
		color := matrix.ColorWhite()
		if i == selected {
			name = ">  " + name
			color = mint
		}
		p.names[i].SetText(name)
		p.values[i].SetText(values[i])
		put(p.names[i], 26, y, 208, 18, color)
		put(p.values[i], 241, y, 200, 18, color)
	}
	bottom := float32(firstRow + rowHeight*len(rows))
	put(p.keys, 26, bottom+6, 410, 15, muted)
	put(p.resume, 26, bottom+32, 410, 15, muted)
}
