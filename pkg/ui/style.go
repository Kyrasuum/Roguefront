package ui

import "image/color"

// Theme controls the dimensions and colors used by the built-in widgets.
type Theme struct {
	Padding        int
	Spacing        int
	TextHeight     int
	GlyphWidth     int
	ControlHeight  int
	ButtonHeight   int
	MinButtonWidth int
	InputWidth     int
	SliderWidth    int
	PopupWidth     int
	PopupHeight    int
	BorderWidth    int
	ScrollbarSize  int

	Text           color.RGBA
	TextMuted      color.RGBA
	Border         color.RGBA
	WindowBG       color.RGBA
	PanelBG        color.RGBA
	PanelTitleBG   color.RGBA
	Backdrop       color.RGBA
	Button         color.RGBA
	ButtonHover    color.RGBA
	ButtonActive   color.RGBA
	ButtonDisabled color.RGBA
	InputBG        color.RGBA
	InputHover     color.RGBA
	Accent         color.RGBA
	AccentHover    color.RGBA
	ProgressBG     color.RGBA
	Separator      color.RGBA
	Selection      color.RGBA
}

// DefaultTheme returns a dark theme inspired by Ebitengine debugui.
func DefaultTheme() Theme {
	return Theme{
		Padding:        8,
		Spacing:        4,
		TextHeight:     16,
		GlyphWidth:     6,
		ControlHeight:  22,
		ButtonHeight:   22,
		MinButtonWidth: 60,
		InputWidth:     180,
		SliderWidth:    180,
		PopupWidth:     320,
		PopupHeight:    180,
		BorderWidth:    1,
		ScrollbarSize:  8,

		Text:           color.RGBA{R: 230, G: 230, B: 230, A: 255},
		TextMuted:      color.RGBA{R: 155, G: 155, B: 155, A: 255},
		Border:         color.RGBA{R: 60, G: 60, B: 60, A: 255},
		WindowBG:       color.RGBA{R: 45, G: 45, B: 45, A: 230},
		PanelBG:        color.RGBA{R: 39, G: 39, B: 39, A: 245},
		PanelTitleBG:   color.RGBA{R: 52, G: 52, B: 52, A: 255},
		Backdrop:       color.RGBA{R: 0, G: 0, B: 0, A: 145},
		Button:         color.RGBA{R: 75, G: 75, B: 75, A: 255},
		ButtonHover:    color.RGBA{R: 95, G: 95, B: 95, A: 255},
		ButtonActive:   color.RGBA{R: 115, G: 115, B: 115, A: 255},
		ButtonDisabled: color.RGBA{R: 55, G: 55, B: 55, A: 255},
		InputBG:        color.RGBA{R: 28, G: 28, B: 28, A: 255},
		InputHover:     color.RGBA{R: 42, G: 42, B: 42, A: 255},
		Accent:         color.RGBA{R: 68, G: 132, B: 210, A: 255},
		AccentHover:    color.RGBA{R: 86, G: 151, B: 230, A: 255},
		ProgressBG:     color.RGBA{R: 28, G: 28, B: 28, A: 255},
		Separator:      color.RGBA{R: 60, G: 60, B: 60, A: 255},
		Selection:      color.RGBA{R: 68, G: 132, B: 210, A: 125},
	}
}
