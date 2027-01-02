package graphics

import (
	"fmt"
	"image/color"
	"log"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game"
)

func Draw(g *game.Game, camera *rl.Camera) {
	rl.BeginDrawing()

	switch {
	case g.Running && g.GetPlayer().Dead:
		drawRestartButton(g, camera)
	case g.Running:
		drawGame(g, camera)
	default:
		drawMenu(g, camera)
	}

	rl.DrawFPS(10, 10)

	rl.EndDrawing()
}

func drawGame(g *game.Game, camera *rl.Camera) {
	if !rl.IsCursorHidden() {
		rl.DisableCursor() // Locking the cursor to enable camera control with mouse
	}
	rl.ClearBackground(rl.NewColor(140, 190, 240, 255))
	rl.BeginMode3D(*camera)

	sunVisualPos := rl.Vector3Scale(g.GetLight().Direction, -55.0)
	rl.DrawSphere(sunVisualPos, 2.0, rl.Gold)

	switch m := g.GetMap().(type) {
	case *game.MapBasic:
		drawBasicMap(m)
	case *game.MapPerlinNoise:
		drawMapPerlinNoise(m)
	}
	drawPlayer(g.GetPlayer())
	drawMonsters(g.GetMonsters())

	drawConsumables(g.Consumables)

	rl.EndMode3D()

	switch m := g.GetMap().(type) {
	case *game.MapBasic:
		drawBasicMinimap(m)
	case *game.MapPerlinNoise:
		drawMinimapPerlinNoise(m, g.GetPlayer())
	}

	drawPlayerHealthAndStamina(g.GetPlayer())
	drawPlayerBag(g.GetPlayer())
	drawPlayerSkills(g.GetPlayer())
}

func drawBasicMap(m *game.MapBasic) {
	rl.DrawModel(m.Model, m.Position, 1.0, rl.White) // Draw maze map
}

func drawMapPerlinNoise(m *game.MapPerlinNoise) {
	rl.DrawModel(m.Model, m.Position, 1.0, rl.White) // Draw maze map
	// Draw trees
	for _, trees := range m.Trees {
		for _, tree := range trees {
			rl.DrawModel(tree.Model, tree.Pos, 1, rl.White)
		}
	}
}

func drawPlayer(player *game.Player) {
	rl.UpdateModelAnimation(player.Model, player.GetCurrentAnim(), float32(player.GetAnimCurrentFrame()))
	rl.DrawModel(player.Model, player.Pos, 0.2, rl.White)
}

func drawMonsters(monsters []*game.Monster) {
	for _, monster := range monsters {
		drawMonster(monster)
	}
}

func drawMonster(monster *game.Monster) {
	// As the monster Model is shard in VRAM, we must call UpdateModelAnimations right before drawing,
	// because using UpdateModelAnimations modifies the underlying vertex/bone data of the shared Model
	rl.UpdateModelAnimation(monster.Model, monster.GetCurrentAnim(), float32(monster.GetAnimCurrentFrame()))
	rl.DrawModel(monster.Model, monster.Pos, 0.2, rl.White) // Draw robot monster
}

func drawConsumables(consumables game.Consumables) {
	for _, cellConsumables := range consumables {
		for _, consumable := range cellConsumables {
			switch c := consumable.(type) {
			case *game.Apple:
				drawApple(c)
			default:
				log.Printf("[WARNING] renderer: not supported consumable %v", c)
			}
		}
	}
}

func drawApple(apple *game.Apple) {
	redApple := color.RGBA{R: 199, G: 55, B: 47, A: 255}
	rl.DrawModel(apple.GetModel(), apple.GetPosition(), apple.GetSizeScale(), redApple)
}

func drawBasicMinimap(m *game.MapBasic) {
	rl.DrawTextureEx(m.Cubicmap, rl.NewVector2(float32(rl.GetScreenWidth())-float32(m.Cubicmap.Width)*4.0-20, 20.0), 0.0, 4.0, rl.White)
	rl.DrawRectangleLines(int32(rl.GetScreenWidth())-m.Cubicmap.Width*4-20, 20, m.Cubicmap.Width*4, m.Cubicmap.Height*4, rl.Green)
	// Draw player position radar
	rl.DrawRectangle(int32(rl.GetScreenWidth()-int(m.Cubicmap.Width*4)-20+(m.PlayerCellX*4)), int32(20+m.PlayerCellY*4), 4, 4, rl.Red)
}

