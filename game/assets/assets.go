package assets

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// Not concurrent-safe !
var (
	models          map[string]rl.Model
	modelAnimations map[string][]rl.ModelAnimation
	textures        map[string]rl.Texture2D
	images          map[string]*rl.Image
)

func init() {
	models = make(map[string]rl.Model)
	modelAnimations = make(map[string][]rl.ModelAnimation)
	textures = make(map[string]rl.Texture2D)
	images = make(map[string]*rl.Image)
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
