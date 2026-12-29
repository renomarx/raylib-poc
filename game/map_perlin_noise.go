package game

import (
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type MapPerlinNoise struct {
	Size     rl.Vector3
	Position rl.Vector3

	// 3D objects
	Model   rl.Model
	Texture rl.Texture2D

	// 2D
	heightImg                *rl.Image
	ColoredImg               *rl.Image
	PlayerCellX, PlayerCellY int32

	// perliin noise algorithm
	width, depth     int
	offsetX, offsetY int
	scale            float32
	seaLevel         uint8
}

func NewMapPerlinNoise(terrainSize rl.Vector3) *MapPerlinNoise {
	return &MapPerlinNoise{
		Size:     terrainSize,
		Position: rl.NewVector3(-terrainSize.X/2, 0, -terrainSize.Z/2), // Center the terrain around (0, 0, 0)
		width:    256,
		depth:    256,
		offsetX:  rand.IntN(10000),
		offsetY:  rand.IntN(10000),
		scale:    4.0,
		seaLevel: 75,
	}
}

func (m *MapPerlinNoise) Load() {
	m.generatePerlinNoise()
}

func (m *MapPerlinNoise) CheckCollision(player *Player) bool {
	// Calculating the 2d coords
	playerPos2 := rl.NewVector2(player.Pos.X, player.Pos.Z)

	// Check player collision (we simplify to 2D collision detection)
	m.PlayerCellX = (int32)(playerPos2.X - m.Position.X + 0.5)
	m.PlayerCellY = (int32)(playerPos2.Y - m.Position.Z + 0.5)

	// TODO

	return false
}

func (m *MapPerlinNoise) IsClear(pos2d rl.Vector2) bool {
	// TODO
	return true
}

func (m *MapPerlinNoise) GetHeight(pos2d rl.Vector2) float32 {
	cellX := (pos2d.X - m.Position.X) * float32(m.heightImg.Width) / m.Size.X
	cellZ := (pos2d.Y - m.Position.Z) * float32(m.heightImg.Height) / m.Size.Z
	elevation := m.getElevation(int32(cellX), int32(cellZ))
	correspondingY := float32(elevation)

	return correspondingY * m.Size.Y / 256
}

func (m *MapPerlinNoise) Unload() {
	rl.UnloadImage(m.heightImg)
	rl.UnloadImage(m.ColoredImg)
	rl.UnloadTexture(m.Texture)
	rl.UnloadModel(m.Model)
}

func (m *MapPerlinNoise) getRandomValidPosition() rl.Vector3 {
	randomX := float32(rand.IntN(int(m.heightImg.Width)))
	randomZ := float32(rand.IntN(int(m.heightImg.Height)))
	elevation := m.getElevation(int32(randomX), int32(randomZ))
	correspondingY := float32(elevation)

	x := randomX * m.Size.X / float32(m.heightImg.Width)
	z := randomZ * m.Size.Z / float32(m.heightImg.Height)
	y := correspondingY * m.Size.Y / 256

	return rl.Vector3Add(rl.Vector3{X: x, Y: y, Z: z}, m.Position)
}

// generatePerlinNoise generates a perlin noise image and the corresponding terrain using levels of grey
func (m *MapPerlinNoise) generatePerlinNoise() {
	m.heightImg = rl.GenImagePerlinNoise(m.width, m.depth, m.offsetX, m.offsetY, m.scale)

	// 0. Gaussian blur softens 8-bit height steps into smooth rolling curves
	rl.ImageBlurGaussian(m.heightImg, 1)

	// 1. Paint biome colors BEFORE flattening so deep vs. shallow water keeps its gradient
	m.ColoredImg = m.createBiomeTextureImage()

	// 2. Flatten all pixels below waterLevel so the ocean surface is completely level
	m.flattenWater()

	// 3. Build mesh from the flattened heightmap
	mesh := rl.GenMeshHeightmap(*m.heightImg, m.Size)
	m.Model = rl.LoadModelFromMesh(mesh)

	m.Texture = rl.LoadTextureFromImage(m.ColoredImg)
	rl.SetMaterialTexture(m.Model.Materials, rl.MapDiffuse, m.Texture)
}

// flattenWater clamps all heightmap pixels below seaLevel to seaLevel.
func (m *MapPerlinNoise) flattenWater() {
	w := int(m.heightImg.Width)
	h := int(m.heightImg.Height)
	flatCol := rl.NewColor(m.seaLevel, m.seaLevel, m.seaLevel, 255)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if rl.GetImageColor(*m.heightImg, int32(x), int32(y)).R < m.seaLevel {
				rl.ImageDrawPixel(m.heightImg, int32(x), int32(y), flatCol)
			}
		}
	}
}

// createBiomeTextureImage maps grayscale height (0..255) to terrain colors.
func (m *MapPerlinNoise) createBiomeTextureImage() *rl.Image {
	w := int(m.heightImg.Width)
	h := int(m.heightImg.Height)
	colImg := rl.GenImageColor(w, h, rl.White)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			elevation := m.getElevation(int32(x), int32(y))

			var c rl.Color
			switch {
			case elevation < 45:
				c = rl.NewColor(30, 85, 165, 255) // Deep Water
			case elevation < m.seaLevel:
				c = rl.NewColor(55, 130, 210, 255) // Shallow Coastal Water
			case elevation < 92:
				c = rl.NewColor(215, 200, 145, 255) // Sand
			case elevation < 165:
				c = rl.NewColor(70, 150, 65, 255) // Grass
			case elevation < 210:
				c = rl.NewColor(115, 110, 105, 255) // Rock
			default:
				c = rl.NewColor(245, 248, 252, 255) // Snow
			}
			rl.ImageDrawPixel(colImg, int32(x), int32(y), c)
		}
	}
	return colImg
}

func (m *MapPerlinNoise) getElevation(x, y int32) uint8 {
	return rl.GetImageColor(*m.heightImg, int32(x), int32(y)).R
}
