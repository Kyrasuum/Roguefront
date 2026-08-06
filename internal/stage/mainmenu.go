package stage

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"

	"roguefront/pkg/app"
	"roguefront/pkg/config"
	"roguefront/pkg/input"
	"roguefront/pkg/ui"
	"roguefront/pkg/ui/ebitenui"

	"github.com/hajimehoshi/ebiten/v2"
)

var ()

type MainMenu struct {
}

func (s *MainMenu) Init() error {
	if s == nil {
		return fmt.Errorf("Invalid stage")
	}

	err := s.Load(config.ConfigDir + "/" + "settings.json")
	if err != nil {
		return err
	}
	return s.DetectSettings()
}

func (s *MainMenu) Draw(screen *ebiten.Image) {
	if s == nil {
		return
	}
}

func (s *MainMenu) OnResize(w int, h int) {
	if s == nil {
		return
	}
}

func (s *MainMenu) Update(dt int64, driver *ebitenui.Driver) error {
	if s == nil {
		return fmt.Errorf("Invalid stage")
	}
	height := app.CurApp.GetHeight()
	width := app.CurApp.GetWidth()
	driver.Update(width, height,
		ui.SingleWindow().Layout(
			ui.Row(
				ui.HSpacer(width/2-115),
				ui.Column(
					ui.Spacer(height/2-110),
					ui.Button("New Game").ID("newgame").Size(200, 50).OnClick(func() { go s.NewGame() }),
					ui.Button("Continue Game").ID("continue").Size(200, 50).OnClick(func() {}),
					ui.Button("Exit Game").ID("exit").Size(200, 50).OnClick(func() { go app.CurApp.Exit() }),
					ui.Spacer(height/2-110),
				),
				ui.HSpacer(width/2-115),
			),
		),
	)
	return nil
}

func (s *MainMenu) OnInput(dt int64) {
	if s == nil {
		return
	}
	input.HandleInput("MainMenu")
}

func (s *MainMenu) OnAdd() {
	if s == nil {
		return
	}
}

func (s *MainMenu) OnRemove() {
	if s == nil {
		return
	}
}

func (s *MainMenu) NewGame() {
	if s == nil {
		return
	}

	game := Game{}
	err := game.Init()
	if err != nil {
		log.Printf("%+v", err)
		return
	}

	err = s.Load(config.ConfigDir + "/" + "settings.json")
	if err != nil {
		log.Printf("%+v", err)
		return
	}
	app.CurApp.SetStage(&game)
}

func (s *MainMenu) LoadGame(file string) {
	if s == nil {
		return
	}

	game := Game{}
	err := game.Init()
	if err != nil {
		log.Printf("%+v", err)
		return
	}

	err = game.Load(file)
	if err != nil {
		log.Printf("%+v", err)
		return
	}

	err = s.Load(config.ConfigDir + "/" + "settings.json")
	if err != nil {
		log.Printf("%+v", err)
		return
	}
	app.CurApp.SetStage(&game)
}

func (s *MainMenu) Load(path string) error {
	if s == nil {
		return fmt.Errorf("MainMenu is nil")
	}

	// Load the settings file
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}

	// Unmarshall the settings
	return json.Unmarshal(data, s)
}

func (s *MainMenu) Save(path string) error {
	if s == nil {
		return fmt.Errorf("MainMenu is nil")
	}
	// Marshall the settings
	data, err := json.Marshal(*s)
	if err != nil {
		return err
	}

	// Save the settings file
	return os.WriteFile(path, data, 0644)
}

func (s *MainMenu) DetectSettings() error {
	if s == nil {
		return fmt.Errorf("MainMenu is nil")
	}

	return nil
}
