package stage

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"roguefront/pkg/input"
	"roguefront/pkg/ui/ebitenui"

	ui "github.com/hajimehoshi/ebiten/v2"
)

var ()

type Game struct {
}

// initialize game object
func (g *Game) Init() error {
	if g == nil {
		return fmt.Errorf("Invalid stage")
	}

	return nil
}

// render hook
func (g *Game) Draw(screen *ui.Image) {
	if g == nil {
		return
	}
}

// handle resize event
func (g *Game) OnResize(w int, h int) {
	if g == nil {
		return
	}
}

// handle update cycle
func (g *Game) Update(dt int64, driver *ebitenui.Driver) error {
	if g == nil {
		return fmt.Errorf("Invalid stage")
	}
	return nil
}

// handle player input
func (g *Game) OnInput(dt int64) {
	if g == nil {
		return
	}
	input.HandleInput("Game")
}

// handle add event
func (g *Game) OnAdd() {
	if g == nil {
		return
	}
}

// handle remove event
func (g *Game) OnRemove() {
	if g == nil {
		return
	}
}

func (g *Game) Save(path string) error {
	if g == nil {
		return fmt.Errorf("Game is nil")
	}
	// Marshall the save
	data, err := json.Marshal(*g)
	if err != nil {
		return err
	}

	// Save the save file
	return os.WriteFile(path, data, 0644)
}

func (g *Game) Load(path string) error {
	// Load the save file
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	// Unmarshall the save
	return json.Unmarshal(data, g)
}
