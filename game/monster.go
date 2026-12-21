package game

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/renomarx/raylib-poc/game/assets"
)

type Monster struct {
	// world-related
	Pos             rl.Vector3
	Rotation        float32
	initialRotation float32
	Radius          float32
	game            *Game

	// attributes
	Dead bool

	// 3d objects
	Model            rl.Model
	animator         Animator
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
		animator:        &RawAnimator{},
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

// Monster IA
func (m *Monster) ia(dt float32) {
	moveSpeed := 5.0 * dt
	pos2d := rl.Vector2{X: m.Pos.X, Y: m.Pos.Z}
	if !m.Dead {
		pathToPlayer := astar(pos2d, pos2D(m.game.player.Pos), m)
		if len(pathToPlayer) > 1 {
			// Rotating into wanted direction
			m.Rotation = m.initialRotation + rl.Vector2LineAngle(pos2d, pathToPlayer[1])
			m.Model.Transform = rl.MatrixRotateY(m.Rotation)
			// Moving to direction
			pos2d = pos2d.MoveTowards(pathToPlayer[1], moveSpeed)
			m.Pos = rl.Vector3{X: pos2d.X, Y: m.Pos.Y, Z: pos2d.Y}
			// Running
			m.animIndex = 6 // Running
		} else {
			m.animIndex = 0 // Dancing
		}
	}

	// Player <-> monster interactions
	if rl.CheckCollisionCircles(pos2d, m.Radius+0.1, pos2D(m.game.player.Pos), m.game.player.Radius+0.1) { // slightly extending the radiuses to get punch range
		// if player is punching the monster, it dies (if not already dead)
		if m.game.player.Punching && !m.Dead && isPointTargeted(m.game.Camera, m.Pos) {
			m.Dead = true
			m.animIndex = 1 // Die
			m.animCurrentFrame = 0
		}
	}
}

func (m *Monster) PathClear(pos2d rl.Vector2) bool {
	return m.game.GetMap().IsClear(pos2d)
}

func (m *Monster) IsCloseEnoughToGoal(pos rl.Vector2, goal rl.Vector2) bool {
	return rl.CheckCollisionCircles(pos, float32(m.Radius)+0.1, goal, float32(m.game.player.Radius))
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
	m.animator.UpdateModelAnimation(m.Model, animPlaying, float32(m.animCurrentFrame))
}

func (m *Monster) Unload() {
	rl.UnloadModel(m.Model)
}
