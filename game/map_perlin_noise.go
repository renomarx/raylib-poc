package game

import (
	"log"
	"math"
	"math/rand/v2"
	"unsafe"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type MapPerlinNoise struct {
	Size     rl.Vector3
	Position rl.Vector3

	// 3D objects
	Model   rl.Model
	Texture rl.Texture2D

	// 2D
	heightImg  *rl.Image
	ColoredImg *rl.Image

	// perlin noise algorithm
	width, depth     int
	offsetX, offsetY int
	scale            float32
	deepWaterLimit   uint8
	seaLevel         uint8
	sandLimit        uint8
	grassLimit       uint8
	rockLimit        uint8

	// Objects on the world
	Trees         map[CellCoord][]Tree
	forestDensity int
}

type CellCoord struct {
	X, Z int
}

func NewMapPerlinNoise(terrainSize rl.Vector3) *MapPerlinNoise {
	return &MapPerlinNoise{
		Size:           terrainSize,
		Position:       rl.NewVector3(-terrainSize.X/2, 0, -terrainSize.Z/2), // Center the terrain around (0, 0, 0)
		width:          256,
		depth:          256,
		offsetX:        rand.IntN(10000),
		offsetY:        rand.IntN(10000),
		scale:          4.0,
		deepWaterLimit: 45,
		seaLevel:       75,
		sandLimit:      92,
		grassLimit:     165,
		rockLimit:      210,
		Trees:          make(map[CellCoord][]Tree),
		forestDensity:  10,
	}
}

func (m *MapPerlinNoise) Load(shader rl.Shader) {
	m.generatePerlinNoise(shader)
	m.generateTrees(shader)
}

func (m *MapPerlinNoise) CheckCollision(player *Player) bool {
	// Check player collision (we simplify to 2D collision detection)
	return m.checkCollision2D(pos2D(player.Pos), player.Radius)
}

func (m *MapPerlinNoise) checkCollision2D(pos2d rl.Vector2, radius float32) bool {
	cellCoord := CellCoord{
		X: int(pos2d.X),
		Z: int(pos2d.Y),
	}
	treesAround, exists := m.Trees[cellCoord]
	if !exists {
		return false
	}
	for _, tree := range treesAround {
		if rl.CheckCollisionCircles(pos2D(tree.Pos), tree.Radius, pos2d, radius) {
			return true
		}
	}

	return false
}

func (m *MapPerlinNoise) IsClear(pos2d rl.Vector2) bool {
	return !m.checkCollision2D(pos2d, 0.3) // arbitrary minimal radius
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
	for _, trees := range m.Trees {
		for _, tree := range trees {
			tree.Unload()
		}
	}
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
func (m *MapPerlinNoise) generatePerlinNoise(shader rl.Shader) {
	m.heightImg = rl.GenImagePerlinNoise(m.width, m.depth, m.offsetX, m.offsetY, m.scale)

	// 0. Gaussian blur softens 8-bit height steps into smooth rolling curves
	rl.ImageBlurGaussian(m.heightImg, 1)

	// 1. Paint biome colors BEFORE flattening so deep vs. shallow water keeps its gradient
	m.ColoredImg = m.createBiomeTextureImage()

	// 2. Flatten all pixels below waterLevel so the ocean surface is completely level
	m.flattenWater()

	// 3. Build mesh from the flattened heightmap
	mesh := rl.GenMeshHeightmap(*m.heightImg, m.Size)

	// 4. Average normals of shared vertices BEFORE uploading to GPU
	smoothMeshNormals(&mesh)

	m.Model = rl.LoadModelFromMesh(mesh)
	m.Model.Materials.Shader = shader

	m.Texture = rl.LoadTextureFromImage(m.ColoredImg)
	rl.SetTextureFilter(m.Texture, rl.FilterBilinear)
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
			case elevation < m.deepWaterLimit:
				c = rl.NewColor(30, 85, 165, 255) // Deep Water
			case elevation < m.seaLevel:
				c = rl.NewColor(55, 130, 210, 255) // Shallow Coastal Water
			case elevation < m.sandLimit:
				c = rl.NewColor(215, 200, 145, 255) // Sand
			case elevation < m.grassLimit:
				c = rl.NewColor(70, 150, 65, 255) // Grass
			case elevation < m.rockLimit:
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

// smoothMeshNormals averages vertex normals for vertices sharing the exact same 3D position.
func smoothMeshNormals(mesh *rl.Mesh) {
	if mesh.Vertices == nil || mesh.Normals == nil || mesh.VertexCount == 0 {
		return
	}

	count := int(mesh.VertexCount) * 3
	verts := unsafe.Slice(mesh.Vertices, count)
	norms := unsafe.Slice(mesh.Normals, count)

	type posKey struct {
		x, y, z int32
	}
	quantize := func(v float32) int32 {
		return int32(math.Round(float64(v) * 10000.0))
	}

	// Accumulate normals per shared 3D position
	accum := make(map[posKey][3]float32, count/6)
	for i := 0; i < count; i += 3 {
		key := posKey{quantize(verts[i]), quantize(verts[i+1]), quantize(verts[i+2])}
		n := accum[key]
		n[0] += norms[i]
		n[1] += norms[i+1]
		n[2] += norms[i+2]
		accum[key] = n
	}

	// Normalize accumulated vectors
	for k, n := range accum {
		length := float32(math.Sqrt(float64(n[0]*n[0] + n[1]*n[1] + n[2]*n[2])))
		if length > 1e-6 {
			accum[k] = [3]float32{n[0] / length, n[1] / length, n[2] / length}
		}
	}

	// Write smoothed normals back to CPU slice
	for i := 0; i < count; i += 3 {
		key := posKey{quantize(verts[i]), quantize(verts[i+1]), quantize(verts[i+2])}
		n := accum[key]
		norms[i] = n[0]
		norms[i+1] = n[1]
		norms[i+2] = n[2]
	}

	// Force upload of the updated normals buffer (VBO index 2 = normals in raylib)
	if mesh.VboID != nil {
		byteSize := count * 4 // 4 bytes per float32
		rl.UpdateMeshBuffer(*mesh, 2, unsafe.Slice((*byte)(unsafe.Pointer(mesh.Normals)), byteSize), 0)
	}
}

func (m *MapPerlinNoise) generateTrees(shader rl.Shader) {
	treesGenerated := 0
	// TODO: use Poisson Disk Sampling to generate a better repartition of trees ?
	for treesGenerated < m.forestDensity {
		pos := m.getRandomValidPosition()
		elevation := uint8(pos.Y * 256 / m.Size.Y)
		// eliminate if not grass land
		if elevation >= m.grassLimit || elevation < m.sandLimit {
			continue
		}
		// TODO: eliminate if a tree is already present too close: use cellCoord * 10 ?
		tree := NewTree(pos)
		tree.Load(shader)
		cellCoord := CellCoord{
			X: int(pos.X),
			Z: int(pos.Z),
		}
		treesCell := m.Trees[cellCoord]
		m.Trees[cellCoord] = append(treesCell, *tree)
		log.Printf("tree generated on %v with elevation %v", pos, elevation)
		treesGenerated++
	}
}
