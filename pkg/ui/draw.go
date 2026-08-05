package ui

import "image/color"

// CommandKind identifies a renderer-independent drawing command.
type CommandKind uint8

const (
	CommandFillRect CommandKind = iota
	CommandStrokeRect
	CommandText
	CommandImage
	CommandPushClip
	CommandPopClip
)

// Command is produced by UI.Update and consumed by a rendering backend.
// For CommandText, Rect is the text clipping viewport. Image is backend-owned;
// the Ebitengine backend accepts *ebiten.Image.
type Command struct {
	Kind  CommandKind
	Rect  Rect
	Pos   Point
	Color color.RGBA
	Text  string
	Image any
}
