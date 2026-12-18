package game

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Map struct {
	Position rl.Vector3
	game     *Game

	// 3d objects
	model   rl.Model
	texture rl.Texture2D

	// 2d objects
	Cubicmap rl.Texture2D
	Pixels   []color.RGBA
}

func NewMap() *Map {
	return &Map{}
}

func (m *Map) Load() {
	imMap := rl.LoadImage("art/terrain/cubicmap.png") // Load cubicmap image (RAM)
	m.Cubicmap = rl.LoadTextureFromImage(imMap)       // Convert image to texture to display (VRAM)
	mesh := rl.GenMeshCubicmap(*imMap, rl.NewVector3(1.0, 3.0, 1.0))
	m.model = rl.LoadModelFromMesh(mesh)

	// NOTE: By default each cube is mapped to one part of texture atlas
	m.texture = rl.LoadTexture("art/terrain/cubicmap_atlas.png") // load map texture
	m.model.Materials.GetMap(rl.MapDiffuse).Texture = m.texture  // Set map diffuse texture
	// Get map image data to be used for collision detectio
	m.Pixels = rl.LoadImageColors(imMap)
	rl.UnloadImage(imMap) // Unload image from RAM

	m.Position = rl.NewVector3(-16.0, 0.0, -8.0) // Set model position
}

func (m *Map) Draw(dt float32) {
	rl.DrawModel(m.model, m.Position, 1.0, rl.White) // Draw maze map
}

func (m *Map) DrawMinimap(dt float32) {
	rl.DrawTextureEx(m.Cubicmap, rl.NewVector2(float32(rl.GetScreenWidth())-float32(m.Cubicmap.Width)*4.0-20, 20.0), 0.0, 4.0, rl.White)
	rl.DrawRectangleLines(int32(rl.GetScreenWidth())-m.Cubicmap.Width*4-20, 20, m.Cubicmap.Width*4, m.Cubicmap.Height*4, rl.Green)
	// Draw player position radar
	rl.DrawRectangle(int32(rl.GetScreenWidth()-int(m.Cubicmap.Width*4)-20+(m.game.player.CellX*4)), int32(20+m.game.player.CellY*4), 4, 4, rl.Red)
}

func (m *Map) Unload() {
	rl.UnloadTexture(m.Cubicmap) // Unload cubicmap texture
	rl.UnloadTexture(m.texture)  // Unload map texture
	rl.UnloadModel(m.model)      // Unload map model
}
