package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type Game struct {
	Input    Input
	Running  bool
	Launched bool
	Camera   Camera

	light    *Light
	mmap     Map
	player   *Player
	monsters []*Monster
}

func NewGame() *Game {
	return &Game{
		Input: &RawInput{},
	}
}

func (g *Game) Load(camera *rl.Camera) {
	// CAMERA
	camera.Up = rl.NewVector3(0.0, 1.0, 0.0)
	camera.Fovy = 75.0
	camera.Projection = rl.CameraPerspective
	g.Camera = RawCamera{Camera: camera}

	// LIGHT
	sunAngle := float64(0.6)
	sunDir := rl.Vector3Normalize(rl.NewVector3(
		float32(math.Cos(sunAngle)),
		-0.65,
		float32(math.Sin(sunAngle)),
	))
	g.light = NewLight(sunDir)
	g.light.Load()

	// MAP WORLD
	// m := NewBasicMap()
	terrainSize := rl.NewVector3(64.0, 16.0, 64.0)
	m := NewMapPerlinNoise(terrainSize)
	m.Load(g.light.shader)
	g.setMap(m)

	// PLAYER
	playerInitialPos := m.getRandomValidPosition()
	cameraInitalPos := playerInitialPos.Add(rl.Vector3{X: 0.8, Y: 1.2, Z: 0.8})
	// camera.Position = rl.NewVector3(0, 1.2, 0)
	// camera.Target = rl.NewVector3(-0.8, 0.5, -0.8)
	camera.Position = cameraInitalPos
	camera.Target = playerInitialPos
	player := NewPlayer(camera.Target)
	player.Load()
	g.setPlayer(player)

	// MONSTER
	monster := NewMonster(m.getRandomValidPosition(), float32(rl.Deg2rad*90))
	monster.Load()
	g.addMonster(monster)
}

func (g *Game) Unload() {
	g.mmap.Unload()
	for _, m := range g.monsters {
		m.Unload()
	}
	g.player.Unload()
	assets.Reset()
}

func (g *Game) Restart(camera *rl.Camera) {
	g.Unload()
	g.reset()
	g.Load(camera)
	g.Running = true
	g.Launched = true
}

func (g *Game) reset() {
	*g = *NewGame()
}

func (g *Game) setPlayer(p *Player) {
	p.game = g
	g.player = p
}

func (g *Game) GetPlayer() *Player {
	return g.player
}

func (g *Game) setMap(m Map) {
	g.mmap = m
}

func (g *Game) GetLight() *Light {
	return g.light
}

func (g *Game) GetMap() Map {
	return g.mmap
}

func (g *Game) addMonster(m *Monster) {
	m.game = g
	g.monsters = append(g.monsters, m)
}

func (g *Game) GetMonsters() []*Monster {
	return g.monsters
}

func (g *Game) Update(dt float32) {
	g.light.Update()
	if g.Input.IsKeyPressed(KeyToggleMenu) {
		g.Running = !g.Running
	}
	if !g.Running {
		return
	}
	g.player.Update(dt)
	for _, monster := range g.monsters {
		monster.Update(dt)
	}
}
