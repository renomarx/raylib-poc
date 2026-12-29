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
	ColoredImg               *rl.Image
	PlayerCellX, PlayerCellY int32

	// perliin noise algorithm
	width, depth     int
	offsetX, offsetY int
	scale            float32
	waterLevel       uint8
}

func NewMapPerlinNoise(size, pos rl.Vector3) *MapPerlinNoise {
	return &MapPerlinNoise{
		Position:   pos,
		Size:       size,
		width:      256,
		depth:      256,
		offsetX:    rand.IntN(10000),
		offsetY:    rand.IntN(10000),
		scale:      4.0,
		waterLevel: 75,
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

func (m *MapPerlinNoise) Unload() {
	rl.UnloadImage(m.ColoredImg)
	rl.UnloadTexture(m.Texture)
	rl.UnloadModel(m.Model)
}

// generatePerlinNoise generates a perlin noise image and the corresponding terrain using levels of grey
func (m *MapPerlinNoise) generatePerlinNoise() {
	heightImg := rl.GenImagePerlinNoise(m.width, m.depth, m.offsetX, m.offsetY, m.scale)
	defer rl.UnloadImage(heightImg)

	// 0. Gaussian blur softens 8-bit height steps into smooth rolling curves
	rl.ImageBlurGaussian(heightImg, 1)

	// 1. Paint biome colors BEFORE flattening so deep vs. shallow water keeps its gradient
	m.ColoredImg = m.createBiomeTextureImage(heightImg)

	// 2. Flatten all pixels below waterLevel so the ocean surface is completely level
	m.flattenWater(heightImg, m.waterLevel)

	// 3. Build mesh from the flattened heightmap
	mesh := rl.GenMeshHeightmap(*heightImg, m.Size)
	m.Model = rl.LoadModelFromMesh(mesh)

	m.Texture = rl.LoadTextureFromImage(m.ColoredImg)
	rl.SetMaterialTexture(m.Model.Materials, rl.MapDiffuse, m.Texture)
}

// flattenWater clamps all heightmap pixels below seaLevel to seaLevel.
func (m *MapPerlinNoise) flattenWater(heightImg *rl.Image, seaLevel uint8) {
	w := int(heightImg.Width)
	h := int(heightImg.Height)
	flatCol := rl.NewColor(seaLevel, seaLevel, seaLevel, 255)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if rl.GetImageColor(*heightImg, int32(x), int32(y)).R < seaLevel {
				rl.ImageDrawPixel(heightImg, int32(x), int32(y), flatCol)
			}
		}
	}
}

// createBiomeTextureImage maps grayscale height (0..255) to terrain colors.
func (m *MapPerlinNoise) createBiomeTextureImage(heightImg *rl.Image) *rl.Image {
	w := int(heightImg.Width)
	h := int(heightImg.Height)
	colImg := rl.GenImageColor(w, h, rl.White)

	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			elevation := rl.GetImageColor(*heightImg, int32(x), int32(y)).R

			var c rl.Color
			switch {
			case elevation < 45:
				c = rl.NewColor(30, 85, 165, 255) // Deep Water
			case elevation < m.waterLevel:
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
