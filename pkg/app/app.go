package app

import (
	"roguefront/pkg/stage"

	ui "github.com/hajimehoshi/ebiten/v2"
)

var (
	CurApp App
)

type App interface {
	GetWidth() int
	GetHeight() int
	Start(debug bool) error
	Draw(screen *ui.Image)
	Update() error
	Running() bool
	Exit()
	SetStage(nextStage stage.Stage)
	GetStage() stage.Stage
}
