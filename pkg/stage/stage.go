package stage

import (
	"github.com/hajimehoshi/ebiten/v2"
	"roguefront/pkg/ui/ebitenui"
)

var ()

type Stage interface {
	Init() error
	OnResize(w int, h int)
	Draw(screen *ebiten.Image)
	Update(dt int64, driver *ebitenui.Driver) error
	OnInput(dt int64)
	OnAdd()
	OnRemove()
	Save(string) error
	Load(string) error
}
