package graphics

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game"
)

func Draw(g *game.Game, camera rl.Camera) {
	rl.BeginDrawing()
	rl.ClearBackground(rl.RayWhite)
	rl.BeginMode3D(camera)

	drawMap(g.GetMap())
	drawPlayer(g.GetPlayer())
	drawMonsters(g.GetMonsters())

	rl.EndMode3D()

	drawMinimap(g.GetMap(), g.GetPlayer())

	rl.DrawFPS(10, 10)

	rl.EndDrawing()
}

func drawMap(m *game.Map) {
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

func drawMinimap(m *game.Map, player *game.Player) {
	rl.DrawTextureEx(m.Cubicmap, rl.NewVector2(float32(rl.GetScreenWidth())-float32(m.Cubicmap.Width)*4.0-20, 20.0), 0.0, 4.0, rl.White)
	rl.DrawRectangleLines(int32(rl.GetScreenWidth())-m.Cubicmap.Width*4-20, 20, m.Cubicmap.Width*4, m.Cubicmap.Height*4, rl.Green)
	// Draw player position radar
	rl.DrawRectangle(int32(rl.GetScreenWidth()-int(m.Cubicmap.Width*4)-20+(player.CellX*4)), int32(20+player.CellY*4), 4, 4, rl.Red)
}
