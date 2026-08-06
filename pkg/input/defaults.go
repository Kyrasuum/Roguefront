package input

var (
	// for registering default actions
	Actions map[string]*Binding = map[string]*Binding{
		"MoveForward":  &Binding{},
		"MoveBackward": &Binding{},
		"MoveLeft":     &Binding{},
		"MoveRight":    &Binding{},
		"MoveUp":       &Binding{},
		"MoveDown":     &Binding{},
		"MoveFast":     &Binding{},
	}

	// for registering default keybinds
	DefaultBindings = map[string]map[string]string{
		"Character": map[string]string{
			"D":           "MoveRight",
			"A":           "MoveLeft",
			"W":           "MoveForward",
			"S":           "MoveBackward",
			"Space":       "MoveUp",
			"LeftControl": "MoveDown",
			"LeftShift":   "MoveFast",
		},
		"App": map[string]string{
			"Escape":      "Exit",
			"GraveAccent": "Console",
		},
	}
)
