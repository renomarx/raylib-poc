package game

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type Map struct {
	Position rl.Vector3
	game     *Game

	// 3d objects
	Model   rl.Model
	texture rl.Texture2D

	// 2d objects
	Cubicmap rl.Texture2D
	Pixels   []color.RGBA
}

func NewMap() *Map {
	return &Map{}
}

func (m *Map) Load() {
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

func (m *Map) Unload() {
	rl.UnloadTexture(m.Cubicmap) // Unload cubicmap texture
	rl.UnloadTexture(m.texture)  // Unload map texture
	rl.UnloadModel(m.Model)      // Unload map model
}
