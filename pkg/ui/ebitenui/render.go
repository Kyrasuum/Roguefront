package ebitenui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/bitmapfont/v3"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"roguefront/pkg/ui"
)

var defaultFontFace = text.NewGoXFace(bitmapfont.Face)

type renderTarget struct {
	image *ebiten.Image
	clip  ui.Rect
}

// Draw renders a UI command list to an Ebitengine image.
func Draw(screen *ebiten.Image, commands []ui.Command, theme ui.Theme) {
	bounds := screen.Bounds()
	stack := []renderTarget{{
		image: screen,
		clip:  ui.Rect{X: bounds.Min.X, Y: bounds.Min.Y, W: bounds.Dx(), H: bounds.Dy()},
	}}

	for _, command := range commands {
		current := stack[len(stack)-1]
		switch command.Kind {
		case ui.CommandPushClip:
			clip := current.clip.Intersect(command.Rect)
			var target *ebiten.Image
			if clip.W > 0 && clip.H > 0 {
				target = screen.SubImage(image.Rect(clip.X, clip.Y, clip.X+clip.W, clip.Y+clip.H)).(*ebiten.Image)
			}
			stack = append(stack, renderTarget{image: target, clip: clip})
		case ui.CommandPopClip:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		case ui.CommandFillRect:
			if current.image != nil {
				fillRect(current.image, command.Rect.Intersect(current.clip), command.Color)
			}
		case ui.CommandStrokeRect:
			if current.image != nil {
				strokeRect(current.image, command.Rect, current.clip, theme.BorderWidth, command.Color)
			}
		case ui.CommandText:
			if current.image != nil {
				clip := current.clip
				if command.Rect.W > 0 && command.Rect.H > 0 {
					clip = clip.Intersect(command.Rect)
				}
				if clip.W <= 0 || clip.H <= 0 {
					continue
				}
				target := current.image.SubImage(image.Rect(clip.X, clip.Y, clip.X+clip.W, clip.Y+clip.H)).(*ebiten.Image)
				op := &text.DrawOptions{}
				op.GeoM.Translate(float64(command.Pos.X), float64(command.Pos.Y))
				op.ColorScale.ScaleWithColor(command.Color)
				text.Draw(target, command.Text, defaultFontFace, op)
			}
		case ui.CommandImage:
			if current.image != nil {
				drawImage(current.image, command.Image, command.Rect, command.Color)
			}
		}
	}
}

func drawImage(target *ebiten.Image, value any, rect ui.Rect, tint color.RGBA) {
	source, ok := value.(*ebiten.Image)
	if !ok || source == nil || rect.W <= 0 || rect.H <= 0 {
		return
	}
	bounds := source.Bounds()
	if bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(rect.W)/float64(bounds.Dx()), float64(rect.H)/float64(bounds.Dy()))
	op.GeoM.Translate(float64(rect.X), float64(rect.Y))
	op.ColorScale.ScaleWithColor(tint)
	target.DrawImage(source, op)
}

func fillRect(screen *ebiten.Image, rect ui.Rect, clr color.Color) {
	if rect.W <= 0 || rect.H <= 0 {
		return
	}
	vector.DrawFilledRect(screen, float32(rect.X), float32(rect.Y), float32(rect.W), float32(rect.H), clr, false)
}

func strokeRect(screen *ebiten.Image, rect, clip ui.Rect, width int, clr color.Color) {
	if rect.W <= 0 || rect.H <= 0 || width <= 0 {
		return
	}
	if width*2 > rect.W {
		width = rect.W / 2
	}
	if width*2 > rect.H {
		width = rect.H / 2
	}
	if width <= 0 {
		return
	}
	fillRect(screen, (ui.Rect{X: rect.X, Y: rect.Y, W: rect.W, H: width}).Intersect(clip), clr)
	fillRect(screen, (ui.Rect{X: rect.X, Y: rect.Y + rect.H - width, W: rect.W, H: width}).Intersect(clip), clr)
	fillRect(screen, (ui.Rect{X: rect.X, Y: rect.Y, W: width, H: rect.H}).Intersect(clip), clr)
	fillRect(screen, (ui.Rect{X: rect.X + rect.W - width, Y: rect.Y, W: width, H: rect.H}).Intersect(clip), clr)
}