func drawMinimapPerlinNoise(m *game.MapPerlinNoise, player *game.Player) {
	playerCellX := (int32)(player.Pos.X - m.Position.X + 0.5)
	playerCellY := (int32)(player.Pos.Z - m.Position.Z + 0.5)

	scale := float32(0.5)
	minimapWidth := float32(m.Texture.Width) * scale
	minimapPosX := rl.GetScreenWidth() - int(minimapWidth) - 20
	minimapHeight := float32(m.Texture.Height) * scale
	playerX := float32(playerCellX) * scale
	playerY := float32(playerCellY) * scale
	playerRadarSize := int32(4)

	rl.DrawTextureEx(m.Texture, rl.NewVector2(float32(minimapPosX), 20.0), 0.0, scale, rl.White)
	rl.DrawRectangleLines(int32(minimapPosX), 20, int32(minimapWidth), int32(minimapHeight), rl.Black)
	// Draw player position radar
	rl.DrawRectangle(int32(minimapPosX)+int32(playerX)*playerRadarSize, 20+int32(playerY)*playerRadarSize, playerRadarSize, playerRadarSize, rl.Red)
}

func drawPlayerHealthAndStamina(player *game.Player) {
	screenHeight := rl.GetScreenHeight()
	posY := int32(screenHeight - 20)
	scale := max(1, int32(screenHeight/1000))

	// Health
	maxHealthHeight := int32(player.MaxHealth) * scale
	healthHeight := int32(player.Health) * scale
	// Rectangles are drawn from left-top corner
	rl.DrawRectangle(20, posY-maxHealthHeight, 20, maxHealthHeight, rl.Orange)
	rl.DrawRectangle(20, posY-healthHeight, 20, healthHeight, rl.Red)

	// Stamina
	maxStaminaHeight := int32(player.MaxStamina) * scale
	staminaHeight := int32(player.Stamina) * scale
	// Rectangles are drawn from left-top corner
	rl.DrawRectangle(60, posY-maxStaminaHeight, 20, maxStaminaHeight, rl.SkyBlue)
	rl.DrawRectangle(60, posY-staminaHeight, 20, staminaHeight, rl.DarkBlue)
}

func drawPlayerBag(player *game.Player) {
	screenHeight := rl.GetScreenHeight()
	screenWitdh := rl.GetScreenWidth()
	posX := int32(screenWitdh) - 20
	posY := int32(screenHeight) - 20

	size := player.Bag.Capacity
	bagWidth := int32(200)
	itemWidth := int32(40)
	itemHeight := int32(40)
	bagHeight := int32(math.Ceil(float64(size)/float64(bagWidth/itemWidth))) * itemHeight

	transparentGray := rl.LightGray
	transparentGray.A = 64
	// Rectangles are drawn from left-top corner
	rl.DrawRectangle(posX-bagWidth, posY-bagHeight, bagWidth, bagHeight, transparentGray)
	offsetX := int32(0)
	offsetY := int32(0)
	for idx, consumable := range player.Bag.Consumables {
		// Draw item
		imgWidth := consumable.GetPicture().Width
		scale := float32(itemWidth) / float32(imgWidth)
		rl.DrawTextureEx(consumable.GetPicture(), rl.Vector2{X: float32(posX - bagWidth + offsetX), Y: float32(posY - bagHeight + offsetY)}, 0, scale, rl.White)

		// Draw cursor
		if idx == player.BagIndex {
			rl.DrawRectangleLines(posX-bagWidth+offsetX, posY-bagHeight+offsetY, itemWidth, itemHeight, rl.Green)
		}

		offsetX += itemWidth
		if (int32(idx+1)*itemWidth)%bagWidth == 0 {
			offsetY += itemHeight
			offsetX = 0
		}
	}
}

func drawPlayerSkills(player *game.Player) {
	screenHeight := rl.GetScreenHeight()
	screenWitdh := rl.GetScreenWidth()

	skillsWitdh := int32(150)
	skillsHeight := int32(200)

	posX := int32(screenWitdh) - 20 - skillsWitdh
	posY := (int32(screenHeight) / 2)

	transparentGray := rl.LightGray
	transparentGray.A = 64
	// Rectangles are drawn from left-top corner
	rl.DrawRectangle(posX, posY, skillsWitdh, skillsHeight, transparentGray)

	drawSkill(player.Endurance, "Endurance", rl.Purple, posX+20, posY+20)
	drawSkill(player.Endurance, "Strength", rl.Purple, posX+20, posY+80)

}

func drawSkill(s *game.Skill, name string, cl color.RGBA, offsetX, offsetY int32) {
	scale := float32(150 / game.SkillLevelMax)
	skillMaxLevel := int32(float32(game.SkillLevelMax) * scale)
	skillLevel := int32(float32(s.Level) * scale)
	skillCurrentLevel := int32(float32(s.CurrentLevel) * scale)
	// Rectangles are drawn from left-top corner
	rl.DrawText(fmt.Sprintf(name+": %d", s.CurrentLevel), offsetX, offsetY, 16, cl)
	offsetY += 25
	maxLevelCl := cl
	maxLevelCl.A = 64
	rl.DrawRectangle(offsetX, offsetY, skillMaxLevel, 20, maxLevelCl)
	levelCl := cl
	levelCl.A = 128
	rl.DrawRectangle(offsetX, offsetY, skillLevel, 20, levelCl)
	rl.DrawRectangle(offsetX, offsetY, skillCurrentLevel, 20, cl)
}
