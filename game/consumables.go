package game

import (
	"fmt"
	"slices"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type Consumables map[CellCoord][]Consumable

type Consumable interface {
	GetPosition() rl.Vector3
	GetModel() rl.Model
	GetPicture() rl.Texture2D
	GetRadius() float32
	GetSizeScale() float32
	GetWeight() Grams
	Affect(player *Player)
}

type Grams int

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
		c.AddConsumable(apple)
		generated++
	}
}

func (cs Consumables) AddConsumable(c Consumable) {
	pos := c.GetPosition()
	cellCoord := CellCoord{
		X: int(pos.X),
		Z: int(pos.Z),
	}
	cell := cs[cellCoord]
	cs[cellCoord] = append(cell, c)
}

// DetectConsumable returns the index of the first consumable at reach and targeted by the camera
// if no consumable close enough, returns -1
func (c Consumables) DetectConsumable(pos2d rl.Vector2, radius float32, camera Camera) int {
	cellCoord := CellCoord{
		X: int(pos2d.X),
		Z: int(pos2d.Y),
	}
	consumablesAround, exists := c[cellCoord]
	if !exists {
		return -1
	}
	for i, consumable := range consumablesAround {
		if isPointTargeted(camera, consumable.GetPosition()) && rl.CheckCollisionCircles(pos2D(consumable.GetPosition()), consumable.GetRadius(), pos2d, radius) {
			return i
		}
	}

	return -1
}

func (c Consumables) RemoveConsumable(pos2d rl.Vector2, idx int) (Consumable, error) {
	cellCoord := CellCoord{
		X: int(pos2d.X),
		Z: int(pos2d.Y),
	}
	consumablesAround, exists := c[cellCoord]
	if !exists {
		return nil, fmt.Errorf("consumable does not exists for pos %v at idx %d", pos2d, idx)
	}
	if idx < 0 || idx > len(consumablesAround) {
		return nil, fmt.Errorf("consumables index out of bounds for pos %v at idx %d", pos2d, idx)
	}
	consumable := consumablesAround[idx]
	consumablesAround = slices.Delete(consumablesAround, idx, idx+1)
	c[cellCoord] = consumablesAround

	return consumable, nil
}

// APPLE
type Apple struct {
	pos       rl.Vector3
	model     rl.Model
	picture   rl.Texture2D
	radius    float32
	sizeScale float32
	weight    Grams
}

func NewApple(pos rl.Vector3) *Apple {
	return &Apple{
		pos:       pos,
		radius:    0.2,
		sizeScale: 0.01,
		weight:    100,
	}
}

func (a *Apple) Load(shader rl.Shader) {
	a.model = assets.LoadModel("art/consumables/EverythingLibrary_Consumables_002_apple.glb")
	// TODO: load the texture and affect it to the model
	// a.model.GetMaterials()[1].GetMap(rl.MapDiffuse).Texture = a.texture
	a.model.Materials.Shader = shader
	a.picture = assets.LoadTexture("art/consumables/apple.png")
}

func (a *Apple) GetPosition() rl.Vector3 {
	return a.pos
}

func (a *Apple) GetModel() rl.Model {
	return a.model
}

func (a *Apple) GetPicture() rl.Texture2D {
	return a.picture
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

func (a *Apple) Affect(player *Player) {
	player.Health = min(player.MaxHealth, player.Health+20)
}
