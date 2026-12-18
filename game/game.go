package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Game struct {
	Running  bool
	mmap     *Map
	player   *Player
	camera   *rl.Camera
	monsters []*Monster
}

func NewGame(camera *rl.Camera) *Game {
	return &Game{
		Running: true,
		camera:  camera,
	}
}

func (g *Game) SetPlayer(p *Player) {
	p.game = g
	g.player = p
}

func (g *Game) SetMap(m *Map) {
	m.game = g
	g.mmap = m
}

func (g *Game) AddMonster(m *Monster) {
	m.game = g
	g.monsters = append(g.monsters, m)
}

func (g *Game) GetMonsters() []*Monster {
	return g.monsters
}

func (g *Game) Update(dt float32) {
	g.player.Update(dt)
	for _, monster := range g.monsters {
		monster.Update(dt)
	}
}

func (g *Game) Draw(dt float32) {
	rl.BeginDrawing()
	rl.ClearBackground(rl.RayWhite)
	rl.BeginMode3D(*g.camera)

	g.mmap.Draw(dt)
	g.player.Draw(dt)
	for _, monster := range g.monsters {
		monster.Draw(dt)
	}

	rl.EndMode3D()

	g.mmap.DrawMinimap(dt)

	rl.DrawFPS(10, 10)

	rl.EndDrawing()
}
