package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Game struct {
	Input  Input
	Camera Camera

	mmap     *Map
	player   *Player
	monsters []*Monster
}

func NewGame(camera *rl.Camera) *Game {
	return &Game{
		Input:  &RawInput{},
		Camera: RawCamera{Camera: camera},
	}
}

func (g *Game) SetPlayer(p *Player) {
	p.game = g
	g.player = p
}

func (g *Game) GetPlayer() *Player {
	return g.player
}

func (g *Game) SetMap(m *Map) {
	m.game = g
	g.mmap = m
}

func (g *Game) GetMap() *Map {
	return g.mmap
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
