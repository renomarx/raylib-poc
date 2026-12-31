//go:generate mockgen -source=./map.go -destination=./map_mock_test.go -package=game
package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Map interface {
	CheckCollision(player *Player) bool
	IsClear(pos2d rl.Vector2) bool
	GetHeight(pos2d rl.Vector2) float32
	GetRandomValidPosition() rl.Vector3
}
