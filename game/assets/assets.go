// assets package: used to load assets once (with cache). BUGGY
//
// TODO: refacto this package because:
//   - assets loaded cannot be unloaded properly (just use rl.UnLoad..., generating seg faults if loaded again)
//   - Reset function do not unload remaining assets, staying in VRAM until the program dies
//   - Not concurrent-safe !
package assets

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	models          map[string]rl.Model
	modelAnimations map[string][]rl.ModelAnimation
	textures        map[string]rl.Texture2D
	images          map[string]*rl.Image
)

func init() {
	_init()
}

func _init() {
	models = make(map[string]rl.Model)
	modelAnimations = make(map[string][]rl.ModelAnimation)
	textures = make(map[string]rl.Texture2D)
	images = make(map[string]*rl.Image)
}

// Clear all caches (do not unload assets)
func Reset() {
	_init()
}

// Unload all assets, then reset cache
func Unload() {
	for _, model := range models {
		if rl.IsModelValid(model) {
			rl.UnloadModel(model)
		}
	}
	for _, anims := range modelAnimations {
		rl.UnloadModelAnimations(anims)
	}
	for _, tex := range textures {
		rl.UnloadTexture(tex)
	}
	for _, img := range images {
		rl.UnloadImage(img)
	}
	Reset()
}

// LoadModel - Load model from files (meshes and materials), with cache
func LoadModel(filename string) rl.Model {
	model, exists := models[filename]
	if exists {
		return model
	}
	model = rl.LoadModel(filename)
	models[filename] = model
	return model
}

// LoadModelAnimations - Load model animations from file, with cache
func LoadModelAnimations(filename string) []rl.ModelAnimation {
	anims, exists := modelAnimations[filename]
	if exists {
		return anims
	}
	anims = rl.LoadModelAnimations(filename)
	modelAnimations[filename] = anims
	return anims
}

// LoadTexture - Load texture from file into GPU memory (VRAM), with cache
func LoadTexture(filename string) rl.Texture2D {
	texture, exists := textures[filename]
	if exists {
		return texture
	}
	texture = rl.LoadTexture(filename)
	textures[filename] = texture
	return texture
}

// LoadImage - Load image from file into CPU memory (RAM), with cache
func LoadImage(filename string) *rl.Image {
	image, exists := images[filename]
	if exists {
		return image
	}
	image = rl.LoadImage(filename)
	images[filename] = image
	return image
}
