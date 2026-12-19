package game

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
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
	model            rl.Model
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

func (m *Monster) Update(dt float32) {
	// Monster IA
	m.ia(dt)
	m.updateAnimations(dt)
}

func (m *Monster) ia(dt float32) {
	// Monster IA
	if !m.Dead {
		pos2 := rl.Vector2{X: m.Pos.X, Y: m.Pos.Z}
		pathToPlayer := astar(pos2, m.game.player.GetPos2(), m)
		if len(pathToPlayer) > 1 {
			// Rotating into wanted direction
			m.Rotation = m.initialRotation + rl.Vector2LineAngle(pos2, pathToPlayer[1])
			m.model.Transform = rl.MatrixRotateY(m.Rotation)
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
	if math.Abs(float64(m.Pos.X-m.game.player.Pos.X)) < m.game.player.Radius*2+m.Radius && math.Abs(float64(m.Pos.Z-m.game.player.Pos.Z)) < m.game.player.Radius*2+m.Radius {
		// if player is punching the monster, it dies (if not already dead)
		if m.game.player.Punching && !m.Dead && isPointTargeted(*m.game.camera, m.Pos) {
			m.Dead = true
			m.animIndex = 1 // Die
			m.animCurrentFrame = 0
		}
	}
}

func (m *Monster) CanSee(pos rl.Vector2) bool {
	x := (int)(pos.X - m.game.mmap.Position.X + 0.5)
	y := (int)(pos.Y - m.game.mmap.Position.Z + 0.5)

	// Out-of-limits security check
	if x < 0 || x >= int(m.game.mmap.Cubicmap.Width) {
		return false
	}

	if y < 0 || y >= int(m.game.mmap.Cubicmap.Height) {
		return false
	}

	return m.game.mmap.Pixels[y*int(m.game.mmap.Cubicmap.Width)+x].R != 255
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

func (m *Monster) updateAnimations(dt float32) {
	// Animations
	animPlaying := m.anims[m.animIndex]
	switch {
	case m.Dead:
		m.animCurrentFrame = min(m.animCurrentFrame+1, int(animPlaying.KeyframeCount)-1)
	default:
		m.animCurrentFrame = (m.animCurrentFrame + 1) % int(animPlaying.KeyframeCount)
	}
	rl.UpdateModelAnimation(m.model, animPlaying, float32(m.animCurrentFrame))
}

func (m *Monster) Draw(dt float32) {
	// Drawing
	rl.DrawModel(m.model, m.Pos, 0.2, rl.White) // Draw robot monster
}

func (m *Monster) Unload() {
	rl.UnloadModel(m.model) // TODO: move outside
}
