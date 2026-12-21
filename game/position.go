package game

import rl "github.com/gen2brain/raylib-go/raylib"

func pos2D(pos rl.Vector3) rl.Vector2 {
	return rl.NewVector2(pos.X, pos.Z)
}
