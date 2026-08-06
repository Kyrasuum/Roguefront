package app

import (
	"errors"
	"image"
	"log"
	"os"
	"time"

	"roguefront/internal/stage"

	"roguefront/pkg/config"
	"roguefront/pkg/input"
	"roguefront/pkg/res"
	"roguefront/pkg/ui/ebitenui"

	App "roguefront/pkg/app"
	pub_stage "roguefront/pkg/stage"

	"github.com/ebitengine/debugui"
	_ "github.com/ebitengine/hideconsole" // hides console on windows
	"github.com/hajimehoshi/ebiten/v2"
)

var ()

type app struct {
	gui      *ebitenui.Driver
	curStage pub_stage.Stage
	closer   chan bool

	debug   bool
	debugui debugui.DebugUI

	width  int
	height int
}

type StandardShutdown struct{}

func (StandardShutdown) Error() string { return "" }

// initialize app
func (a *app) init() error {
	a.closer = make(chan bool)
	a.curStage = nil
	a.gui = nil

	a.debug = false
	a.debugui = debugui.DebugUI{}

	a.width = 800
	a.height = 512

	App.CurApp = a

	return nil
}

// handle input
func (a *app) handleInput(dt int64) {
	input.HandleInput("App")
	if a.curStage != nil {
		a.curStage.OnInput(dt)
	}
}

// render cycle
func (a *app) Running() bool {
	return !ebiten.IsWindowBeingClosed()
}

// render cycle
func (a *app) Draw(screen *ebiten.Image) {
	a.gui.Draw(screen)
	if a.curStage != nil {
		a.curStage.Draw(screen)
	}
	if a.debug {
		a.debugui.Draw(screen)
	}
}

// handle resizing
func (a *app) onResize() {
	w, h := ebiten.WindowSize()

	// check for resize event
	if a.width != w || a.height != h {
		if a.curStage != nil {
			a.curStage.OnResize(w, h)
		}
		a.width = w
		a.height = h
	}
}

// handle window layout
func (a *app) Layout(outsideWidth, outsideHeight int) (int, int) {
	return a.width, a.height
}

// update cycle
func (a *app) Update() error {
	dt := time.Now().Unix()

	select {
	case <-a.closer:
		return StandardShutdown{}
	default:
		if !a.Running() {
			go a.Exit()
		} else if a.curStage != nil {
			dt = time.Now().Unix() - dt
			go a.onResize()
			if ebiten.IsFocused() {
				go a.handleInput(dt)
			}

			if _, err := a.debugui.Update(func(ctx *debugui.Context) error {
				ctx.Window("Console", image.Rect(0, 0, 320, 240), func(layout debugui.ContainerLayout) {
				})
				return nil
			}); err != nil {
				return err
			}
			// stage ui/update
			return a.curStage.Update(dt, a.gui)
		}
	}
	return nil
}

// get window width
func (a *app) GetWidth() int {
	return a.width
}

// get window height
func (a *app) GetHeight() int {
	return a.height
}

// main run loop for the app while running
func (a *app) run(debug bool) (err error) {
	// setup logging
	if debug {
		file, err := os.OpenFile("info.log", os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			log.Fatal(err)
		}
		defer file.Close()
		log.SetOutput(file)
	}
	log.SetFlags(log.Ldate | log.Ltime | log.Lshortfile)

	// load config
	err = config.InitConfigDir("")
	if err != nil {
		log.Fatal(err)
	}

	// input setup
	err = input.InitBindings()
	if err != nil {
		log.Fatal(err)
	}
	err = input.LoadConfigBindings()
	if err != nil {
		log.Fatal(err)
	}

	// initialize resources
	err = res.Init()
	if err != nil {
		return err
	}

	// setup exit
	exit := a.Exit
	err = input.RegisterAction("Exit", &exit, nil, true)
	if err != nil {
		return err
	}

	// setup console
	console := func() {
		a.debug = !a.debug
	}
	err = input.RegisterAction("Console", &console, nil, true)
	if err != nil {
		return err
	}

	// load first stage
	a.gui = ebitenui.New()
	menu := stage.MainMenu{}
	err = menu.Init()
	if err != nil {
		log.Fatal(err)
	}
	a.SetStage(&menu)

	// load window
	ebiten.SetWindowSize(a.width, a.height)
	ebiten.SetWindowTitle(config.AppName)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	if err := ebiten.RunGame(a); err != nil {
		if err, ok := errors.AsType[StandardShutdown](err); !ok {
			log.Fatal(err)
		}
	}

	return nil
}

// set  the currently active stage
func (a *app) SetStage(nextStage pub_stage.Stage) {
	if a.curStage != nil {
		a.curStage.OnRemove()
	}
	if nextStage != nil {
		a.curStage = nextStage
		a.curStage.OnAdd()
	}
}

// get the currently active stage in the app
func (a *app) GetStage() pub_stage.Stage {
	return a.curStage
}

// Exit the application
func (a *app) Exit() {
	if a.curStage != nil {
		a.curStage.OnRemove()
	}
	a.closer <- true
}

// start the application
func (a *app) Start(debug bool) error {
	return a.run(debug)
}

// create a new app
func NewApp() *app {
	a := &app{}
	err := a.init()
	if err != nil {
		log.Printf("ERR: %+v\n", err)
		return nil
	}
	return a
}
