package game

import (
	"image/color"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Map struct {
	Cubicmap rl.Texture2D
	Position rl.Vector3
	Pixels   []color.RGBA
}
