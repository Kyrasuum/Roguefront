// Package ebitenui adapts the renderer-independent ui package to Ebitengine.
package ebitenui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"roguefront/pkg/ui"
)

// Driver owns a UI context and translates Ebitengine input and drawing calls.
type Driver struct {
	context *ui.UI
}

// New creates a Driver with the default theme.
func New() *Driver {
	return &Driver{context: ui.New()}
}

// NewWithTheme creates a Driver with a caller-provided theme.
func NewWithTheme(theme ui.Theme) *Driver {
	return &Driver{context: ui.NewWithTheme(theme)}
}

// Context exposes the underlying renderer-independent context.
func (d *Driver) Context() *ui.UI {
	return d.context
}

// Update collects Ebitengine pointer and keyboard input and updates the widget tree.
// Call it once from ebiten.Game.Update.
func (d *Driver) Update(width, height int, root ui.Widget) {
	x, y := ebiten.CursorPosition()
	_, wheelY := ebiten.Wheel()
	d.context.Update(width, height, ui.InputState{
		Cursor:           ui.Point{X: x, Y: y},
		PointerDown:      ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft),
		PointerPressed:   inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		PointerReleased:  inpututil.IsMouseButtonJustReleased(ebiten.MouseButtonLeft),
		ScrollY:          wheelY,
		TypedRunes:       ebiten.AppendInputChars(nil),
		BackspacePressed: inpututil.IsKeyJustPressed(ebiten.KeyBackspace),
		DeletePressed:    inpututil.IsKeyJustPressed(ebiten.KeyDelete),
		EnterPressed:     inpututil.IsKeyJustPressed(ebiten.KeyEnter),
		EscapePressed:    inpututil.IsKeyJustPressed(ebiten.KeyEscape),
		TabPressed:       inpututil.IsKeyJustPressed(ebiten.KeyTab),
		LeftPressed:      inpututil.IsKeyJustPressed(ebiten.KeyArrowLeft),
		RightPressed:     inpututil.IsKeyJustPressed(ebiten.KeyArrowRight),
		ShiftDown:        ebiten.IsKeyPressed(ebiten.KeyShiftLeft) || ebiten.IsKeyPressed(ebiten.KeyShiftRight),
	}, root)
}

// Draw renders the latest draw list. Call it after drawing the game world.
func (d *Driver) Draw(screen *ebiten.Image) {
	Draw(screen, d.context.Commands(), d.context.Theme())
}

// WantsPointer reports whether UI pointer input should take priority over the game world.
func (d *Driver) WantsPointer() bool {
	return d.context.WantsPointer()
}

// WantsKeyboard reports whether a UI field currently owns keyboard focus.
func (d *Driver) WantsKeyboard() bool {
	return d.context.WantsKeyboard()
}
