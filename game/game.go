package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Game struct {
	Running bool
	Player  *Player
	Camera  *rl.Camera
}

func NewGame(camera *rl.Camera) *Game {
	return &Game{
		Running: true,
		Camera:  camera,
	}
}

func (g *Game) Update() {
	// For now, only the player to handle in the game
	g.Player.Update(g)
}
