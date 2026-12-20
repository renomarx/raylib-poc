package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type Monster struct {
	// world-related
	Pos             rl.Vector3
	Rotation        float32
	initialRotation float32
	Radius          float64
	game            *Game

	// attributes
	Dead bool

	// 3d objects
	Model            rl.Model
	anims            []rl.ModelAnimation
	animIndex        int
	animCurrentFrame int
}

func NewMonster(pos rl.Vector3, rot float32) *Monster {
	return &Monster{
		Pos:             pos,
		Rotation:        rot,
		initialRotation: rot,
		Radius:          0.3,
	}
}

func (m *Monster) Load() {
	m.Model = assets.LoadModel("art/monsters/robot.glb")
	// ANIMATIONS
	m.anims = assets.LoadModelAnimations("art/monsters/robot.glb")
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

func (m *Monster) Update(dt float32) {
	// Monster IA
	m.ia(dt)
	m.updateAnimations(dt)
}

func (m *Monster) ia(dt float32) {
	// Monster IA
	if !m.Dead {
		pos2d := rl.Vector2{X: m.Pos.X, Y: m.Pos.Z}
		pathToPlayer := astar(pos2d, m.game.player.GetPos2D(), m)
		if len(pathToPlayer) > 1 {
			// Rotating into wanted direction
			m.Rotation = m.initialRotation + rl.Vector2LineAngle(pos2d, pathToPlayer[1])
			m.Model.Transform = rl.MatrixRotateY(m.Rotation)
			// Moving to direction
			pos2d = pos2d.MoveTowards(pathToPlayer[1], 0.05)
			m.Pos = rl.Vector3{X: pos2d.X, Y: m.Pos.Y, Z: pos2d.Y}
			// Running
			m.animIndex = 6 // Running
		} else {
			m.animIndex = 0 // Dancing
		}
	}

	// Player <-> monster interactions
	if math.Abs(float64(m.Pos.X-m.game.player.Pos.X)) < m.game.player.Radius*2+m.Radius && math.Abs(float64(m.Pos.Z-m.game.player.Pos.Z)) < m.game.player.Radius*2+m.Radius {
		// if player is punching the monster, it dies (if not already dead)
		if m.game.player.Punching && !m.Dead && isPointTargeted(m.game.Camera, m.Pos) {
			m.Dead = true
			m.animIndex = 1 // Die
			m.animCurrentFrame = 0
		}
	}
}

func (m *Monster) CanSee(pos2d rl.Vector2) bool {
	return m.game.GetMap().IsObstacle(pos2d)
}

func isPointTargeted(camera Camera, pos rl.Vector3) bool {
	camPos := rl.Vector2{X: camera.GetPosition().X, Y: camera.GetPosition().Z}
	camTarget := rl.Vector2{X: camera.GetTarget().X, Y: camera.GetTarget().Z}
	pos2d := rl.Vector2{X: pos.X, Y: pos.Z}

	// Calculate angle between two vectors, considering a common origin (camTarget)
	v1Normal := rl.Vector2Normalize(rl.Vector2Subtract(camPos, camTarget))
	v2Normal := rl.Vector2Normalize(rl.Vector2Subtract(pos2d, camTarget))
	angle := rl.Vector2Angle(v1Normal, v2Normal) * rl.Rad2deg

	return angle+30 >= 180 || angle-30 <= -180 // Aligned +- 30°
}

func (m *Monster) updateAnimations(dt float32) {
	// Animations
	animPlaying := m.anims[m.animIndex]
	switch {
	case m.Dead:
		m.animCurrentFrame = min(m.animCurrentFrame+1, int(animPlaying.KeyframeCount)-1)
	default:
		m.animCurrentFrame = (m.animCurrentFrame + 1) % int(animPlaying.KeyframeCount)
	}
	rl.UpdateModelAnimation(m.Model, animPlaying, float32(m.animCurrentFrame))
}

func (m *Monster) Unload() {
	rl.UnloadModel(m.Model)
}
