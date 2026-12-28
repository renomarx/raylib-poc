package graphics

import (
	"fmt"

	gui "github.com/gen2brain/raylib-go/raygui"
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game"
)

func Draw(g *game.Game, camera *rl.Camera) {
	rl.BeginDrawing()
	rl.ClearBackground(rl.RayWhite)
	rl.BeginMode3D(*camera)

	switch m := g.GetMap().(type) {
	case *game.BasicMap:
		drawBasicMap(m)
	}
	drawPlayer(g.GetPlayer())
	drawMonsters(g.GetMonsters())

	rl.EndMode3D()

	switch m := g.GetMap().(type) {
	case *game.BasicMap:
		drawBasicMinimap(m, g.GetPlayer())
	}

	rl.DrawFPS(10, 10)

	if g.GetPlayer().Dead {
		if rl.IsCursorHidden() {
			rl.EnableCursor()
		}
		rl.ClearBackground(rl.Black)
		if gui.Button(rl.NewRectangle(50, 150, 100, 40), "Restart") != 0 {
			fmt.Println("Restart")
			g.Restart(camera)
			rl.DisableCursor()
		}
	}

	rl.EndDrawing()
}

func drawBasicMap(m *game.BasicMap) {
	rl.DrawModel(m.Model, m.Position, 1.0, rl.White) // Draw maze map
}

func drawPlayer(player *game.Player) {
	rl.DrawModel(player.Model, player.Pos, 0.2, rl.White)
}

func drawMonsters(monsters []*game.Monster) {
	for _, monster := range monsters {
		drawMonster(monster)
	}
}

func drawMonster(monster *game.Monster) {
	rl.DrawModel(monster.Model, monster.Pos, 0.2, rl.White) // Draw robot monster
}

func drawBasicMinimap(m *game.BasicMap, player *game.Player) {
	rl.DrawTextureEx(m.Cubicmap, rl.NewVector2(float32(rl.GetScreenWidth())-float32(m.Cubicmap.Width)*4.0-20, 20.0), 0.0, 4.0, rl.White)
	rl.DrawRectangleLines(int32(rl.GetScreenWidth())-m.Cubicmap.Width*4-20, 20, m.Cubicmap.Width*4, m.Cubicmap.Height*4, rl.Green)
	// Draw player position radar
	rl.DrawRectangle(int32(rl.GetScreenWidth()-int(m.Cubicmap.Width*4)-20+(m.PlayerCellX*4)), int32(20+m.PlayerCellY*4), 4, 4, rl.Red)
}
