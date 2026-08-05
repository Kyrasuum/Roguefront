package ui

import "image/color"

// ImageWidget displays a backend-owned image. The Ebitengine backend accepts
// *ebiten.Image values.
type ImageWidget struct {
	image  any
	width  int
	height int
	tint   color.RGBA
}

// Image creates an image widget with a fixed destination size.
func Image(image any, width, height int) *ImageWidget {
	return &ImageWidget{image: image, width: max(0, width), height: max(0, height), tint: color.RGBA{255, 255, 255, 255}}
}

// Tint multiplies the rendered image by a color.
func (i *ImageWidget) Tint(tint color.RGBA) *ImageWidget {
	i.tint = tint
	return i
}

func (i *ImageWidget) measure(_ *layoutContext) Size { return Size{W: i.width, H: i.height} }
func (i *ImageWidget) layout(ctx *layoutContext, bounds Rect, _ string) {
	ctx.ui.append(Command{Kind: CommandImage, Rect: bounds, Color: i.tint, Image: i.image})
}

// ImageButtonWidget is useful for inventory slots, hotbars, and icon menus.
type ImageButtonWidget struct {
	image    any
	width    int
	height   int
	padding  int
	onClick  func()
	explicit string
	disabled bool
	selected bool
}

// ImageButton creates a clickable image control.
func ImageButton(image any, width, height int) *ImageButtonWidget {
	return &ImageButtonWidget{image: image, width: max(1, width), height: max(1, height), padding: 3}
}
func (i *ImageButtonWidget) ID(id string) *ImageButtonWidget { i.explicit = id; return i }
func (i *ImageButtonWidget) Padding(value int) *ImageButtonWidget {
	i.padding = max(0, value)
	return i
}
func (i *ImageButtonWidget) OnClick(fn func()) *ImageButtonWidget { i.onClick = fn; return i }
func (i *ImageButtonWidget) Disabled(disabled bool) *ImageButtonWidget {
	i.disabled = disabled
	return i
}
func (i *ImageButtonWidget) Selected(selected bool) *ImageButtonWidget {
	i.selected = selected
	return i
}
func (i *ImageButtonWidget) measure(_ *layoutContext) Size { return Size{W: i.width, H: i.height} }
func (i *ImageButtonWidget) layout(ctx *layoutContext, bounds Rect, path string) {
	u := ctx.ui
	id := explicitPath(path, i.explicit)
	base := u.theme.Button
	if i.selected {
		base = u.theme.Accent
	}
	if i.disabled {
		base = u.theme.ButtonDisabled
	}
	fillIndex := u.append(Command{Kind: CommandFillRect, Rect: bounds, Color: base})
	u.append(Command{Kind: CommandStrokeRect, Rect: bounds, Color: u.theme.Border})
	imageRect := bounds.Inset(i.padding)
	u.append(Command{Kind: CommandImage, Rect: imageRect, Color: color.RGBA{255, 255, 255, 255}, Image: i.image})
	u.register(interaction{
		id: id, rect: bounds, enabled: !i.disabled, capture: true, focusable: true, onClick: i.onClick,
		visual: func(hovered, active, focused bool) {
			fill := base
			if i.disabled {
				fill = u.theme.ButtonDisabled
			} else if active {
				fill = u.theme.ButtonActive
			} else if hovered || focused {
				if i.selected {
					fill = u.theme.AccentHover
				} else {
					fill = u.theme.ButtonHover
				}
			}
			u.commands[fillIndex].Color = fill
		},
	})
}
