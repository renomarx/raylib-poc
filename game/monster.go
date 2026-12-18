package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	monsterRadius float64 = 0.3
)

type Monster struct {
	Pos      rl.Vector3
	rotation float32
	Dead     bool
	game     *Game // TODO: bad pattern, find another way ?

	// 3d objects
	model            rl.Model
	anims            []rl.ModelAnimation
	animIndex        int
	animCurrentFrame int
}

func NewMonster(pos rl.Vector3, rot float32) *Monster {
	return &Monster{
		Pos:      pos,
		rotation: rot,
	}
}

func (m *Monster) Load() {
	m.model = rl.LoadModel("art/monsters/robot.glb") // TODO: move outside as multiple objects can share the same loaded model
	// ANIMATIONS
	m.anims = rl.LoadModelAnimations("art/monsters/robot.glb")
	// 0: running
	// 1: die
	// 2: idle
	// 3:
	// 4:
	// 5: punching
	// 6: dancing
	m.animIndex = 2
	m.animCurrentFrame = 0
}

func (m *Monster) Update(g *Game, dt float32) {
	// Monster IA
	if !m.Dead {
		pos2 := rl.Vector2{X: m.Pos.X, Y: m.Pos.Z}
		pathToPlayer := astar(pos2, g.Player.GetPos2(), m)
		if len(pathToPlayer) > 1 {
			// Rotating into wanted direction
			m.rotation = m.rotation + rl.Vector2LineAngle(pos2, pathToPlayer[1])
			m.model.Transform = rl.MatrixRotateY(m.rotation)
			// Moving to direction
			pos2 = pos2.MoveTowards(pathToPlayer[1], 0.05)
			m.Pos = rl.Vector3{X: pos2.X, Y: m.Pos.Y, Z: pos2.Y}
			// Running
			m.animIndex = 6 // Running
		} else {
			m.animIndex = 0 // Dancing
		}
	}

	// Player <-> monster interactions
	if math.Abs(float64(m.Pos.X-g.Player.Pos.X)) < playerRadius*2+monsterRadius && math.Abs(float64(m.Pos.Z-g.Player.Pos.Z)) < playerRadius*2+monsterRadius {
		// if player is punching the monster, it dies (if not already dead)
		if g.Player.Punching && !m.Dead && isPointTargeted(*g.Camera, m.Pos) {
			m.Dead = true
			m.animIndex = 1 // Die
			m.animCurrentFrame = 0
		}
	}
}

func (m *Monster) CanSee(pos rl.Vector2) bool {
	x := (int)(pos.X - m.game.Map.Position.X + 0.5)
	y := (int)(pos.Y - m.game.Map.Position.Z + 0.5)

	// Out-of-limits security check
	if x < 0 || x >= int(m.game.Map.Cubicmap.Width) {
		return false
	}

	if y < 0 || y >= int(m.game.Map.Cubicmap.Height) {
		return false
	}

	return m.game.Map.Pixels[y*int(m.game.Map.Cubicmap.Width)+x].R != 255
}

func isPointTargeted(camera rl.Camera, pos rl.Vector3) bool {
	camPos := rl.Vector2{X: camera.Position.X, Y: camera.Position.Z}
	camTarget := rl.Vector2{X: camera.Target.X, Y: camera.Target.Z}
	pos2 := rl.Vector2{X: pos.X, Y: pos.Z}

	// Calculate angle between two vectors, considering a common origin (camTarget)
	v1Normal := rl.Vector2Normalize(rl.Vector2Subtract(camPos, camTarget))
	v2Normal := rl.Vector2Normalize(rl.Vector2Subtract(pos2, camTarget))
	angle := rl.Vector2Angle(v1Normal, v2Normal) * rl.Rad2deg

	return angle+30 >= 180 || angle-30 <= -180 // Aligned +- 30°
}

func (m *Monster) Draw(g *Game, dt float32) {
	// Animations
	monsterAnimPlaying := m.anims[m.animIndex]
	switch {
	case m.Dead:
		m.animCurrentFrame = min(m.animCurrentFrame+1, int(monsterAnimPlaying.KeyframeCount)-1)
	default:
		m.animCurrentFrame = (m.animCurrentFrame + 1) % int(monsterAnimPlaying.KeyframeCount)
	}
	rl.UpdateModelAnimation(m.model, monsterAnimPlaying, float32(m.animCurrentFrame))

	rl.DrawModel(m.model, m.Pos, 0.2, rl.White) // Draw robot monster
}

func (m *Monster) Unload(g *Game) {
	rl.UnloadModel(m.model) // TODO: move outside
}
