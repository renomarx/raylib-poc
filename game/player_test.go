package game

import (
	"testing"

	rl "github.com/gen2brain/raylib-go/raylib"
	gomock "github.com/golang/mock/gomock"
	"github.com/renomarx/raylib-poc/lib/assert"
)

func TestPlayerUpdate(t *testing.T) {

	dt := float32(0.1)

	t.Run("idle", func(t *testing.T) {
		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.idleAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		ctrl := gomock.NewController(t)
		defer ctrl.Finish()
		cameraMock := NewMockCamera(ctrl)
		cameraMock.EXPECT().GetPosition().Return(pos).AnyTimes()
		cameraMock.EXPECT().GetTarget().Return(pos).AnyTimes()

		inputMock := InputMock{}

		m := NewBasicMap()
		game := NewGame(nil)
		game.Input = &inputMock
		game.Camera = cameraMock

		game.SetMap(m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test which anim is playing
		assert.Equal(t, player.Running, false)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
	})

	t.Run("going_forward", func(t *testing.T) {
		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		inputMock := InputMock{}
		inputMock.KeysDown = append(inputMock.KeysDown, KeyForward)

		m := NewBasicMap()
		camera := rl.Camera{}
		game := NewGame(&camera)
		game.Input = &inputMock
		game.SetMap(m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
		// TODO: test camera updates
	})

	t.Run("going_left", func(t *testing.T) {
		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		inputMock := InputMock{}
		inputMock.KeysDown = append(inputMock.KeysDown, KeyLeft)

		m := NewBasicMap()
		camera := rl.Camera{}
		game := NewGame(&camera)
		game.Input = &inputMock
		game.SetMap(m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
		// TODO: test camera updates
	})

	t.Run("going_right", func(t *testing.T) {
		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.runAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		inputMock := InputMock{}
		inputMock.KeysDown = append(inputMock.KeysDown, KeyRight)

		m := NewBasicMap()
		camera := rl.Camera{}
		game := NewGame(&camera)
		game.Input = &inputMock
		game.SetMap(m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, true)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, false)
		// TODO: test camera updates
	})

	t.Run("punch", func(t *testing.T) {
		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.punchAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		inputMock := InputMock{}
		inputMock.KeysDown = append(inputMock.KeysDown, KeyPunch)

		m := NewBasicMap()
		camera := rl.Camera{}
		game := NewGame(&camera)
		game.Input = &inputMock
		game.SetMap(m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, false)
		assert.Equal(t, player.Punching, true)
		assert.Equal(t, player.Jumping, false)
		// TODO: test camera updates
	})

	t.Run("jump", func(t *testing.T) {
		pos := rl.Vector3{}
		player := NewPlayer(pos)
		player.jumpAnim = []rl.ModelAnimation{{}, {KeyframeCount: 10}}

		inputMock := InputMock{}
		inputMock.KeysPressed = append(inputMock.KeysPressed, KeyJump)

		m := NewBasicMap()
		camera := rl.Camera{}
		game := NewGame(&camera)
		game.Input = &inputMock
		game.SetMap(m)
		game.SetPlayer(player)

		player.Update(dt)

		assert.Equal(t, player.animCurrentFrame, 1)
		// TODO: test modelAnimation updates
		assert.Equal(t, player.Running, false)
		assert.Equal(t, player.Punching, false)
		assert.Equal(t, player.Jumping, true)
		// TODO: test camera updates
	})

	// TODO: check collisions:
	//	- with ground
	//	- with monsters
}
