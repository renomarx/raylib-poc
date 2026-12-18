package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Game struct {
	Running  bool
	Player   *Player
	Camera   *rl.Camera
	Map      *Map
	Monsters []*Monster
}

func NewGame(camera *rl.Camera) *Game {
	return &Game{
		Running: true,
		Camera:  camera,
	}
}

func (g *Game) AddMonster(m *Monster) {
	m.game = g
	g.Monsters = append(g.Monsters, m)
}

func (g *Game) Update(dt float32) {
	// For now, only the player to handle in the game
	g.Player.Update(g, dt)
	for _, monster := range g.Monsters {
		monster.Update(g, dt)
	}
}
