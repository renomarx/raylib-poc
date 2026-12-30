package game

import (
	"math/rand/v2"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type Tree struct {
	Pos    rl.Vector3
	Model  rl.Model
	Radius float32
}

func NewTree(pos rl.Vector3) *Tree {
	return &Tree{
		Pos:    pos,
		Radius: 0.2, // TODO: adapt depending on models ?
	}
}

func (t *Tree) Load(shader rl.Shader) {
	treeModels := []string{
		"BirchTree_1.gltf",
		"BirchTree_2.gltf",
		"BirchTree_3.gltf",
		"BirchTree_4.gltf",
		"BirchTree_5.gltf",
		"DeadTree_1.gltf",
		"DeadTree_2.gltf",
		"DeadTree_3.gltf",
		"DeadTree_4.gltf",
		"DeadTree_5.gltf",
		"DeadTree_6.gltf",
		"DeadTree_7.gltf",
		"DeadTree_8.gltf",
		"DeadTree_9.gltf",
		"DeadTree_10.gltf",
	}
	r := rand.IntN(len(treeModels))
	t.Model = assets.LoadModel("art/terrain/nature/" + treeModels[r])
	t.Model.Materials.Shader = shader
}

func (t *Tree) Unload() {
	assets.UnloadModel(t.Model)
}
