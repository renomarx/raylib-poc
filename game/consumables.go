package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type Consumables map[CellCoord][]Consumable

func NewConsumables() Consumables {
	return make(map[CellCoord][]Consumable)
}

func (c Consumables) Generate(number int, m Map, shader rl.Shader) {
	generated := 0
	// TODO: use Poisson Disk Sampling to generate a better repartition of consumables ?
	for generated < number {
		pos := m.GetRandomValidPosition()
		// TODO: eliminate if a consumable is already present too close: use cellCoord * 10 ?
		apple := NewApple(pos) // For now, only apples
		apple.Load(shader)
		cellCoord := CellCoord{
			X: int(pos.X),
			Z: int(pos.Z),
		}
		cell := c[cellCoord]
		c[cellCoord] = append(cell, apple)
		generated++
	}
}

type Consumable interface {
	GetPosition() rl.Vector3
	GetModel() rl.Model
	GetRadius() float32
	GetSizeScale() float32
	GetWeight() Grams
}

type Grams int

// APPLE
type Apple struct {
	pos       rl.Vector3
	model     rl.Model
	radius    float32
	sizeScale float32
	weight    Grams
}

func NewApple(pos rl.Vector3) *Apple {
	return &Apple{
		pos:       pos,
		radius:    0.1,
		sizeScale: 0.01,
		weight:    100,
	}
}

func (a *Apple) Load(shader rl.Shader) {
	a.model = assets.LoadModel("art/consumables/EverythingLibrary_Consumables_002_apple.glb")
	a.model.Materials.Shader = shader
}

func (a *Apple) GetPosition() rl.Vector3 {
	return a.pos
}

func (a *Apple) GetModel() rl.Model {
	return a.model
}

func (a *Apple) GetRadius() float32 {
	return a.radius
}

func (a *Apple) GetSizeScale() float32 {
	return a.sizeScale
}

func (a *Apple) GetWeight() Grams {
	return a.weight
}
