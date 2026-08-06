package stage

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"os"

	"roguefront/pkg/app"
	"roguefront/pkg/input"
	"roguefront/pkg/lmath"
	"roguefront/pkg/res"
	"roguefront/pkg/ui"
	"roguefront/pkg/ui/ebitenui"

	"github.com/hajimehoshi/ebiten/v2"
)

var ()

type Game struct {
	tilesImage *ebiten.Image
	cam        lmath.Vec3
}

// initialize game object
func (g *Game) Init() error {
	if g == nil {
		return fmt.Errorf("Invalid stage")
	}

	g.cam = lmath.Vec3{X: 0, Y: 0, Z: 0}

	img, err := res.GetRes("tex/tile.png", image.RGBA{})
	if err != nil {
		return err
	}
	g.tilesImage = ebiten.NewImageFromImage(img)

	return nil
}

// render hook
func (g *Game) Draw(screen *ebiten.Image) {
	if g == nil || g.tilesImage == nil {
		return
	}
	screenWidth, screenHeight := screen.Size()
	imageWidth, imageHeight := g.tilesImage.Size()

	const tileNum = 10.0
	tileSize := min(
		float64(screenWidth)/tileNum,
		float64(screenHeight)/tileNum,
	)

	screenCenterX := float64(screenWidth) / 2
	screenCenterY := float64(screenHeight) / 2
	screenX := screenCenterX + float64(-g.cam.X)*tileSize - tileSize/2
	screenY := screenCenterY + float64(-g.cam.Y)*tileSize - tileSize/2

	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(
		tileSize/float64(imageWidth),
		tileSize/float64(imageHeight),
	)
	op.GeoM.Translate(screenX, screenY)

	screen.DrawImage(g.tilesImage, op)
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

	speed := 0.1
	if input.Actions["MoveFast"].Pressed {
		speed *= 2
	}
	if input.Actions["MoveRight"].Pressed {
		g.cam.X += speed
	}
	if input.Actions["MoveLeft"].Pressed {
		g.cam.X -= speed
	}
	if input.Actions["MoveForward"].Pressed {
		g.cam.Y -= speed
	}
	if input.Actions["MoveBackward"].Pressed {
		g.cam.Y += speed
	}

	height := app.CurApp.GetHeight()
	width := app.CurApp.GetWidth()
	driver.Update(width, height,
		ui.SingleWindow().Layout(
			ui.Row(
				ui.Label("Test"),
			),
		),
	)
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
