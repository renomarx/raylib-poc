package graphics

import (
	"log"

	gui "github.com/gen2brain/raylib-go/raygui"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game"
)

func drawRestartButton(g *game.Game, camera *rl.Camera) {
	if rl.IsCursorHidden() {
		rl.EnableCursor()
	}
	rl.ClearBackground(rl.Black)
	if gui.Button(rl.NewRectangle(50, 150, 100, 40), "Restart") != 0 {
		log.Println("restart")
		g.Restart(camera)
		rl.DisableCursor()
	}
}

func drawMenu(g *game.Game, camera *rl.Camera) {
	if rl.IsCursorHidden() {
		rl.EnableCursor()
	}
	rl.ClearBackground(rl.Black)
	// only display Continue if the game has been run at least once
	offsetY := float32(150)
	if g.Launched {
		if gui.Button(rl.NewRectangle(50, offsetY, 100, 40), "Continue") != 0 {
			g.Running = true
		}
		offsetY += 50
	}
	if gui.Button(rl.NewRectangle(50, offsetY, 100, 40), "New game") != 0 {
		log.Println("new game")
		switch g.Launched {
		case true:
			g.Restart(camera)
		default:
			g.Start()
		}
	}
}
