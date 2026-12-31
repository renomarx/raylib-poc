package game

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type MapBasic struct {
	Position rl.Vector3

	// 3d objects
	Model   rl.Model
	texture rl.Texture2D

	// 2d objects
	Cubicmap                 rl.Texture2D
	Pixels                   []color.RGBA
	PlayerCellX, PlayerCellY int
}

func NewBasicMap() *MapBasic {
	return &MapBasic{}
}

func (m *MapBasic) Load() {
	imMap := assets.LoadImage("art/terrain/cubicmap.png") // Load cubicmap image (RAM)
	m.Cubicmap = rl.LoadTextureFromImage(imMap)           // Convert image to texture to display (VRAM)
	mesh := rl.GenMeshCubicmap(*imMap, rl.NewVector3(1.0, 3.0, 1.0))
	m.Model = rl.LoadModelFromMesh(mesh)

	// NOTE: By default each cube is mapped to one part of texture atlas
	m.texture = assets.LoadTexture("art/terrain/cubicmap_atlas.png") // load map texture
	m.Model.Materials.GetMap(rl.MapDiffuse).Texture = m.texture      // Set map diffuse texture
	// Get map image data to be used for collision detectio
	m.Pixels = rl.LoadImageColors(imMap)
	rl.UnloadImage(imMap) // Unload image from RAM

	m.Position = rl.NewVector3(-16.0, 0.0, -8.0) // Set model position
}

func (m *MapBasic) CheckCollision(player *Player) bool {
	// Calculating the 2d coords
	playerPos2 := rl.NewVector2(player.Pos.X, player.Pos.Z)

	// Check player collision (we simplify to 2D collision detection)
	m.PlayerCellX = (int)(playerPos2.X - m.Position.X + 0.5)
	m.PlayerCellY = (int)(playerPos2.Y - m.Position.Z + 0.5)

	// Out-of-limits security check
	if m.PlayerCellX < 0 {
		m.PlayerCellX = 0
	} else if m.PlayerCellX >= int(m.Cubicmap.Width) {
		m.PlayerCellX = int(m.Cubicmap.Width) - 1
	}

	if m.PlayerCellY < 0 {
		m.PlayerCellY = 0
	} else if m.PlayerCellY >= int(m.Cubicmap.Height) {
		m.PlayerCellY = int(m.Cubicmap.Height) - 1
	}

	// Check map collisions using image data and player position
	// (just check player surrounding cells for collision)
	minYsurrounding := max(m.PlayerCellY-2, 0)
	maxYsurrounding := min(m.PlayerCellY+2, int(m.Cubicmap.Height))
	minXsurrounding := max(m.PlayerCellX-2, 0)
	maxXsurrounding := min(m.PlayerCellX+2, int(m.Cubicmap.Width))
	for y := minYsurrounding; y < maxYsurrounding; y++ {
		for x := minXsurrounding; x < maxXsurrounding; x++ {
			// Collision: white pixel, only check R channel
			if m.Pixels[y*int(m.Cubicmap.Width)+x].R == 255 &&
				(rl.CheckCollisionCircleRec(playerPos2, float32(player.Radius), rl.NewRectangle(float32(m.Position.X-0.5+float32(x)), float32(m.Position.Z-0.5+float32(y)), 1.0, 1.0))) {
				return true
			}
		}
	}

	return false
}

func (m *MapBasic) IsClear(pos2d rl.Vector2) bool {
	x := (int)(pos2d.X - m.Position.X + 0.5)
	y := (int)(pos2d.Y - m.Position.Z + 0.5)

	// Out-of-limits security check
	if x < 0 || x >= int(m.Cubicmap.Width) {
		return false
	}

	if y < 0 || y >= int(m.Cubicmap.Height) {
		return false
	}

	return m.Pixels[y*int(m.Cubicmap.Width)+x].R != 255
}

func (m *MapBasic) GetRandomValidPosition() rl.Vector3 {
	// Fixed position because we don't care
	return rl.NewVector3(-0.8, 0.5, -0.8)
}

func (m *MapBasic) GetHeight(pos2d rl.Vector2) float32 {
	// Ground is always on 0-level
	return 0
}

func (m *MapBasic) Unload() {
	rl.UnloadTexture(m.Cubicmap) // Unload cubicmap texture
	rl.UnloadTexture(m.texture)  // Unload map texture
	rl.UnloadModel(m.Model)      // Unload map model
}
