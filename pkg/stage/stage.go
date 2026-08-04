package stage

import ()

var ()

type Stage interface {
	Init() error
	OnResize(w int, h int)
	Draw()
	Update(dt int64)
	OnInput(dt int64)
	OnAdd()
	OnRemove()
	Save(string) error
	Load(string) error
}
