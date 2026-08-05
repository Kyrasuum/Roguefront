package stage

import (
	ui "github.com/hajimehoshi/ebiten/v2"
)

var ()

type Stage interface {
	Init() error
	OnResize(w int, h int)
	Draw(screen *ui.Image)
	Update(dt int64) error
	OnInput(dt int64)
	OnAdd()
	OnRemove()
	Save(string) error
	Load(string) error
}
